//go:build darwin || linux

package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSecretSpecStageLinkFlags(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	script, err := os.ReadFile(
		filepath.Join(filepath.Dir(file), "../../scripts/stage-secretspec-static.sh"),
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, goos, version string
		strip               bool
	}{
		{"macos-go127", "darwin", "go1.27.4", true},
		{"macos-go126", "darwin", "go1.26.5", false},
		{"linux-go127", "linux", "go1.27.4", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			bin := filepath.Join(root, "bin")
			sdk := filepath.Join(root, ".cache/secretspec/v0.22.0/source/secretspec-go")
			for _, dir := range []string{bin, filepath.Join(root, "scripts"), filepath.Join(sdk, "lib")} {
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			write := func(path, content string, mode os.FileMode) {
				t.Helper()
				if err := os.WriteFile(path, []byte(content), mode); err != nil {
					t.Fatal(err)
				}
			}
			write(filepath.Join(root, "scripts/stage-secretspec-static.sh"), string(script), 0o755)
			write(
				filepath.Join(root, ".cache/secretspec/v0.22.0/source/Cargo.toml"),
				`secretspec-core = { package = "secretspec", version = "0.22.0", path = "./secretspec" }`,
				0o644,
			)
			write(filepath.Join(sdk, "lib/.mezha-stage"), "release-keyring-only\n", 0o644)
			write(filepath.Join(sdk, "lib/libsecretspec_"+tc.goos+"_arm64.a"), "archive", 0o644)
			flags := filepath.Join(sdk, "cgo_ldflags_"+tc.goos+"_arm64.go")
			write(flags, "#cgo LDFLAGS: ${SRCDIR}/lib/libsecretspec.a\n", 0o644)
			write(
				filepath.Join(bin, "go"),
				"#!/bin/sh\ncase \"$2\" in GOOS) echo \"$TEST_GOOS\";; GOARCH) echo arm64;; GOVERSION) echo \"$TEST_GOVERSION\";; *) exit 1;; esac\n",
				0o755,
			)
			write(
				filepath.Join(bin, "llvm-objcopy"),
				"#!/bin/sh\necho \"$1 $2\" >> \"$TEST_LOG\"\ncp \"$3\" \"$4\"\n",
				0o755,
			)
			log := filepath.Join(root, "objcopy.log")
			for i := 0; i < 2; i++ {
				cmd := exec.Command(
					"bash",
					filepath.Join(root, "scripts/stage-secretspec-static.sh"),
				)
				cmd.Env = append(
					os.Environ(),
					"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
					"TEST_GOOS="+tc.goos,
					"TEST_GOVERSION="+tc.version,
					"TEST_LOG="+log,
				)
				if output, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("stage script: %v: %s", err, output)
				}
			}
			content, err := os.ReadFile(flags)
			if err != nil {
				t.Fatal(err)
			}
			flag := "-lm"
			if tc.goos == "darwin" {
				flag = "-framework IOKit"
			}
			if strings.Count(string(content), flag) != 1 {
				t.Errorf("expected %q once in %s", flag, content)
			}
			calls, err := os.ReadFile(log)
			if tc.strip {
				if err != nil || strings.Count(string(calls), "--remove-section=") != 2 {
					t.Errorf("expected one objcopy invocation, got %q, %v", calls, err)
				}
			} else if !os.IsNotExist(err) {
				t.Errorf("unexpected objcopy invocation: %q, %v", calls, err)
			}
		})
	}
}
