![Laravel Go Queue Management](banners/laravel-go-queue-management.png)

# Laravel Go Queue Management

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-queue-management?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-queue-management/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-queue-management/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-queue-management/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-queue-management?style=flat-square)](LICENSE.md)

Inspect and manage [Laravel for Go](https://go.laravel.com) queues from code, the service behind a queue admin screen: pending jobs of database connections, failed jobs and job batches. The framework ships `queue:failed`, `queue:retry`, `queue:forget`, `queue:flush` and `queue:clear`, plus `queue.From(ctx).Failed()` and `queue.Retry` in code; this module adds what a screen needs on top: listing and deleting pending jobs, retrying every failed job and listing batches with their progress.

Go port of [jeffersongoncalves/laravel-queue-management](https://github.com/jeffersongoncalves/laravel-queue-management).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-queue-management
```

No package to register. It reads the framework's queue config (`config.Queue`): the `database` connections' jobs table, the failed jobs store and the batches table, the ones `queue.CreateTables` creates.

## Usage

```go
import qm "github.com/jeffersongoncalves/laravel-go-queue-management"

// Pending jobs of a database connection ("" = the default one), optionally of one queue.
jobs, err := qm.Pending(ctx, "", "mail")
for _, job := range jobs {
	fmt.Println(job.ID, job.Name(), job.IsReserved())
}
deleted, err := qm.DeletePending(ctx, "", 42)

failed, err := qm.Failed(ctx)        // most recent first
retried, err := qm.RetryAll(ctx)     // push each back onto its queue, then forget it
// one job: queue.Retry(ctx, failed[0]); forget/flush: queue.From(ctx).Failed().Forget/Flush

batches, err := qm.Batches(ctx)      // most recent first
fmt.Println(batches[0].Name, batches[0].Progress())
```

## Errors

Every function returns an `error`. Besides query errors, `Pending` and `DeletePending` fail when the connection isn't a `database` queue, and `Failed` and `RetryAll` fail when failed jobs are discarded. `RetryAll` stops at the first job that can't be retried (its connection is gone) and returns how many went back before it.

Differences from the PHP package: no facade (functions), failed-job operations other than `RetryAll` are the framework's own, and batches are the framework's `queue.Batch`.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
