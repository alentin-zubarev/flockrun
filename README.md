# flockrun

A small Go command that takes an advisory lock on a file and runs another command while the lock is held. It is useful when a cron job or eval run must not overlap with itself.

## Quick start

```sh
git clone https://github.com/alentin-zubarev/flockrun.git
cd flockrun
go build -o flockrun .
./flockrun /tmp/eval-run.lock -- ./run-eval.sh --suite smoke
```

The lock file is created if it does not exist. The command starts only after the lock is acquired. When the command exits, the lock is released and the same exit code is returned.

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--timeout` | `0` | Maximum time to wait for the lock. `0` waits forever. |
| `-h`, `--help` | | Print usage from the flag package. |

Flags must come before the lock path. The `--` separator is required so the runner knows where its own arguments end and the child command begins.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Child command succeeded. |
| `1` | Lock or runner error. |
| `2` | Bad command line. |
| other | Exit code returned by the child command. |

## Example run

Input:

```sh
./flockrun --timeout 5s /tmp/eval-run.lock -- ./run-eval.sh --suite smoke
```

Output while another run holds the lock:

```text
flockrun: timed out waiting for lock
```

Output when the lock is free:

```text
running suite smoke
suite smoke passed
```

## How it works

`acquireLock` opens the lock path with `O_CREATE|O_RDWR` and calls `syscall.Flock` with `LOCK_EX`. With a timeout, it retries with `LOCK_NB` until the deadline. The child process inherits stdin, stdout, and stderr, so its output stays visible in the terminal or CI log.

## Tests

```sh
go test ./...
```

The tests cover argument parsing, lock file creation, timeout behaviour, and reacquiring a lock after release.

## Limits

The lock is advisory. Every process that needs protection must use this runner or take the same `flock` lock. The tool targets Unix-like systems and does not work on Windows.
