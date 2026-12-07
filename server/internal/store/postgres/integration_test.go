package postgres_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/TaoJinGe/todo-flow/server/internal/db"
	"github.com/TaoJinGe/todo-flow/server/internal/model"
	"github.com/TaoJinGe/todo-flow/server/internal/store"
	"github.com/TaoJinGe/todo-flow/server/internal/store/postgres"
	"github.com/TaoJinGe/todo-flow/server/migrations"
)

// TestPostgresIntegration is skipped unless TEST_DATABASE_URL points to a
// disposable PostgreSQL database. It verifies migrations, transactions and
// every SQL statement used by the PostgreSQL repositories.
func TestPostgresIntegration(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set TEST_DATABASE_URL to a disposable PostgreSQL database to run this test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	pool, err := db.Connect(ctx, databaseURL)
	if err != nil {
		t.Fatalf("db.Connect() error = %v", err)
	}
	t.Cleanup(pool.Close)

	if err := db.Migrate(ctx, pool, migrations.FS, nil); err != nil {
		t.Fatalf("first migration error = %v", err)
	}
	if err := db.Migrate(ctx, pool, migrations.FS, nil); err != nil {
		t.Fatalf("second migration must be a no-op, error = %v", err)
	}
	var migrationCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM schema_migrations`).Scan(&migrationCount); err != nil {
		t.Fatalf("read schema_migrations: %v", err)
	}
	if migrationCount < 1 {
		t.Fatalf("schema_migrations count = %d", migrationCount)
	}

	st := postgres.New(pool)
	suffix := uuid.NewString()[:8]
	alice, err := st.CreateUser(ctx, "alice-"+suffix+"@example.com", "hash-a")
	if err != nil {
		t.Fatalf("create alice: %v", err)
	}
	bob, err := st.CreateUser(ctx, "bob-"+suffix+"@example.com", "hash-b")
	if err != nil {
		t.Fatalf("create bob: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id IN ($1::uuid, $2::uuid)`, alice.ID.String(), bob.ID.String())
	})

	if _, err := st.CreateUser(ctx, "ALICE-"+suffix+"@example.com", "hash-c"); !errors.Is(err, store.ErrDuplicate) {
		t.Fatalf("duplicate email error = %v, want ErrDuplicate", err)
	}
	loaded, err := st.UserByEmail(ctx, "ALICE-"+suffix+"@example.com")
	if err != nil || loaded.ID != alice.ID {
		t.Fatalf("citext lookup failed: user=%+v err=%v", loaded, err)
	}

	aliceDevice, err := st.CreateDevice(ctx, alice.ID, "Alice desktop", "windows")
	if err != nil {
		t.Fatalf("create alice device: %v", err)
	}
	bobDevice, err := st.CreateDevice(ctx, bob.ID, "Bob desktop", "macos")
	if err != nil {
		t.Fatalf("create bob device: %v", err)
	}
	if err := st.TouchDevice(ctx, aliceDevice.ID); err != nil {
		t.Fatalf("touch device: %v", err)
	}
	if err := st.RevokeDevice(ctx, alice.ID, bobDevice.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("cross-user revoke error = %v, want ErrNotFound", err)
	}

	base := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	payload := func(title string, at time.Time) []byte {
		return []byte(`{"title":"` + title + `","updatedAt":"` + at.Format(time.RFC3339) + `"}`)
	}
	first := model.Mutation{
		MutationID: "m1", Entity: model.EntityTask, EntityID: "task-1", Op: "upsert",
		Payload: payload("one", base), UpdatedAt: base,
	}
	results, err := st.Push(ctx, alice.ID, []model.Mutation{first})
	if err != nil {
		t.Fatalf("push first: %v", err)
	}
	if len(results) != 1 || results[0].Status != model.StatusApplied {
		t.Fatalf("first push = %+v", results)
	}
	firstSeq := results[0].Seq

	duplicate, err := st.Push(ctx, alice.ID, []model.Mutation{first})
	if err != nil {
		t.Fatalf("push duplicate: %v", err)
	}
	if duplicate[0].Status != model.StatusDuplicate || duplicate[0].Seq != firstSeq {
		t.Fatalf("duplicate = %+v", duplicate[0])
	}

	stale := model.Mutation{
		MutationID: "m2", Entity: model.EntityTask, EntityID: "task-1", Op: "upsert",
		Payload: payload("stale", base.Add(-time.Hour)), UpdatedAt: base.Add(-time.Hour),
	}
	conflicts, err := st.Push(ctx, alice.ID, []model.Mutation{stale})
	if err != nil {
		t.Fatalf("push stale: %v", err)
	}
	if conflicts[0].Status != model.StatusConflict || !strings.Contains(string(conflicts[0].ServerPayload), "one") {
		t.Fatalf("conflict = %+v payload=%s", conflicts[0], conflicts[0].ServerPayload)
	}

	tombstone := model.Mutation{
		MutationID: "m3", Entity: model.EntityTask, EntityID: "task-1", Op: "upsert",
		Payload:   []byte(`{"title":"one","deletedAt":"` + base.Format(time.RFC3339) + `"}`),
		UpdatedAt: base, Deleted: true,
	}
	if applied, err := st.Push(ctx, alice.ID, []model.Mutation{tombstone}); err != nil || applied[0].Status != model.StatusApplied {
		t.Fatalf("tombstone push = %+v err=%v", applied, err)
	}

	newer := model.Mutation{
		MutationID: "m4", Entity: model.EntityTask, EntityID: "task-1", Op: "upsert",
		Payload: payload("two", base.Add(time.Hour)), UpdatedAt: base.Add(time.Hour),
	}
	if applied, err := st.Push(ctx, alice.ID, []model.Mutation{newer}); err != nil || applied[0].Status != model.StatusApplied {
		t.Fatalf("newer push = %+v err=%v", applied, err)
	}

	changes, hasMore, err := st.Pull(ctx, alice.ID, 0, 500)
	if err != nil {
		t.Fatalf("pull: %v", err)
	}
	if len(changes) != 1 || hasMore || !strings.Contains(string(changes[0].Payload), "two") {
		t.Fatalf("pull = %+v hasMore=%v", changes, hasMore)
	}
	if changes[0].Seq <= firstSeq {
		t.Fatalf("upsert seq %d did not advance past %d", changes[0].Seq, firstSeq)
	}

	bobChanges, _, err := st.Pull(ctx, bob.ID, 0, 500)
	if err != nil {
		t.Fatalf("bob pull: %v", err)
	}
	if len(bobChanges) != 0 {
		t.Fatalf("bob saw alice data: %+v", bobChanges)
	}

	devices, err := st.ListDevices(ctx, alice.ID)
	if err != nil {
		t.Fatalf("list devices: %v", err)
	}
	if len(devices) != 1 || devices[0].ID != aliceDevice.ID {
		t.Fatalf("devices = %+v", devices)
	}
	// Token version rotation invalidates the previous refresh version.
	next, rotated, err := st.RotateTokenVersion(ctx, alice.ID, aliceDevice.ID, 1)
	if err != nil || !rotated || next != 2 {
		t.Fatalf("rotate token version = %d,%v,%v", next, rotated, err)
	}
	if _, rotated, _ := st.RotateTokenVersion(ctx, alice.ID, aliceDevice.ID, 1); rotated {
		t.Fatal("stale token version should not rotate")
	}
	if refreshed, err := st.DeviceByID(ctx, aliceDevice.ID); err != nil || refreshed.TokenVersion != 2 {
		t.Fatalf("device token version = %+v err=%v", refreshed, err)
	}

	if err := st.RevokeDevice(ctx, alice.ID, aliceDevice.ID); err != nil {
		t.Fatalf("revoke own device: %v", err)
	}
	revoked, err := st.DeviceByID(ctx, aliceDevice.ID)
	if err != nil || !revoked.Revoked {
		t.Fatalf("device after revoke = %+v err=%v", revoked, err)
	}

	// Mutation retention removes idempotency records older than the cutoff.
	if pruned, err := st.PruneMutations(ctx, time.Now().Add(time.Hour)); err != nil || pruned == 0 {
		t.Fatalf("prune mutations = %d err=%v", pruned, err)
	}

	const lockedEmail = "lock@example.com"
	for i := 0; i < 5; i++ {
		if failures, _, err := st.RecordLoginFailure(ctx, lockedEmail); err != nil || failures != i+1 {
			t.Fatalf("record failure %d = %d err=%v", i, failures, err)
		}
	}
	if until, err := st.LoginLock(ctx, lockedEmail); err != nil || until.IsZero() {
		t.Fatalf("expected account lock, until=%v err=%v", until, err)
	}
	if err := st.ClearLoginFailures(ctx, lockedEmail); err != nil {
		t.Fatalf("clear login failures: %v", err)
	}
	if until, _ := st.LoginLock(ctx, lockedEmail); !until.IsZero() {
		t.Fatal("lock should be cleared")
	}

	oldQuota := store.MaxEntitiesPerUser
	store.MaxEntitiesPerUser = 1
	defer func() { store.MaxEntitiesPerUser = oldQuota }()
	quotaMutation := model.Mutation{
		MutationID: "quota-1", Entity: model.EntityTask, EntityID: "quota-task", Op: "upsert",
		Payload: []byte(`{"title":"quota"}`), UpdatedAt: time.Now().UTC(),
	}
	if _, err := st.Push(ctx, alice.ID, []model.Mutation{quotaMutation}); !errors.Is(err, store.ErrQuotaExceeded) {
		t.Fatalf("expected quota exceeded, got %v", err)
	}
}
