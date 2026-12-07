// Package queuemanagement inspects and manages Laravel for Go queues from code, the service
// behind a queue admin screen: pending jobs of database connections, failed jobs and job
// batches. The framework already ships queue:failed, queue:retry, queue:forget, queue:flush and
// queue:clear, and queue.From(ctx).Failed() and queue.Retry in code; this package adds what a
// screen needs on top: listing and deleting pending jobs, retrying every failed job and listing
// batches.
package queuemanagement

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/queue"
)

// Job is a pending (or reserved) row of a database queue's jobs table.
type Job struct {
	ID          int64
	Queue       string
	Payload     string
	Attempts    int
	ReservedAt  *time.Time
	AvailableAt time.Time
	CreatedAt   time.Time
}

// Name is the registered job name from the payload, "" when it can't be read.
func (j Job) Name() string {
	var p struct {
		Job string `json:"job"`
	}
	_ = json.Unmarshal([]byte(j.Payload), &p)
	return p.Job
}

// IsReserved reports whether a worker holds the job.
func (j Job) IsReserved() bool { return j.ReservedAt != nil }

// jobs returns the jobs table query of a database queue connection ("" = the default one).
func jobs(ctx context.Context, connection string) (*db.Query, error) {
	cfg := config.From(ctx).Queue
	if connection == "" {
		connection = cfg.Default
	}
	conn, ok := cfg.Connections[connection]
	if !ok || conn.Driver != "database" {
		return nil, fmt.Errorf("queuemanagement: %q isn't a database queue connection", connection)
	}
	q := db.Table(conn.Table)
	if conn.Connection != "" {
		q = q.On(db.From(db.Connection(ctx, conn.Connection)))
	}
	return q, nil
}

// Pending returns the jobs of a database queue connection ("" = the default one), oldest
// first, only of queueName unless it's "".
func Pending(ctx context.Context, connection, queueName string) ([]Job, error) {
	q, err := jobs(ctx, connection)
	if err != nil {
		return nil, err
	}
	if queueName != "" {
		q = q.Where("queue", "=", queueName)
	}
	return q.Select("id", "queue", "payload", "attempts", "reserved_at", "available_at", "created_at").
		OrderBy("id").Get[Job](ctx)
}

// DeletePending deletes a pending job and reports whether it existed.
func DeletePending(ctx context.Context, connection string, id int64) (bool, error) {
	q, err := jobs(ctx, connection)
	if err != nil {
		return false, err
	}
	deleted, err := q.Where("id", "=", id).Delete(ctx)
	return deleted > 0, err
}

func failedJobs(ctx context.Context) (*queue.FailedJobs, error) {
	if failed := queue.From(ctx).Failed(); failed != nil {
		return failed, nil
	}
	return nil, fmt.Errorf("queuemanagement: failed jobs are discarded (config.Queue.Failed.Discard)")
}

// Failed returns the failed jobs, most recent first.
func Failed(ctx context.Context) ([]queue.FailedJob, error) {
	failed, err := failedJobs(ctx)
	if err != nil {
		return nil, err
	}
	return failed.All(ctx)
}

// RetryAll pushes every failed job back onto its queue (and forgets it), returning how many
// went back. It stops at the first job that can't be retried.
func RetryAll(ctx context.Context) (int, error) {
	all, err := Failed(ctx)
	if err != nil {
		return 0, err
	}
	for i, job := range all {
		if err := queue.Retry(ctx, job); err != nil {
			return i, fmt.Errorf("queuemanagement: retry %s: %w", job.ID, err)
		}
	}
	return len(all), nil
}

// Batches returns the job batches, most recent first, with their progress.
func Batches(ctx context.Context) ([]*queue.Batch, error) {
	cfg := config.From(ctx).Queue.Batches
	q := db.Table(cfg.Table)
	if cfg.Connection != "" {
		q = q.On(db.From(db.Connection(ctx, cfg.Connection)))
	}
	ids, err := q.OrderByDesc("created_at").Pluck[string](ctx, "id")
	if err != nil {
		return nil, err
	}
	batches := make([]*queue.Batch, 0, len(ids))
	for _, id := range ids {
		batch, ok, err := queue.FindBatch(ctx, queue.BatchID(id))
		if err != nil {
			return nil, err
		}
		if ok {
			batches = append(batches, batch)
		}
	}
	return batches, nil
}
