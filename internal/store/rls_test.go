package store_test

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/altovesper/santrilink/internal/keys"
	"github.com/altovesper/santrilink/internal/seed"
	"github.com/altovesper/santrilink/internal/store"
	"github.com/altovesper/santrilink/internal/store/sqlc"
)

// These tests need a Postgres where SANTRILINK_TEST_OWNER can create the
// schema and SANTRILINK_TEST_APP connects as santrilink_app. Without them
// the tests are skipped.
func open(t *testing.T) (*store.Store, store.Pesantren) {
	t.Helper()
	owner, app := os.Getenv("SANTRILINK_TEST_OWNER"), os.Getenv("SANTRILINK_TEST_APP")
	if owner == "" || app == "" {
		t.Skip("SANTRILINK_TEST_OWNER and SANTRILINK_TEST_APP not set")
	}
	ctx := context.Background()
	if err := store.Migrate(ctx, owner); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SANTRILINK_PASS_KEY", t.TempDir()+"/pass.key")
	priv, err := keys.Load()
	if err != nil {
		t.Fatal(err)
	}
	conn, err := pgx.Connect(ctx, owner)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	if err := seed.Load(ctx, conn, seed.Build(12), priv); err != nil {
		t.Fatal(err)
	}
	s, err := store.Open(ctx, app)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Pool.Close)
	s.Now = seed.Now
	p, err := s.PesantrenBySlug(ctx, seed.Slug)
	if err != nil {
		t.Fatal(err)
	}
	return s, p
}

func count(t *testing.T, s *store.Store, sc store.Scope, table string) int {
	t.Helper()
	var n int
	err := s.Tx(context.Background(), sc, func(_ *sqlc.Queries, tx pgx.Tx) error {
		return tx.QueryRow(context.Background(), "select count(*) from "+table).Scan(&n)
	})
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestTenantIsolation(t *testing.T) {
	s, p := open(t)
	staff := store.Scope{Pesantren: p.ID, Role: "pengurus"}
	if n := count(t, s, staff, "santri"); n != 83 {
		t.Fatalf("staff sees %d santri", n)
	}
	other := store.Scope{Pesantren: uuid.Must(uuid.NewV7()), Role: "pengurus"}
	for _, table := range []string{"santri", "users", "leave_requests", "duty_assignments", "audit_logs"} {
		if n := count(t, s, other, table); n != 0 {
			t.Fatalf("another pesantren sees %d rows of %s", n, table)
		}
	}
	if err := s.Tx(context.Background(), store.Scope{}, func(*sqlc.Queries, pgx.Tx) error { return nil }); err == nil {
		t.Fatal("a transaction without a pesantren must be refused")
	}
}

func TestWaliSeesOnlyTheirChild(t *testing.T) {
	s, p := open(t)
	var aminah uuid.UUID
	err := s.Tx(context.Background(), store.Scope{Pesantren: p.ID}, func(q *sqlc.Queries, _ pgx.Tx) error {
		u, err := q.UserByLogin(context.Background(), "aminah")
		aminah = u.ID
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	wali := store.Scope{Pesantren: p.ID, User: aminah, Role: "wali"}
	if n := count(t, s, wali, "santri"); n != 1 {
		t.Fatalf("wali sees %d santri", n)
	}
	if n := count(t, s, wali, "gate_scans"); n != 0 {
		t.Fatalf("wali sees %d gate scans", n)
	}
	var children []sqlc.ChildrenRow
	err = s.Tx(context.Background(), wali, func(q *sqlc.Queries, _ pgx.Tx) error {
		children, err = q.Children(context.Background())
		return err
	})
	if err != nil || len(children) != 1 || children[0].Name != "Ahmad Fauzi" {
		t.Fatalf("%v %+v", err, children)
	}
}

func TestDashboardCounts(t *testing.T) {
	s, p := open(t)
	var rows []sqlc.CampusCountsRow
	err := s.Tx(context.Background(), store.Scope{Pesantren: p.ID, Role: "pengurus"}, func(q *sqlc.Queries, _ pgx.Tx) error {
		var err error
		rows, err = q.CampusCounts(context.Background())
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int64{}
	for _, r := range rows {
		got[r.State] = r.N
	}
	if got["late"] != 3 || got["on_leave"] != 5 || got["on_campus"] != 75 {
		t.Fatalf("counts %v", got)
	}
}
