package web

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/altovesper/santrilink/internal/duty"
	"github.com/altovesper/santrilink/internal/leave"
	"github.com/altovesper/santrilink/internal/store"
	"github.com/altovesper/santrilink/internal/store/sqlc"
	"github.com/altovesper/santrilink/internal/ui"
	"github.com/altovesper/santrilink/web/templates"
)

const pageSize = 5

var waitingStatuses = []string{"submitted", "in_review"}

func (s *Server) shell(r *http.Request, q *sqlc.Queries, active, title, crumb string) templates.Shell {
	sess := sessionOf(r)
	n, _ := q.CountLeaves(r.Context(), waitingStatuses)
	return templates.Shell{
		Title: title, Active: active, Crumb: crumb,
		UserName: sess.Name, UserRole: ui.Role(sess.Role),
		Pesantren: s.pesantren.Name, Clock: s.clock(), ClockStart: strconv.FormatInt(s.now().UnixMilli(), 10), Waiting: int(n),
		Waktu: ui.Waktu(s.now()),
	}
}

func pageParam(r *http.Request, name string) int {
	n, err := strconv.Atoi(r.URL.Query().Get(name))
	if err != nil || n < 1 {
		return 1
	}
	return n
}

// figures reads the three dashboard numbers.
func figures(ctx context.Context, q *sqlc.Queries) (templates.Figures, error) {
	rows, err := q.CampusCounts(ctx)
	var f templates.Figures
	for _, r := range rows {
		switch r.State {
		case "late":
			f.Late = int(r.N)
		case "on_leave":
			f.OnLeave = int(r.N)
		default:
			f.OnCampus = int(r.N)
		}
	}
	f.Total = f.Late + f.OnLeave + f.OnCampus
	return f, err
}

// publishFigures pushes fresh numbers to every open dashboard.
func (s *Server) publishFigures(ctx context.Context) {
	var f templates.Figures
	err := s.Store.Tx(ctx, store.Scope{Pesantren: s.pesantren.ID, Role: "pengurus"}, func(q *sqlc.Queries, _ pgx.Tx) error {
		var err error
		f, err = figures(ctx, q)
		return err
	})
	if err != nil {
		s.log.Error("publish figures", "err", err)
		return
	}
	f.Bump = true
	s.Hub.Publish(s.pesantren.ID, "figures", templates.FiguresPanel(f))
}

func leaveRow(l sqlc.ListLeavesRow, now interface{ Unix() int64 }) templates.LeaveRow {
	st := leave.Status(l.Status)
	next := st.Label()
	switch st {
	case leave.Submitted:
		next = "Menunggu musyrif"
	case leave.InReview:
		if l.Approvals < l.ApprovalLevels {
			next = "Menunggu pengasuh"
		}
	}
	return templates.LeaveRow{
		ID: l.ID.String(), Name: l.SantriName, Room: l.RoomName, Type: l.TypeName,
		When: ui.DayMonth(l.DepartAt) + ", " + ui.Clock(l.DepartAt), Status: st.Label(), Tone: st.Tone(), Next: next,
	}
}

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	now := s.now()
	var d templates.Dashboard
	err := s.tx(r, func(q *sqlc.Queries, _ pgx.Tx) error {
		d.Shell = s.shell(r, q, "dasbor", "Dasbor", "Dasbor")
		var err error
		if d.Figures, err = figures(ctx, q); err != nil {
			return err
		}
		d.Figures.Updated = ui.Clock(now)

		out, err := q.ListLeaves(ctx, sqlc.ListLeavesParams{Statuses: []string{"out"}, Lim: 100})
		if err != nil {
			return err
		}
		slices.SortFunc(out, func(a, b sqlc.ListLeavesRow) int { return a.ReturnDueAt.Compare(b.ReturnDueAt) })
		for _, l := range out {
			if l.ReturnDueAt.Before(now) {
				d.Late = append(d.Late, templates.LateRow{
					LeaveID: l.ID.String(), Name: l.SantriName, Room: l.RoomName,
					Due: ui.Clock(l.ReturnDueAt), LateBy: ui.Minutes(int(now.Sub(l.ReturnDueAt).Minutes())),
					Pickup: l.PickupPerson,
				})
			}
		}

		p := pageParam(r, "p")
		total, err := q.CountLeaves(ctx, waitingStatuses)
		if err != nil {
			return err
		}
		waiting, err := q.ListLeaves(ctx, sqlc.ListLeavesParams{Statuses: waitingStatuses, Lim: pageSize, Off: int32((p - 1) * pageSize)})
		if err != nil {
			return err
		}
		for _, l := range waiting {
			d.Waiting = append(d.Waiting, leaveRow(l, now))
		}
		d.WaitingPage = templates.Page{N: p, Total: int(total), Size: pageSize, Href: func(n int) string { return "/app?p=" + strconv.Itoa(n) }}

		today := duty.DateOf(now)
		tonight, err := q.TonightDuty(ctx, today.Time())
		if err != nil {
			return err
		}
		for _, c := range tonight {
			cell := templates.TonightCell{Room: c.RoomName, Name: c.SantriName, Gap: c.SantriID == nil}
			if cell.Gap {
				d.Gaps++
			}
			d.Tonight = append(d.Tonight, cell)
		}
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	d.TonightDate = ui.Date(now)
	d.Greeting = greeting(now.Hour(), sessionOf(r).Name)
	s.render(w, r, templates.DashboardPage(d))
}

func greeting(hour int, full string) string {
	name := ui.FirstName(full)
	switch {
	case strings.HasPrefix(full, "KH."):
		name = "Kyai " + name
	case strings.HasPrefix(full, "Ustadz"):
		name = "Ustadz " + name
	}
	switch {
	case hour >= 18 || hour < 3:
		return "Malam ini di pondok, " + name + "."
	case hour < 11:
		return "Pagi ini di pondok, " + name + "."
	}
	return "Siang ini di pondok, " + name + "."
}
