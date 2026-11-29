package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestRunHelpSucceeds(t *testing.T) {
	previousArgs := os.Args
	os.Args = []string{"gitlab-mcp", "--help"}
	t.Cleanup(func() { os.Args = previousArgs })
	if err := run(); err != nil {
		t.Fatalf("run --help: %v", err)
	}
}

func TestStdioTransportListTools(t *testing.T) {
	exe := buildSmokeBinary(t)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "--gitlab-token=test-token", "--mode=readonly", "--transport=stdio")
	cmd.Env = os.Environ()
	client := mcp.NewClient(&mcp.Implementation{Name: "smoke-test", Version: "0"}, nil)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: cmd}, nil)
	if err != nil {
		t.Fatalf("Connect() error = %v", err)
	}
	defer func() { _ = session.Close() }()
	result, err := session.ListTools(ctx, &mcp.ListToolsParams{})
	if err != nil {
		t.Fatalf("ListTools() error = %v", err)
	}
	foundRead := false
	for _, tool := range result.Tools {
		if tool.Name == "gitlab_get_project" {
			foundRead = true
		}
		if tool.Name == "gitlab_create_issue" {
			t.Errorf("write tool present in readonly mode")
		}
	}
	if !foundRead {
		t.Error("gitlab_get_project not registered")
	}
}

func buildSmokeBinary(t *testing.T) string {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "gitlab-mcp.exe")
	// Use the test deadline for compilation and reserve the transport deadline for the running server.
	//nolint:gosec // The build arguments are fixed and output goes to the test directory.
	build := exec.CommandContext(t.Context(), "go", "build", "-o", exe, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return exe
}
