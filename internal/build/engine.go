// Package build implements the Build Engine for executing Docker builds.
package build

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/momosuke/reprodoctor/internal/types"
)

// Engine defines the interface for build operations.
type Engine interface {
	Build(ctx context.Context, req types.BuildRequest) (*types.BuildResult, error)
	Cleanup(result *types.BuildResult) error
}

// DockerEngine implements Engine using docker buildx.
type DockerEngine struct {
	// DockerCmd is the docker command path (default: "docker").
	DockerCmd string
}

// NewDockerEngine creates a new DockerEngine with defaults.
func NewDockerEngine() *DockerEngine {
	return &DockerEngine{DockerCmd: "docker"}
}

// Build executes two consecutive docker builds and returns the results.
func (e *DockerEngine) Build(ctx context.Context, req types.BuildRequest) (*types.BuildResult, error) {
	snapshot, err := e.captureSnapshot(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("capturing snapshot: %w", err)
	}

	tag1 := fmt.Sprintf("reprodoctor-build-1:%d", time.Now().UnixNano())
	tag2 := fmt.Sprintf("reprodoctor-build-2:%d", time.Now().UnixNano())

	log1, dur1, err := e.buildOnce(ctx, req, tag1)
	if err != nil {
		return nil, fmt.Errorf("build #1 failed: %w", err)
	}

	if req.Delay > 0 {
		select {
		case <-time.After(req.Delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	log2, dur2, err := e.buildOnce(ctx, req, tag2)
	if err != nil {
		return nil, fmt.Errorf("build #2 failed: %w", err)
	}

	return &types.BuildResult{
		ImageRef1: tag1,
		ImageRef2: tag2,
		Snapshot:  snapshot,
		BuildLog1: log1,
		BuildLog2: log2,
		Duration1: dur1,
		Duration2: dur2,
	}, nil
}

// Cleanup removes the built images.
func (e *DockerEngine) Cleanup(result *types.BuildResult) error {
	var errs []string
	for _, ref := range []string{result.ImageRef1, result.ImageRef2} {
		if ref == "" {
			continue
		}
		cmd := exec.Command(e.DockerCmd, "rmi", "-f", ref)
		if out, err := cmd.CombinedOutput(); err != nil {
			errs = append(errs, fmt.Sprintf("removing %s: %s (%v)", ref, string(out), err))
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("cleanup errors: %s", strings.Join(errs, "; "))
	}
	return nil
}

func (e *DockerEngine) buildOnce(ctx context.Context, req types.BuildRequest, tag string) (string, time.Duration, error) {
	args := e.buildArgs(req, tag)
	cmd := exec.CommandContext(ctx, e.DockerCmd, args...)

	start := time.Now()
	out, err := cmd.CombinedOutput()
	dur := time.Since(start)

	if err != nil {
		return string(out), dur, fmt.Errorf("docker build: %w\noutput: %s", err, string(out))
	}
	return string(out), dur, nil
}

func (e *DockerEngine) buildArgs(req types.BuildRequest, tag string) []string {
	args := []string{"build"}

	if req.NoCache {
		args = append(args, "--no-cache")
	}

	args = append(args, "-t", tag)

	if req.Dockerfile != "" {
		args = append(args, "-f", req.Dockerfile)
	}

	if req.Platform != "" {
		args = append(args, "--platform", req.Platform)
	}

	for k, v := range req.BuildArgs {
		args = append(args, "--build-arg", fmt.Sprintf("%s=%s", k, v))
	}

	context := req.Context
	if context == "" {
		context = "."
	}
	args = append(args, context)

	return args
}

func (e *DockerEngine) captureSnapshot(ctx context.Context, req types.BuildRequest) (types.BuildSnapshot, error) {
	snap := types.BuildSnapshot{
		Platform:  req.Platform,
		BuildArgs: req.BuildArgs,
		Timestamp: time.Now(),
	}

	// Capture Docker version
	if out, err := exec.CommandContext(ctx, e.DockerCmd, "version", "--format", "{{.Server.Version}}").Output(); err == nil {
		snap.DockerVersion = strings.TrimSpace(string(out))
	}

	// Capture SOURCE_DATE_EPOCH
	snap.SourceDateEpoch = os.Getenv("SOURCE_DATE_EPOCH")

	// Capture relevant environment variables
	snap.EnvVars = make(map[string]string)
	for _, key := range []string{"SOURCE_DATE_EPOCH", "DOCKER_BUILDKIT", "BUILDKIT_PROGRESS"} {
		if v := os.Getenv(key); v != "" {
			snap.EnvVars[key] = v
		}
	}

	return snap, nil
}
