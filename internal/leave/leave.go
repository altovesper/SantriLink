// Package leave is the state machine of a leave request, from submission to
// the gate scan back in. Web and PWA handlers both go through Apply, so a
// status can only change along the arrows in docs/ERD.md section 2.
package leave

import (
	"errors"
	"fmt"
	"time"
)

// Status mirrors the leave_status enum in Postgres.
type Status string

const (
	Submitted    Status = "submitted"
	InReview     Status = "in_review"
	Approved     Status = "approved"
	Rejected     Status = "rejected"
	Cancelled    Status = "cancelled"
	Out          Status = "out"
	Returned     Status = "returned"
	ReturnedLate Status = "returned_late"
	Expired      Status = "expired"
)

// Label is the Indonesian word shown on every surface for a status.
func (s Status) Label() string {
	switch s {
	case Submitted:
		return "Diajukan"
	case InReview:
		return "Ditinjau"
	case Approved:
		return "Disetujui"
	case Rejected:
		return "Ditolak"
	case Cancelled:
		return "Dibatalkan"
	case Out:
		return "Di luar"
	case Returned:
		return "Kembali"
	case ReturnedLate:
		return "Terlambat kembali"
	case Expired:
		return "Kedaluwarsa"
	}
	return string(s)
}

// Tone groups statuses by the colour token they are written in.
func (s Status) Tone() string {
	switch s {
	case Approved, Returned:
		return "ok"
	case ReturnedLate, InReview, Submitted:
		return "late"
	case Rejected:
		return "no"
	case Out:
		return "olive"
	}
	return "muted"
}

// Final reports whether no further event can change the request.
func (s Status) Final() bool {
	switch s {
	case Rejected, Cancelled, Returned, ReturnedLate, Expired:
		return true
	}
	return false
}

// Kind is the event that moves a request.
type Kind string

const (
	EvApprove Kind = "approve"
	EvReject  Kind = "reject"
	EvCancel  Kind = "cancel"
	EvScanOut Kind = "scan_out"
	EvScanIn  Kind = "scan_in"
	EvExpire  Kind = "expire"
)

// Role of whoever triggers the event; approvals check the level it holds.
type Role string

const (
	RolePengasuh Role = "pengasuh"
	RolePengurus Role = "pengurus"
	RoleMusyrif  Role = "musyrif"
	RoleGate     Role = "petugas_gerbang"
	RoleWali     Role = "wali"
	RoleSystem   Role = "system"
)

// Level is the highest approval level a role may give.
func (r Role) Level() int {
	switch r {
	case RolePengasuh:
		return 2
	case RolePengurus, RoleMusyrif:
		return 1
	}
	return 0
}

// Request is what the machine needs to know about a leave request.
type Request struct {
	Status         Status
	ApprovalLevels int // 1 or 2, from the leave type
	Approvals      int // approvals given so far
	ReturnDueAt    time.Time
	// Requests up to this many hours are approved on submission; 0 is off.
	AutoApproveMaxHours int
	DepartAt            time.Time
}

// Event is one thing that happened to a request.
type Event struct {
	Kind Kind
	Role Role
	At   time.Time
}

// Result is the new state plus facts worth storing with the event.
type Result struct {
	Request
	From, To    Status
	LateMinutes int
	// Level of the approval recorded, when the event was an approval.
	Level int
}

// Errors returned for events that do not fit the current state.
var (
	ErrFinal      = errors.New("izin sudah selesai dan tidak bisa diubah")
	ErrNotAllowed = errors.New("peran ini tidak boleh melakukan langkah ini")
)

// TransitionError names the move that was refused.
type TransitionError struct {
	From Status
	Kind Kind
}

func (e TransitionError) Error() string {
	return fmt.Sprintf("tidak bisa %s saat izin berstatus %s", e.Kind, e.From.Label())
}

// Submit returns the first status of a new request: approved right away
// when the auto rule covers it, otherwise submitted.
func Submit(r Request) Request {
	r.Status = Submitted
	hours := int(r.ReturnDueAt.Sub(r.DepartAt).Hours())
	if r.AutoApproveMaxHours > 0 && hours <= r.AutoApproveMaxHours {
		r.Status = Approved
	}
	return r
}

// Apply moves the request by one event, or explains why it cannot.
func Apply(r Request, ev Event) (Result, error) {
	res := Result{Request: r, From: r.Status}
	if r.Status.Final() {
		return res, ErrFinal
	}
	refuse := func() (Result, error) { return res, TransitionError{r.Status, ev.Kind} }
	switch ev.Kind {
	case EvApprove:
		if r.Status != Submitted && r.Status != InReview {
			return refuse()
		}
		next := r.Approvals + 1
		if ev.Role.Level() < next {
			return res, ErrNotAllowed
		}
		res.Approvals, res.Level = next, next
		res.Status = InReview
		if next >= max(r.ApprovalLevels, 1) {
			res.Status = Approved
		}
	case EvReject:
		if r.Status != Submitted && r.Status != InReview {
			return refuse()
		}
		if ev.Role.Level() == 0 {
			return res, ErrNotAllowed
		}
		res.Status = Rejected
	case EvCancel:
		if r.Status != Submitted && r.Status != InReview && r.Status != Approved {
			return refuse()
		}
		if ev.Role != RoleWali && ev.Role.Level() == 0 {
			return res, ErrNotAllowed
		}
		res.Status = Cancelled
	case EvScanOut:
		if r.Status != Approved {
			return refuse()
		}
		if ev.Role != RoleGate {
			return res, ErrNotAllowed
		}
		res.Status = Out
	case EvScanIn:
		if r.Status != Out {
			return refuse()
		}
		if ev.Role != RoleGate {
			return res, ErrNotAllowed
		}
		res.Status = Returned
		if late := ev.At.Sub(r.ReturnDueAt); late >= time.Minute {
			res.Status = ReturnedLate
			res.LateMinutes = int(late.Minutes())
		}
	case EvExpire:
		if r.Status != Approved || ev.Role != RoleSystem {
			return refuse()
		}
		res.Status = Expired
	default:
		return refuse()
	}
	res.To = res.Status
	return res, nil
}

// Overdue reports whether a santri who is out should be back by now.
func Overdue(r Request, now time.Time) bool {
	return r.Status == Out && now.Sub(r.ReturnDueAt) >= time.Minute
}
