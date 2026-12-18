//go:build cgo

package app

import (
	"context"
	"fmt"

	msb "github.com/superradcompany/microsandbox/sdk/go"
)

// nativeMicrosandboxConfigured is intentionally environment-independent here:
// the SSH proxy is invoked by Git from a different working directory, so the
// native path is selected when the local Microsandbox runtime has this name.
func nativeMicrosandboxConfigured() bool { return true }

func microsandboxSSHProxy(ctx context.Context, name string) error {
	if err := ensureMicrosandboxSSHAuthorizedKeys(ctx); err != nil {
		return fmt.Errorf("ensure Microsandbox SSH authorized keys: %w", err)
	}
	sandbox, err := msb.GetSandbox(ctx, name)
	if err != nil {
		return fmt.Errorf("find Microsandbox %q: %w", name, err)
	}
	defer detachMicrosandbox(sandbox)
	status, err := sandbox.Status(ctx)
	if err != nil {
		return fmt.Errorf("read Microsandbox %q status: %w", name, err)
	}
	if status != msb.SandboxStatusRunning {
		return fmt.Errorf("microsandbox %q is not running", name)
	}
	if err := sandbox.EnsureRunning(ctx); err != nil {
		return fmt.Errorf("connect to Microsandbox %q: %w", name, err)
	}
	authKeysPath, err := microsandboxAuthorizedKeysPath()
	if err != nil {
		return fmt.Errorf("resolve Microsandbox SSH authorized keys path: %w", err)
	}
	server, err := sandbox.SSH().PrepareServer(ctx, msb.WithSSHAuthorizedKeysPath(authKeysPath))
	if err != nil {
		return fmt.Errorf("prepare Microsandbox SSH server: %w", err)
	}
	defer func() { _ = server.Close(context.Background()) }()
	return server.ServeConnection(ctx)
}
