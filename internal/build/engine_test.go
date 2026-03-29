package build

import (
	"context"
	"testing"
	"time"

	"github.com/momosuke/reprodoctor/internal/types"
)

func TestBuildArgs(t *testing.T) {
	e := NewDockerEngine()

	tests := []struct {
		name string
		req  types.BuildRequest
		tag  string
		want []string // substrings expected in args
	}{
		{
			name: "basic build",
			req: types.BuildRequest{
				Context: ".",
				NoCache: true,
			},
			tag:  "test:1",
			want: []string{"build", "--no-cache", "-t", "test:1", "."},
		},
		{
			name: "with dockerfile",
			req: types.BuildRequest{
				Dockerfile: "Dockerfile.prod",
				Context:    "/app",
				NoCache:    true,
			},
			tag:  "test:2",
			want: []string{"-f", "Dockerfile.prod", "/app"},
		},
		{
			name: "with platform",
			req: types.BuildRequest{
				Context:  ".",
				Platform: "linux/amd64",
				NoCache:  false,
			},
			tag:  "test:3",
			want: []string{"--platform", "linux/amd64"},
		},
		{
			name: "with build args",
			req: types.BuildRequest{
				Context:   ".",
				BuildArgs: map[string]string{"GO_VERSION": "1.22"},
				NoCache:   true,
			},
			tag:  "test:4",
			want: []string{"--build-arg", "GO_VERSION=1.22"},
		},
		{
			name: "default context",
			req:  types.BuildRequest{},
			tag:  "test:5",
			want: []string{"."},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := e.buildArgs(tt.req, tt.tag)
			argsStr := joinArgs(args)
			for _, w := range tt.want {
				if !containsArg(args, w) {
					t.Errorf("buildArgs() = %s, want substring %q", argsStr, w)
				}
			}
		})
	}
}

func TestBuildArgsNoCacheDisabled(t *testing.T) {
	e := NewDockerEngine()
	args := e.buildArgs(types.BuildRequest{Context: ".", NoCache: false}, "test:1")
	for _, a := range args {
		if a == "--no-cache" {
			t.Error("expected --no-cache to be absent when NoCache=false")
		}
	}
}

func TestCaptureSnapshot(t *testing.T) {
	e := NewDockerEngine()
	req := types.BuildRequest{
		Platform:  "linux/amd64",
		BuildArgs: map[string]string{"FOO": "bar"},
	}

	snap, err := e.captureSnapshot(context.Background(), req)
	if err != nil {
		t.Fatalf("captureSnapshot() error = %v", err)
	}

	if snap.Platform != "linux/amd64" {
		t.Errorf("expected platform linux/amd64, got %s", snap.Platform)
	}
	if snap.BuildArgs["FOO"] != "bar" {
		t.Errorf("expected build arg FOO=bar, got %v", snap.BuildArgs)
	}
	if snap.Timestamp.IsZero() {
		t.Error("expected non-zero timestamp")
	}
	if snap.EnvVars == nil {
		t.Error("expected non-nil EnvVars")
	}
}

func TestNewDockerEngine(t *testing.T) {
	e := NewDockerEngine()
	if e.DockerCmd != "docker" {
		t.Errorf("expected DockerCmd=docker, got %s", e.DockerCmd)
	}
}

func TestBuildRequestDelay(t *testing.T) {
	// Verify that delay field is properly set
	req := types.BuildRequest{
		Delay: 2 * time.Second,
	}
	if req.Delay != 2*time.Second {
		t.Errorf("expected delay 2s, got %v", req.Delay)
	}
}

// Helper functions

func containsArg(args []string, target string) bool {
	for _, a := range args {
		if a == target {
			return true
		}
	}
	return false
}

func joinArgs(args []string) string {
	result := ""
	for i, a := range args {
		if i > 0 {
			result += " "
		}
		result += a
	}
	return result
}
