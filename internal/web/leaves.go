package web

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/altovesper/santrilink/internal/leave"
	"github.com/altovesper/santrilink/internal/qr"
	"github.com/altovesper/santrilink/internal/store/sqlc"
	"github.com/altovesper/santrilink/internal/ui"
	"github.com/altovesper/santrilink/web/templates"
)

var leaveTabs = []struct {
	key, label, empty string
	statuses          []string
}{
	{"menunggu", "Menunggu", "Tidak ada izin yang menunggu keputusan.", []string{"submitted", "in_review"}},
	{"di-luar", "Di luar", "Tidak ada santri di luar pondok.", []string{"out"}},
	{"disetujui", "Disetujui", "Tidak ada izin yang siap dipakai.", []string{"approved"}},
	{"selesai", "Selesai", "Belum ada izin yang selesai.", []string{"returned", "returned_late", "rejected", "cancelled", "expired"}},
	{"semua", "Semua", "Belum ada izin.", nil},
}

func (s *Server) leaves(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	now := s.now()
	tab := r.URL.Query().Get("tab")
	sel := r.URL.Query().Get("sel")
	p := pageParam(r, "p")
	var d templates.Leaves
	err := s.tx(r, func(q *sqlc.Queries, _ pgx.Tx) error {
		d.Shell = s.shell(r, q, "izin", "Izin", "Izin")
		if tab == "" && sel != "" {
			if id, err := uuid.Parse(sel); err == nil {
				if l, err := q.Leave(ctx, id); err == nil {
					tab = tabFor(string(l.Status))
				}
			}
		}
		if tab == "" {
			tab = "menunggu"
		}
		var statuses []string
		for _, t := range leaveTabs {
			n, err := q.CountLeaves(ctx, t.statuses)
			if err != nil {
				return err
			}
			active := t.key == tab
			if active {
				statuses, d.Empty = t.statuses, t.empty
				d.Page = templates.Page{N: p, Total: int(n), Size: pageSize}
			}
			d.Tabs = append(d.Tabs, templates.Tab{Key: t.key, Label: t.label, Href: "/app/izin?tab=" + t.key, Count: int(n), Active: active})
		}
		d.Page.Href = func(n int) string { return "/app/izin?tab=" + tab + "&p=" + strconv.Itoa(n) + "&sel=" + sel }
		rows, err := q.ListLeaves(ctx, sqlc.ListLeavesParams{Statuses: statuses, Lim: pageSize, Off: int32((p - 1) * pageSize)})
		if err != nil {
			return err
		}
		for i, l := range rows {
			st := leave.Status(l.Status)
			row := templates.LeaveListRow{
				ID: l.ID.String(), Name: l.SantriName, Room: l.RoomName, Type: l.TypeName,
				Range:  ui.DayMonth(l.DepartAt) + " – " + ui.DayMonth(l.ReturnDueAt),
				Status: st.Label(), Tone: st.Tone(), Selected: l.ID.String() == sel,
				Href: "/app/izin?tab=" + tab + "&p=" + strconv.Itoa(p) + "&sel=" + l.ID.String(),
			}
			row.Sub = leaveRow(l, now).Next
			if st == leave.Out {
				row.Sub = "kembali " + ui.When(l.ReturnDueAt, now)
				if leave.Overdue(leave.Request{Status: st, ReturnDueAt: l.ReturnDueAt}, now) {
					row.Status, row.Tone = "Terlambat", "late"
					row.Sub = "lewat " + ui.Minutes(int(now.Sub(l.ReturnDueAt).Minutes()))
				}
			} else if st == leave.Approved {
				row.Sub = "keluar " + ui.When(l.DepartAt, now)
			} else if st.Final() {
				row.Sub = ui.DayMonth(l.UpdatedAt)
			}
			if sel == "" && i == 0 {
				sel = row.ID
				row.Selected = true
			}
			d.Rows = append(d.Rows, row)
		}
		if id, err := uuid.Parse(sel); err == nil {
			v, err := s.leaveView(ctx, q, r, id)
			if err != nil {
				return err
			}
			d.Detail = &v
		}
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	switch r.URL.Query().Get("ok") {
	case "setujui":
		d.Flash = "Izin disetujui. Wali dikabari."
	case "tolak":
		d.Flash = "Izin ditolak. Wali dikabari beserta catatan Anda."
	}
	s.render(w, r, templates.LeavesPage(d))
}

func tabFor(status string) string {
	for _, t := range leaveTabs[:4] {
		for _, st := range t.statuses {
			if st == status {
				return t.key
			}
		}
	}
	return "semua"
}

var eventLabels = map[string]string{
	"submitted": "Diajukan", "in_review": "Persetujuan tingkat 1", "approved": "Disetujui",
	"rejected": "Ditolak", "cancelled": "Dibatalkan", "out": "Keluar lewat gerbang",
	"returned": "Kembali lewat gerbang", "returned_late": "Kembali terlambat", "expired": "Kedaluwarsa",
}

func (s *Server) leaveView(ctx context.Context, q *sqlc.Queries, r *http.Request, id uuid.UUID) (templates.LeaveView, error) {
	now := s.now()
	l, err := q.Leave(ctx, id)
	if err != nil {
		return templates.LeaveView{}, err
	}
	st := leave.Status(l.Status)
	v := templates.LeaveView{
		ID: l.ID.String(), Name: l.SantriName, NIS: l.Nis, Room: l.RoomName, Type: l.TypeName,
		Status: st.Label(), Tone: st.Tone(),
		Depart: ui.DayMonth(l.DepartAt) + " · " + ui.Clock(l.DepartAt), Due: ui.DayMonth(l.ReturnDueAt) + " · " + ui.Clock(l.ReturnDueAt),
		Length: ui.Duration(l.DepartAt, l.ReturnDueAt), Destination: l.Destination, Pickup: l.PickupPerson, Reason: l.Reason,
		SubmittedBy: l.SubmittedByName,
	}
	need := int(l.Approvals) + 1
	switch st {
	case leave.Submitted, leave.InReview:
		v.StatusNote = "butuh " + strconv.Itoa(int(l.ApprovalLevels)) + " persetujuan, sudah " + strconv.Itoa(int(l.Approvals))
		role := leave.Role(sessionOf(r).Role)
		if role.Level() >= need {
			v.CanApprove, v.CanReject = true, true
			v.ApproveLabel = "Setujui"
			if need < int(l.ApprovalLevels) {
				v.ApproveLabel = "Setujui, teruskan ke pengasuh"
			}
		} else {
			v.CanReject = role.Level() > 0
			v.Blocked = "Persetujuan tingkat " + strconv.Itoa(need) + " hanya bisa diberikan pengasuh."
		}
	case leave.Out:
		v.StatusNote = "kembali paling lambat " + ui.When(l.ReturnDueAt, now)
		if leave.Overdue(leave.Request{Status: st, ReturnDueAt: l.ReturnDueAt}, now) {
			v.Status, v.Tone = "Terlambat kembali", "late"
			v.StatusNote = "lewat " + ui.Minutes(int(now.Sub(l.ReturnDueAt).Minutes())) + " dari batas"
		}
	case leave.Approved:
		v.StatusNote = "surat izin aktif, belum dipindai"
	default:
		v.StatusNote = "diperbarui " + ui.When(l.UpdatedAt, now)
	}
	events, err := q.LeaveEvents(ctx, id)
	if err != nil {
		return v, err
	}
	for _, e := range events {
		label := eventLabels[string(e.ToStatus)]
		if e.ToStatus == sqlc.LeaveStatusApproved && e.ActorRole == "pengasuh" {
			label = "Disetujui pengasuh"
		}
		if e.ToStatus == sqlc.LeaveStatusApproved && e.ActorRole == "" {
			label = "Disetujui otomatis"
		}
		who := e.ActorName
		if e.ActorRole == "" {
			who = ""
		}
		v.Events = append(v.Events, templates.Event{Label: label, Who: who, When: ui.When(e.At, now), Note: e.Note, Done: true})
	}
	// The steps still ahead, so the wali and pengurus see the whole road.
	ahead := map[leave.Status][]string{
		leave.Submitted: {"Persetujuan", "Keluar lewat gerbang", "Kembali lewat gerbang"},
		leave.InReview:  {"Persetujuan pengasuh", "Keluar lewat gerbang", "Kembali lewat gerbang"},
		leave.Approved:  {"Keluar lewat gerbang", "Kembali lewat gerbang"},
		leave.Out:       {"Kembali lewat gerbang"},
	}[st]
	for _, a := range ahead {
		v.Events = append(v.Events, templates.Event{Label: a})
	}
	if st == leave.Approved || st == leave.Out {
		p, err := q.PassForLeave(ctx, id)
		if err == nil && p.RevokedAt == nil {
			svg, err := qr.SVG(p.Token, "Surat izin "+l.SantriName)
			if err != nil {
				return v, err
			}
			v.QR, v.PassToken = svg, p.Token
			v.PassValid = "Berlaku " + ui.DayMonth(p.ValidFrom) + " " + ui.Clock(p.ValidFrom) + " – " + ui.DayMonth(p.ValidUntil) + " " + ui.Clock(p.ValidUntil)
		} else if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return v, err
		}
	}
	return v, nil
}

// leaveDecide approves or rejects at the user's level.
func (s *Server) leaveDecide(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	action := r.FormValue("action")
	kind := map[string]leave.Kind{"setujui": leave.EvApprove, "tolak": leave.EvReject}[action]
	if kind == "" {
		http.Error(w, "Langkah tidak dikenal.", http.StatusBadRequest)
		return
	}
	note := strings.TrimSpace(r.FormValue("note"))
	var v templates.LeaveView
	var done bool
	err = s.tx(r, func(q *sqlc.Queries, _ pgx.Tx) error {
		_, err := s.applyLeave(ctx, q, step{id: id, kind: kind, role: leave.Role(sessionOf(r).Role), note: note, at: s.now()})
		var te leave.TransitionError
		if errors.Is(err, leave.ErrNotAllowed) || errors.Is(err, leave.ErrFinal) || errors.As(err, &te) {
			v, err = s.leaveView(ctx, q, r, id)
			v.Error = "Tidak tersimpan: izin ini sudah diputuskan orang lain atau butuh peran lain. Tampilan di bawah sudah diperbarui."
			return err
		}
		done = err == nil
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if done {
		s.publishFigures(ctx)
		w.Header().Set("HX-Location", "/app/izin?sel="+id.String()+"&ok="+url.QueryEscape(action))
		return
	}
	s.render(w, r, templates.LeaveDetail(v))
}
