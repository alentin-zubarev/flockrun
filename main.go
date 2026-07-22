package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

const usageText = "usage: flockrun [--timeout 5s] <lock-path> -- <command> [args...]"

type options struct {
	lockPath string
	timeout  time.Duration
	command  []string
}

func parseArgs(args []string) (options, error) {
	var opt options
	fs := flag.NewFlagSet("flockrun", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	timeout := fs.Duration("timeout", 0, "maximum time to wait for the lock")
	if err := fs.Parse(args); err != nil {
		return opt, err
	}
	rest := fs.Args()
	if len(rest) < 3 {
		return opt, errors.New(usageText)
	}
	if rest[1] != "--" {
		return opt, errors.New(usageText)
	}
	opt.lockPath = rest[0]
	opt.timeout = *timeout
	opt.command = rest[2:]
	if opt.lockPath == "" {
		return opt, errors.New("lock path must not be empty")
	}
	return opt, nil
}

func main() {
	opt, err := parseArgs(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, usageText)
		os.Exit(0)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	code, err := run(opt)
	if err != nil {
		fmt.Fprintln(os.Stderr, "flockrun:", err)
		os.Exit(1)
	}
	os.Exit(code)
}
