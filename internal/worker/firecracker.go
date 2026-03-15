package worker

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	firecracker "github.com/firecracker-microvm/firecracker-go-sdk"
	fcmodels "github.com/firecracker-microvm/firecracker-go-sdk/client/models"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
)

type ExecutorConfig struct {
	KernelImagePath string
	RootfsImagePath string
	Timeout         time.Duration
}

type ExecResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
	Err      error
}

// Execute runs the given code inside a Firecracker microVM and returns
// the captured stdout/stderr.
func Execute(ctx context.Context, cfg ExecutorConfig, image, command, code string) ExecResult {
	runID := uuid.New().String()[:8]
	workDir := filepath.Join(os.TempDir(), "dcompute", runID)

	if err := os.MkdirAll(workDir, 0755); err != nil {
		return ExecResult{Err: fmt.Errorf("create workdir: %w", err)}
	}
	defer os.RemoveAll(workDir)

	if code != "" {
		codePath := filepath.Join(workDir, "script")
		if err := os.WriteFile(codePath, []byte(code), 0644); err != nil {
			return ExecResult{Err: fmt.Errorf("write code: %w", err)}
		}
	}

	socketPath := filepath.Join(workDir, "firecracker.sock")

	// Copy rootfs so each VM gets its own writable disk
	localRootfs := filepath.Join(workDir, "rootfs.ext4")
	if err := copyFile(cfg.RootfsImagePath, localRootfs); err != nil {
		return ExecResult{Err: fmt.Errorf("copy rootfs: %w", err)}
	}

	bootArgs := fmt.Sprintf(
		"console=ttyS0 reboot=k panic=1 pci=off init=/bin/sh -- -c %q",
		command,
	)

	fcCfg := firecracker.Config{
		SocketPath:      socketPath,
		KernelImagePath: cfg.KernelImagePath,
		KernelArgs:      bootArgs,
		Drives:          firecracker.NewDrivesBuilder(localRootfs).Build(),
		MachineCfg: fcmodels.MachineConfiguration{
			VcpuCount:  firecracker.Int64(1),
			MemSizeMib: firecracker.Int64(128),
			Smt:        firecracker.Bool(false),
		},
	}

	var stdout, stderr bytes.Buffer

	vmCtx, vmCancel := context.WithTimeout(ctx, cfg.Timeout)
	defer vmCancel()

	cmd := firecracker.VMCommandBuilder{}.
		WithBin("firecracker").
		WithSocketPath(socketPath).
		WithStdout(&stdout).
		WithStderr(&stderr).
		Build(vmCtx)

	logger := log.New()
	logger.SetLevel(log.WarnLevel)

	machine, err := firecracker.NewMachine(vmCtx, fcCfg,
		firecracker.WithProcessRunner(cmd),
		firecracker.WithLogger(log.NewEntry(logger)),
	)
	if err != nil {
		return ExecResult{Err: fmt.Errorf("create VM: %w", err)}
	}

	if err := machine.Start(vmCtx); err != nil {
		return ExecResult{Err: fmt.Errorf("start VM: %w", err)}
	}

	waitErr := machine.Wait(vmCtx)

	_ = machine.StopVMM()

	result := ExecResult{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
	}
	if waitErr != nil {
		result.Err = fmt.Errorf("VM execution: %w", waitErr)
		result.ExitCode = 1
	}

	return result
}

func copyFile(src, dst string) error {
	input, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, input, 0644)
}

// ExecuteFallback runs the command directly on the host as a fallback
// when Firecracker is unavailable. Only suitable for development/testing.
func ExecuteFallback(ctx context.Context, timeout time.Duration, command, code string) ExecResult {
	runID := uuid.New().String()[:8]
	workDir := filepath.Join(os.TempDir(), "dcompute", runID)

	if err := os.MkdirAll(workDir, 0755); err != nil {
		return ExecResult{Err: fmt.Errorf("create workdir: %w", err)}
	}
	defer os.RemoveAll(workDir)

	if code != "" {
		codePath := filepath.Join(workDir, "script")
		if err := os.WriteFile(codePath, []byte(code), 0644); err != nil {
			return ExecResult{Err: fmt.Errorf("write code: %w", err)}
		}
	}

	execCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(execCtx, "sh", "-c", command)
	cmd.Dir = workDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	result := ExecResult{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
	}

	if err != nil {
		result.Err = err
		if exitErr, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
		} else {
			result.ExitCode = 1
		}
	}

	return result
}
