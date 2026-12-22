package leave

import (
	"errors"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 20, 13, 0, 0, 0, time.UTC)

func TestTwoLevelApproval(t *testing.T) {
	r := Request{Status: Submitted, ApprovalLevels: 2, ReturnDueAt: t0.Add(4 * time.Hour)}
	res, err := Apply(r, Event{Kind: EvApprove, Role: RoleMusyrif})
	if err != nil || res.Status != InReview || res.Level != 1 {
		t.Fatalf("level 1: %v %+v", err, res)
	}
	if _, err := Apply(res.Request, Event{Kind: EvApprove, Role: RoleMusyrif}); !errors.Is(err, ErrNotAllowed) {
		t.Fatalf("musyrif must not give level 2, got %v", err)
	}
	res, err = Apply(res.Request, Event{Kind: EvApprove, Role: RolePengasuh})
	if err != nil || res.Status != Approved || res.Level != 2 {
		t.Fatalf("level 2: %v %+v", err, res)
	}
}

func TestTransitions(t *testing.T) {
	due := t0.Add(4 * time.Hour)
	cases := []struct {
		name string
		from Status
		ev   Event
		to   Status
		err  bool
		late int
	}{
		{"one level approves", Submitted, Event{Kind: EvApprove, Role: RolePengurus}, Approved, false, 0},
		{"reject in review", InReview, Event{Kind: EvReject, Role: RolePengasuh}, Rejected, false, 0},
		{"wali cancels", Submitted, Event{Kind: EvCancel, Role: RoleWali}, Cancelled, false, 0},
		{"gate cannot approve", Submitted, Event{Kind: EvApprove, Role: RoleGate}, "", true, 0},
		{"scan out", Approved, Event{Kind: EvScanOut, Role: RoleGate}, Out, false, 0},
		{"scan out needs approval", InReview, Event{Kind: EvScanOut, Role: RoleGate}, "", true, 0},
		{"only gate scans", Approved, Event{Kind: EvScanOut, Role: RolePengurus}, "", true, 0},
		{"back on time", Out, Event{Kind: EvScanIn, Role: RoleGate, At: due.Add(-5 * time.Minute)}, Returned, false, 0},
		{"back 40 minutes late", Out, Event{Kind: EvScanIn, Role: RoleGate, At: due.Add(40 * time.Minute)}, ReturnedLate, false, 40},
		{"under a minute is on time", Out, Event{Kind: EvScanIn, Role: RoleGate, At: due.Add(30 * time.Second)}, Returned, false, 0},
		{"expire unused", Approved, Event{Kind: EvExpire, Role: RoleSystem}, Expired, false, 0},
		{"cannot cancel once out", Out, Event{Kind: EvCancel, Role: RoleWali}, "", true, 0},
		{"final stays final", Returned, Event{Kind: EvScanIn, Role: RoleGate}, "", true, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, err := Apply(Request{Status: c.from, ApprovalLevels: 1, ReturnDueAt: due}, c.ev)
			if c.err {
				if err == nil {
					t.Fatalf("expected an error, got %s", res.Status)
				}
				return
			}
			if err != nil || res.Status != c.to || res.From != c.from || res.To != c.to || res.LateMinutes != c.late {
				t.Fatalf("got %v %+v", err, res)
			}
		})
	}
}

func TestAutoApprove(t *testing.T) {
	short := Request{DepartAt: t0, ReturnDueAt: t0.Add(3 * time.Hour), AutoApproveMaxHours: 4}
	if Submit(short).Status != Approved {
		t.Fatal("3 hours under a 4 hour rule should be approved")
	}
	long := short
	long.ReturnDueAt = t0.Add(30 * time.Hour)
	if Submit(long).Status != Submitted {
		t.Fatal("30 hours should wait for review")
	}
}

func TestEveryStatusHasALabelAndTone(t *testing.T) {
	for _, s := range []Status{Submitted, InReview, Approved, Rejected, Cancelled, Out, Returned, ReturnedLate, Expired} {
		if s.Label() == string(s) || s.Tone() == "" {
			t.Fatalf("%s has no label or tone", s)
		}
	}
}

func TestOverdue(t *testing.T) {
	r := Request{Status: Out, ReturnDueAt: t0}
	if Overdue(r, t0) || !Overdue(r, t0.Add(2*time.Minute)) {
		t.Fatal("overdue starts one minute after the due time")
	}
}
