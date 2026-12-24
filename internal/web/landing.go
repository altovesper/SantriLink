package web

import (
	"net/http"
	"slices"
	"strconv"

	"github.com/jackc/pgx/v5"

	"github.com/altovesper/santrilink/internal/duty"
	"github.com/altovesper/santrilink/internal/seed"
	"github.com/altovesper/santrilink/internal/store"
	"github.com/altovesper/santrilink/internal/store/sqlc"
	"github.com/altovesper/santrilink/internal/ui"
	"github.com/altovesper/santrilink/web/templates"
)

func (s *Server) landing(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	d := templates.Landing{Pesantren: s.pesantren.Name, Sim: simulate(nil)}
	// Public page: scoped to the demo pesantren, with no user.
	err := s.Store.Tx(ctx, store.Scope{Pesantren: s.pesantren.ID}, func(q *sqlc.Queries, _ pgx.Tx) error {
		rooms, err := q.ListRooms(ctx, s.now())
		if err != nil {
			return err
		}
		santri, err := q.CountSantri(ctx, sqlc.CountSantriParams{})
		if err != nil {
			return err
		}
		leaves, err := q.CountLeaves(ctx, nil)
		if err != nil {
			return err
		}
		today := duty.DateOf(s.now())
		hist, err := q.DutyHistory(ctx, sqlc.DutyHistoryParams{Before: today.Time(), Since: today.AddDays(-60).Time()})
		if err != nil {
			return err
		}
		_, worst, err := fairnessFor(ctx, q, today.AddDays(-30).Time(), today.Time())
		if err != nil {
			return err
		}
		// The hero's day: a permit at noon, late returns at maghrib, tonight's
		// duty with its reason. All read from the same tables as the app.
		approved, err := q.ListLeaves(ctx, sqlc.ListLeavesParams{Statuses: []string{"approved"}, Lim: 1})
		if err != nil {
			return err
		}
		if len(approved) > 0 {
			l := approved[0]
			d.Day.Permit = templates.ScenePermit{
				Name: l.SantriName, Room: l.RoomName, Kind: l.TypeName, Pickup: l.PickupPerson,
				Depart: ui.DayMonth(l.DepartAt) + ", " + ui.Clock(l.DepartAt),
				Return: ui.DayMonth(l.ReturnDueAt) + ", " + ui.Clock(l.ReturnDueAt),
			}
		}
		out, err := q.ListLeaves(ctx, sqlc.ListLeavesParams{Statuses: []string{"out"}, Lim: 100})
		if err != nil {
			return err
		}
		now := s.now()
		slices.SortFunc(out, func(a, b sqlc.ListLeavesRow) int { return a.ReturnDueAt.Compare(b.ReturnDueAt) })
		for _, l := range out {
			if l.ReturnDueAt.Before(now) && len(d.Day.Late) < 3 {
				d.Day.Late = append(d.Day.Late, templates.SceneLate{
					Name: l.SantriName, Room: l.RoomName, Due: ui.Clock(l.ReturnDueAt),
					LateBy: ui.Minutes(int(now.Sub(l.ReturnDueAt).Minutes())),
				})
			}
		}
		w, err := loadWorld(ctx, q, today, 1)
		if err != nil {
			return err
		}
		tonight, err := q.TonightDuty(ctx, today.Time())
		if err != nil {
			return err
		}
		for _, c := range tonight {
			if c.SantriID == nil || len(d.Day.Duty) >= 5 {
				continue
			}
			d.Day.Duty = append(d.Day.Duty, templates.SceneDuty{
				Room: c.RoomName, Name: c.SantriName,
				Reason: ui.Reason(duty.ReasonCode(c.ReasonCode), c.ReasonFacts, c.SantriName, w.name),
				Count:  c.ReasonFacts.Count, Since: c.ReasonFacts.DaysSinceLast,
			})
		}
		if d.Day.Figures, err = figures(ctx, q); err != nil {
			return err
		}
		d.Day.Date = ui.Date(now)
		d.Day.Start = now.UnixMilli()
		d.Rooms = len(rooms)
		d.Santri = int(santri)
		d.Nights = len(hist)
		d.Spread = worst
		d.Figs = []templates.LandingFig{
			{Value: ui.Number(len(rooms)), Label: "kamar"},
			{Value: ui.Number(int(santri)), Label: "santri mukim"},
			{Value: ui.Number(len(hist)), Label: "malam piket tercatat, 60 hari"},
			{Value: "±" + strconv.Itoa(worst), Label: "selisih piket terbesar dalam satu kamar, 30 hari"},
			{Value: ui.Number(int(leaves)), Label: "izin dalam berbagai status"},
		}
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.render(w, r, templates.LandingPage(d))
}

// The landing demo room: five santri with a past month of duty.
var simRoom = []struct {
	id, name string
	before   int
	lastAgo  int
}{
	{"s1", "Ahmad", 6, 2}, {"s2", "Bilal", 5, 4}, {"s3", "Faris", 6, 1},
	{"s4", "Hamid", 5, 3}, {"s5", "Yusuf", 6, 5},
}

// simulate runs the real duty engine on the demo room. away lists the
// santri marked as on leave for the whole week.
func simulate(away []string) templates.Sim {
	start := seed.Today.AddDays(1)
	in := duty.Input{Rooms: []duty.Room{{ID: "kamar", Name: "Kamar Zaid"}}, Start: start, Days: 7, CountFrom: start.AddDays(-30)}
	names := map[string]string{}
	var out templates.Sim
	for _, sn := range simRoom {
		in.Santri = append(in.Santri, duty.Santri{ID: sn.id, Name: sn.name, RoomID: "kamar"})
		names[sn.id] = sn.name
		// Spread past nights back from the last one, five days apart.
		for i := range sn.before {
			in.History = append(in.History, duty.Past{SantriID: sn.id, Date: start.AddDays(-sn.lastAgo - 5*i)})
		}
		isAway := slices.Contains(away, sn.id)
		if isAway {
			in.Absences = append(in.Absences, duty.Absence{SantriID: sn.id, From: start, To: start.AddDays(6), Kind: duty.AbsenceLeave})
		}
		out.Santri = append(out.Santri, templates.SimSantri{ID: sn.id, Name: sn.name, Away: isAway, Before: sn.before, After: sn.before})
	}
	plan := duty.Plan(in)
	name := func(id string) string { return names[id] }
	for _, a := range plan.Assignments {
		n := templates.SimNight{Day: ui.Weekday(a.Date.Time()) + " " + strconv.Itoa(a.Date.Day), Gap: a.Gap()}
		if a.Gap() {
			n.Name = "Celah"
			n.Reason = "Semua penghuni izin atau piket semalam. Di aplikasi, mesin menyarankan meminjam dari kamar lain."
		} else {
			n.Name = names[a.SantriID]
			n.Reason = ui.Reason(a.Reason, a.Facts, n.Name, name)
			for i := range out.Santri {
				if out.Santri[i].ID == a.SantriID {
					out.Santri[i].After++
				}
			}
		}
		out.Nights = append(out.Nights, n)
	}
	lo, hi := 1<<30, 0
	for _, p := range out.Santri {
		out.Max = max(out.Max, p.After)
		if !p.Away {
			lo, hi = min(lo, p.After), max(hi, p.After)
		}
	}
	if hi >= lo {
		out.Spread = hi - lo
	}
	return out
}

func (s *Server) simulate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Pilihan tidak terbaca.", http.StatusBadRequest)
		return
	}
	away := r.Form["izin"]
	if len(away) > len(simRoom) {
		away = away[:len(simRoom)]
	}
	s.render(w, r, templates.SimPanel(simulate(away)))
}
