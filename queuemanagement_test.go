package queuemanagement_test

import (
	"context"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/queue"

	qm "github.com/jeffersongoncalves/laravel-go-queue-management"
)

type SendMail struct{ To string }

func (SendMail) Handle(context.Context) error { return nil }

func newApp(t *testing.T) context.Context {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Drivers:    []db.Driver{sqlite.Driver},
		Jobs:       []any{SendMail{}},
		Migrations: []db.Migration{{Name: "0001_01_01_000002_create_jobs_table", Run: queue.CreateTables}},
	}, laraveltest.Env(map[string]string{
		"DATABASE_URL":     "sqlite::memory:",
		"QUEUE_CONNECTION": "database",
	}), laraveltest.RefreshDatabase).Context()
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func TestPendingJobsAndFailedRetries(t *testing.T) {
	ctx := newApp(t)
	must(queue.Dispatch(ctx, SendMail{To: "ada@acme.com"}))
	must(queue.Dispatch(ctx, SendMail{To: "bob@acme.com"}))

	pending := must(qm.Pending(ctx, "", ""))
	if len(pending) != 2 || pending[0].Name() == "" || pending[0].IsReserved() {
		t.Fatalf("pending = %+v", pending)
	}
	if len(must(qm.Pending(ctx, "", "other"))) != 0 {
		t.Error("queue filter ignored")
	}
	if _, err := qm.Pending(ctx, "sync", ""); err == nil {
		t.Error("sync isn't a database queue")
	}

	// Turn the first job into a failed one, as the worker would.
	first := pending[0]
	if !must(qm.DeletePending(ctx, "", first.ID)) {
		t.Fatal("not deleted")
	}
	if err := db.Table("failed_jobs").Insert(ctx, db.Values{
		"job_id": "01a1cd68-56b9-7d71-b378-e1ee2d238aa1", "connection": "database", "queue": first.Queue,
		"payload": first.Payload, "error": "SMTP down", "failed_at": time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	failed := must(qm.Failed(ctx))
	if len(failed) != 1 || failed[0].Error != "SMTP down" {
		t.Fatalf("failed = %+v", failed)
	}

	if n := must(qm.RetryAll(ctx)); n != 1 {
		t.Errorf("retried %d", n)
	}
	if len(must(qm.Failed(ctx))) != 0 || len(must(qm.Pending(ctx, "", ""))) != 2 {
		t.Error("retry didn't move the job back")
	}
}

func TestBatchesWithProgress(t *testing.T) {
	ctx := newApp(t)
	must(queue.NewBatch(SendMail{To: "a"}, SendMail{To: "b"}).Name("Newsletter").Dispatch(ctx))
	batches := must(qm.Batches(ctx))
	if len(batches) != 1 || batches[0].Name != "Newsletter" || batches[0].TotalJobs != 2 || batches[0].Progress() != 0 {
		t.Fatalf("batches = %+v", batches)
	}
}
