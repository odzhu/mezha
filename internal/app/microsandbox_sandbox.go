//go:build cgo

package app

import (
	"context"
	"fmt"
	"sort"
	"strings"

	msb "github.com/superradcompany/microsandbox/sdk/go"
)

func listMicrosandboxes(ctx context.Context) error {
	sandboxes, err := listMicrosandboxSandboxHandles(ctx)
	if err != nil {
		return err
	}

	defer closeMicrosandboxes(sandboxes)
	fmt.Println("NAME\tSTATUS\tBACKEND\tVOLUMES")
	for _, sandbox := range sandboxes {
		status, err := sandbox.Status(ctx)
		if err != nil {
			return fmt.Errorf("read Microsandbox %q status: %w", sandbox.Name(), err)
		}
		volumes, err := sandboxVolumeNames(ctx, sandbox)
		if err != nil {
			return err
		}
		fmt.Printf(
			"%s\t%s\t%s\t%s\n",
			sandbox.Name(),
			status,
			sandbox.ContextKind(),
			strings.Join(volumes, ","),
		)
	}
	return nil
}

func listMicrosandboxSandboxHandles(ctx context.Context) ([]*msb.Sandbox, error) {
	if _, err := msb.EnsureRuntime(ctx, msb.RuntimeConfig{}, msb.InstallOptions{}); err != nil {
		return nil, fmt.Errorf("install Microsandbox runtime: %w", err)
	}

	var sandboxes []*msb.Sandbox
	var cursor string
	for {
		options := []msb.SandboxListOption{}
		if cursor != "" {
			options = append(options, msb.WithListCursor(cursor))
		}
		page, err := msb.ListSandboxesWith(ctx, options...)
		if err != nil {
			closeMicrosandboxes(sandboxes)
			return nil, fmt.Errorf("list Microsandboxes: %w", err)
		}
		sandboxes = append(sandboxes, page.Sandboxes...)
		if page.NextCursor == nil || strings.TrimSpace(*page.NextCursor) == "" {
			return sandboxes, nil
		}
		cursor = *page.NextCursor
	}
}

func closeMicrosandboxes(sandboxes []*msb.Sandbox) {
	for _, sandbox := range sandboxes {
		_ = sandbox.Close()
	}
}

func sandboxVolumeNames(ctx context.Context, sandbox *msb.Sandbox) ([]string, error) {
	config, err := sandbox.Config(ctx)
	if err != nil {
		return nil, fmt.Errorf("read Microsandbox %q configuration: %w", sandbox.Name(), err)
	}
	return namedVolumeNames(config.Spec.Mounts), nil
}

func namedVolumeNames(mounts []map[string]any) []string {
	volumes := make([]string, 0, len(mounts))
	for _, mount := range mounts {
		kind, _ := mount["type"].(string)
		name, _ := mount["name"].(string)
		if strings.EqualFold(kind, "named") && name != "" {
			volumes = append(volumes, name)
		}
	}
	sort.Strings(volumes)
	return volumes
}

func microsandboxVolumeUsers(ctx context.Context) (map[string][]string, error) {
	sandboxes, err := listMicrosandboxSandboxHandles(ctx)
	if err != nil {
		return nil, err
	}
	defer closeMicrosandboxes(sandboxes)
	users := make(map[string][]string)
	for _, sandbox := range sandboxes {
		volumes, err := sandboxVolumeNames(ctx, sandbox)
		if err != nil {
			return nil, err
		}
		for _, volume := range volumes {
			users[volume] = append(users[volume], sandbox.Name())
		}
	}
	for _, names := range users {
		sort.Strings(names)
	}
	return users, nil
}
