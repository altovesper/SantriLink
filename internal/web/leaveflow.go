package web

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/altovesper/santrilink/internal/leave"
	"github.com/altovesper/santrilink/internal/pass"
	"github.com/altovesper/santrilink/internal/store/sqlc"
)

// step moves one leave request through the state machine and records every
// side effect: the event row, an approval, a signed pass, a gate scan and
// the wali's notification. Web, wali PWA and gate all come through here.
type step struct {
	id      uuid.UUID
	kind    leave.Kind
	role    leave.Role
	note    string
	scanID  uuid.UUID // gate scans carry the id made on the phone
	gate    uuid.UUID
	offline bool
	at      time.Time
}

func (s *Server) applyLeave(ctx context.Context, q *sqlc.Queries, st step) (leave.Result, error) {
	row, err := q.LeaveForUpdate(ctx, st.id)
	if err != nil {
		return leave.Result{}, err
	}
	lt, err := q.LeaveType(ctx, row.LeaveTypeID)
	if err != nil {
		return leave.Result{}, err
	}
	req := leave.Request{
		Status: leave.Status(row.Status), ApprovalLevels: int(lt.ApprovalLevels), Approvals: int(row.Approvals),
		DepartAt: row.DepartAt, ReturnDueAt: row.ReturnDueAt,
	}
	res, err := leave.Apply(req, leave.Event{Kind: st.kind, Role: st.role, At: st.at})
	if err != nil {
		return res, err
	}
	if err := q.UpdateLeave(ctx, sqlc.UpdateLeaveParams{ID: st.id, Status: sqlc.LeaveStatus(res.Status), Approvals: int32(res.Approvals), At: st.at}); err != nil {
		return res, err
	}
	from := sqlc.LeaveStatus(res.From)
	if err := q.InsertLeaveEvent(ctx, sqlc.InsertLeaveEventParams{
		LeaveRequestID: st.id, FromStatus: &from, ToStatus: sqlc.LeaveStatus(res.To), Note: st.note, At: st.at,
	}); err != nil {
		return res, err
	}
	switch st.kind {
	case leave.EvApprove, leave.EvReject:
		decision := sqlc.ApprovalDecisionApproved
		level := res.Level
		if st.kind == leave.EvReject {
			decision, level = sqlc.ApprovalDecisionRejected, req.Approvals+1
		}
		if err := q.InsertApproval(ctx, sqlc.InsertApprovalParams{
			LeaveRequestID: st.id, Level: int32(level), Decision: decision, Note: st.note, At: st.at,
		}); err != nil {
			return res, err
		}
		if res.Status == leave.Approved {
			if err := s.issuePass(ctx, q, row.ID, row.SantriID, row.DepartAt, row.ReturnDueAt); err != nil {
				return res, err
			}
			err = s.notifyWali(ctx, q, row, "leave_approved", st.at)
		} else if res.Status == leave.Rejected {
			err = s.notifyWali(ctx, q, row, "leave_rejected", st.at)
		}
	case leave.EvCancel:
		err = q.RevokePass(ctx, sqlc.RevokePassParams{LeaveRequestID: st.id, At: &st.at})
	case leave.EvScanOut, leave.EvScanIn:
		p, perr := q.PassForLeave(ctx, st.id)
		if perr != nil {
			return res, perr
		}
		dir := sqlc.ScanDirectionOut
		tpl := "santri_out"
		if st.kind == leave.EvScanIn {
			dir, tpl = sqlc.ScanDirectionIn, "santri_in"
			if res.Status == leave.ReturnedLate {
				tpl = "santri_late"
			}
		}
		if _, err := q.InsertScan(ctx, sqlc.InsertScanParams{
			ID: st.scanID, LeavePassID: p.ID, GateID: st.gate, Direction: dir,
			ScannedAt: st.at, LateMinutes: int32(res.LateMinutes), CapturedOffline: st.offline,
		}); err != nil {
			return res, err
		}
		err = s.notifyWali(ctx, q, row, tpl, st.at)
	}
	return res, err
}

func (s *Server) issuePass(ctx context.Context, q *sqlc.Queries, leaveID, santriID uuid.UUID, depart, due time.Time) error {
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	from, until := depart.Add(-2*time.Hour), due.Add(12*time.Hour)
	tok, err := pass.Sign(s.Key, pass.Claims{
		PassID: id.String(), SantriID: santriID.String(), Pesantren: s.Slug,
		ValidFrom: from.Unix(), ValidUntil: until.Unix(),
	})
	if err != nil {
		return err
	}
	_, err = q.InsertPassWithID(ctx, sqlc.InsertPassWithIDParams{ID: id, LeaveRequestID: leaveID, Token: tok, ValidFrom: from, ValidUntil: until})
	return err
}

func (s *Server) notifyWali(ctx context.Context, q *sqlc.Queries, row sqlc.LeaveRequest, tpl string, at time.Time) error {
	payload, _ := json.Marshal(map[string]any{"leave": row.ID, "santri": row.SantriID, "due": row.ReturnDueAt})
	gs, err := q.Guardians(ctx, row.SantriID)
	if err != nil {
		return err
	}
	for _, g := range gs {
		if err := q.InsertNotification(ctx, sqlc.InsertNotificationParams{
			RecipientID: g.ID, Template: tpl, Payload: payload, Channel: sqlc.NotificationChannelWhatsappPreview, SentAt: at,
		}); err != nil {
			return err
		}
	}
	return nil
}
