package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
)

func run(opt options) (int, error) {
	ctx := context.Background()
	lock, err := acquireLock(ctx, opt.lockPath, opt.timeout)
	if err != nil {
		return 0, err
	}
	defer lock.Close()

	cmd := exec.CommandContext(ctx, opt.command[0], opt.command[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode(), nil
		}
		return 0, err
	}
	return 0, nil
}
