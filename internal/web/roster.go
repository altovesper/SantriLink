package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/altovesper/santrilink/internal/duty"
	"github.com/altovesper/santrilink/internal/store/sqlc"
	"github.com/altovesper/santrilink/internal/ui"
	"github.com/altovesper/santrilink/web/templates"
)

const rosterDays = 14

// world is what the engine and the screens need to know about the
// pesantren for a period: rooms, residents, history and absences.
type world struct {
	in     duty.Input
	names  map[string]string // santri and room ids to names
	rooms  []sqlc.ListRoomsRow
	people map[string]sqlc.ListResidentsRow
}

func loadWorld(ctx context.Context, q *sqlc.Queries, start duty.Date, days int) (world, error) {
	w := world{names: map[string]string{}, people: map[string]sqlc.ListResidentsRow{}}
	w.in = duty.Input{Start: start, Days: days, CountFrom: start.AddDays(-30)}
	rooms, err := q.ListRooms(ctx, start.Time())
	if err != nil {
		return w, err
	}
	w.rooms = rooms
	for _, r := range rooms {
		w.in.Rooms = append(w.in.Rooms, duty.Room{ID: r.ID.String(), Name: r.Name})
		w.names[r.ID.String()] = r.Name
	}
	residents, err := q.ListResidents(ctx, start.Time())
	if err != nil {
		return w, err
	}
	for _, s := range residents {
		id := s.ID.String()
		w.in.Santri = append(w.in.Santri, duty.Santri{ID: id, Name: s.Name, RoomID: s.RoomID.String()})
		w.names[id] = s.Name
		w.people[id] = s
	}
	hist, err := q.DutyHistory(ctx, sqlc.DutyHistoryParams{Before: start.Time(), Since: start.AddDays(-60).Time()})
	if err != nil {
		return w, err
	}
	for _, h := range hist {
		w.in.History = append(w.in.History, duty.Past{SantriID: h.SantriID.String(), Date: duty.DateOf(h.DutyDate)})
	}
	until := start.AddDays(days - 1)
	conds, err := q.ListConditions(ctx, sqlc.ListConditionsParams{Since: start.Time(), Until: until.Time()})
	if err != nil {
		return w, err
	}
	for _, c := range conds {
		kind := duty.AbsenceSick
		if c.Kind == sqlc.ConditionKindExempt {
			kind = duty.AbsenceExempt
		}
		w.in.Absences = append(w.in.Absences, duty.Absence{SantriID: c.SantriID.String(), From: duty.DateOf(c.FromDate), To: duty.DateOf(c.ToDate), Kind: kind})
	}
	leaves, err := q.LeaveAbsences(ctx, sqlc.LeaveAbsencesParams{Since: start.Time(), Until: until.Time()})
	if err != nil {
		return w, err
	}
	for _, l := range leaves {
		w.in.Absences = append(w.in.Absences, duty.Absence{
			SantriID: l.SantriID.String(), From: duty.DateOf(l.DepartAt.In(ui.WIB)), To: duty.DateOf(l.ReturnDueAt.In(ui.WIB)), Kind: duty.AbsenceLeave,
		})
	}
	return w, nil
}

func (w world) name(id string) string {
	if n, ok := w.names[id]; ok {
		return n
	}
	return "?"
}

// short splits "Ahmad Fauzi" into "Ahmad" and "F." for a grid cell.
func short(name string) (string, string) {
	parts := strings.Fields(name)
	if len(parts) < 2 {
		return name, ""
	}
	return parts[0], string([]rune(parts[1])[:1]) + "."
}

func (s *Server) roster(w http.ResponseWriter, r *http.Request) {
	s.renderRoster(w, r, r.URL.Query().Get("roster"), r.URL.Query().Get("sel"), flashOf(r), r.URL.Query().Get("warn"))
}

func flashOf(r *http.Request) string {
	switch r.URL.Query().Get("ok") {
	case "susun":
		return "Draf disusun. Periksa celah, lalu terbitkan."
	case "terbit":
		return "Jadwal terbit. Musyrif tiap kamar sudah dikabari."
	}
	return ""
}

func (s *Server) renderRoster(w http.ResponseWriter, r *http.Request, rosterID, sel, flash, warn string) {
	ctx := r.Context()
	now := s.now()
	today := duty.DateOf(now)
	var d templates.Roster
	err := s.tx(r, func(q *sqlc.Queries, _ pgx.Tx) error {
		d.Shell = s.shell(r, q, "piket", "Piket malam", "Piket malam")
		rosters, err := q.ListRosters(ctx, today.Time())
		if err != nil {
			return err
		}
		if len(rosters) == 0 {
			return pgx.ErrNoRows
		}
		cur := rosters[0]
		for _, ro := range rosters {
			if ro.ID.String() == rosterID {
				cur = ro
			}
		}
		last := rosters[len(rosters)-1]
		d.CanSusun = last.Status == sqlc.RosterStatusPublished
		next := duty.DateOf(last.PeriodEnd).AddDays(1)
		d.NextLabel = ui.DayMonth(next.Time()) + "–" + ui.DayMonth(next.AddDays(rosterDays-1).Time())
		for _, ro := range rosters {
			label := "Terbit · "
			if ro.Status == sqlc.RosterStatusDraft {
				label = "Draf · "
			}
			label += ui.DayMonth(ro.PeriodStart) + "–" + ui.DayMonth(ro.PeriodEnd)
			d.Tabs = append(d.Tabs, templates.RosterTab{
				ID: ro.ID.String(), Label: label, Href: "/app/piket?roster=" + ro.ID.String(),
				Active: ro.ID == cur.ID, Draft: ro.Status == sqlc.RosterStatusDraft,
			})
		}
		d.RosterID = cur.ID.String()
		d.Draft = cur.Status == sqlc.RosterStatusDraft
		d.Period = ui.DayMonth(cur.PeriodStart) + " – " + ui.Date(cur.PeriodEnd)
		changes, _ := q.CountRosterChanges(ctx, cur.ID)
		d.Changes = int(changes)
		if d.Draft {
			d.State = "Draf disusun mesin " + cur.EngineVersion + ", belum dikirim ke musyrif."
		} else if cur.PublishedAt != nil {
			d.State = "Terbit " + ui.DateTime(*cur.PublishedAt) + " · mesin " + cur.EngineVersion
		}

		cells, err := q.RosterAssignments(ctx, cur.ID)
		if err != nil {
			return err
		}
		start := duty.DateOf(cur.PeriodStart)
		if !d.Draft && start.Before(today) {
			start = today
		}
		days := min(rosterDays, duty.DateOf(cur.PeriodEnd).Sub(start)+1)
		for i := range days {
			day := start.AddDays(i)
			d.Days = append(d.Days, templates.DayHead{Weekday: ui.Weekday(day.Time()), Day: strconv.Itoa(day.Day), Today: day == today})
		}
		byRoom := map[uuid.UUID][]sqlc.RosterAssignmentsRow{}
		var order []uuid.UUID
		var defaultSel string
		for _, c := range cells {
			day := duty.DateOf(c.DutyDate)
			if day.Before(start) || !day.Before(start.AddDays(days)) {
				continue
			}
			if _, ok := byRoom[c.RoomID]; !ok {
				order = append(order, c.RoomID)
			}
			byRoom[c.RoomID] = append(byRoom[c.RoomID], c)
			if defaultSel == "" && (day == today || d.Draft) {
				defaultSel = c.ID.String()
			}
		}
		if sel == "" {
			sel = defaultSel
		}
		rooms, err := q.ListRooms(ctx, today.Time())
		if err != nil {
			return err
		}
		building := map[uuid.UUID]string{}
		for _, rm := range rooms {
			building[rm.ID] = rm.Building
		}
		for _, id := range order {
			row := templates.RosterRow{Room: byRoom[id][0].RoomName, Building: building[id]}
			for _, c := range byRoom[id] {
				first, initial := short(c.SantriName)
				cell := templates.RosterCellView{
					ID: c.ID.String(), Name: first, Note: initial, Gap: c.SantriID == nil,
					Today: duty.DateOf(c.DutyDate) == today, Selected: c.ID.String() == sel,
					Changed: c.ReasonCode == "manual" || c.ReasonCode == "borrow_from_room",
				}
				if cell.Gap {
					d.Gaps++
				}
				if cell.Changed {
					cell.Note = "diganti"
				}
				row.Cells = append(row.Cells, cell)
			}
			d.Rows = append(d.Rows, row)
		}

		d.Fair, d.FairMax, err = fairness(ctx, q, today)
		if err != nil {
			return err
		}
		d.Note = templates.NoteEmpty()
		if sel != "" {
			if id, err := uuid.Parse(sel); err == nil {
				note, err := s.cellNote(ctx, q, id, today, "")
				if err != nil {
					return err
				}
				if warn != "" {
					note.Conflicts = []string{warn}
				}
				d.Note = templates.NotePanel(note)
			}
		}
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	d.Flash = flash
	s.render(w, r, templates.RosterPage(d))
}

// fairness counts the published nights of the last 30 days per resident.
func fairness(ctx context.Context, q *sqlc.Queries, today duty.Date) ([]templates.FairRoom, int, error) {
	since := today.AddDays(-30)
	w, err := loadWorld(ctx, q, today, 1)
	if err != nil {
		return nil, 0, err
	}
	counts := map[string]int{}
	for _, h := range w.in.History {
		if !h.Date.Before(since) {
			counts[h.SantriID]++
		}
	}
	var out []templates.FairRoom
	top := 0
	for _, rm := range w.in.Rooms {
		f := templates.FairRoom{Room: rm.Name}
		lo := 1 << 30
		for _, sn := range w.in.Santri {
			if sn.RoomID != rm.ID {
				continue
			}
			c := counts[sn.ID]
			f.Counts = append(f.Counts, c)
			f.Max, lo = max(f.Max, c), min(lo, c)
		}
		slices.Sort(f.Counts)
		slices.Reverse(f.Counts)
		if len(f.Counts) > 0 {
			f.Spread = f.Max - lo
		}
		top = max(top, f.Max)
		out = append(out, f)
	}
	return out, top, nil
}

func (s *Server) cellNote(ctx context.Context, q *sqlc.Queries, id uuid.UUID, today duty.Date, problem string) (templates.CellNote, error) {
	a, err := q.Assignment(ctx, id)
	if err != nil {
		return templates.CellNote{}, err
	}
	ro, err := q.Roster(ctx, a.RosterID)
	if err != nil {
		return templates.CellNote{}, err
	}
	day := duty.DateOf(a.DutyDate)
	w, err := loadWorld(ctx, q, day, 1)
	if err != nil {
		return templates.CellNote{}, err
	}
	n := templates.CellNote{
		ID: id.String(), Room: a.RoomName, Date: ui.Date(a.DutyDate), Name: a.SantriName,
		Gap: a.SantriID == nil, Draft: ro.Status == sqlc.RosterStatusDraft, History: day.Before(today),
		Error: problem,
	}
	// Facts from the history and roster before this night, so the panel can
	// show every resident's count, not only the chosen one's.
	tally := map[string]int{}
	last := map[string]duty.Date{}
	for _, h := range w.in.History {
		if !h.Date.Before(w.in.CountFrom) {
			tally[h.SantriID]++
		}
		if h.Date.Sub(last[h.SantriID]) > 0 {
			last[h.SantriID] = h.Date
		}
	}
	chosen := ""
	if a.SantriID != nil {
		chosen = a.SantriID.String()
	}
	facts := a.ReasonFacts
	switch duty.ReasonCode(a.ReasonCode) {
	case duty.ReasonFewestDuties, duty.ReasonLongestSinceLast, duty.ReasonIDTiebreak, duty.ReasonGap:
		n.Reason = ui.Reason(duty.ReasonCode(a.ReasonCode), facts, a.SantriName, w.name)
	case "manual":
		n.Reason = a.SantriName + " dipilih manual oleh pengurus. Alasan mesin semula tetap tercatat di riwayat perubahan."
	case "borrow_from_room":
		n.Reason = a.SantriName + " dipinjam dari kamar lain untuk menutup celah malam ini."
	default:
		n.Reason = ui.Reason("history", facts, a.SantriName, w.name)
	}
	if chosen != "" {
		n.Count = strconv.Itoa(tally[chosen]) + "×"
		if l, ok := last[chosen]; ok && l != (duty.Date{}) {
			n.Last = ui.DaysAgo(day.Sub(l))
		} else {
			n.Last = "belum pernah"
		}
	}
	for _, e := range facts.Excluded {
		n.Excluded = append(n.Excluded, templates.Excluded{Name: w.name(e.SantriID), Why: ui.Exclusion(e.Kind)})
	}

	// Candidates are the room's residents tonight, ranked like the engine.
	absent := map[string]duty.AbsenceKind{}
	for _, ab := range w.in.Absences {
		if !day.Before(ab.From) && !ab.To.Before(day) {
			absent[ab.SantriID] = ab.Kind
		}
	}
	roomID := a.RoomID.String()
	for _, sn := range w.in.Santri {
		if sn.RoomID != roomID {
			continue
		}
		c := templates.Candidate{SantriID: sn.ID, Name: sn.Name, Count: strconv.Itoa(tally[sn.ID]) + "× piket", Current: sn.ID == chosen, Eligible: true}
		if l, ok := last[sn.ID]; ok && l != (duty.Date{}) {
			c.Last = "terakhir " + ui.DaysAgo(day.Sub(l))
			if day.Sub(l) == 1 {
				c.Eligible, c.Why = false, "piket semalam"
			}
		} else {
			c.Last = "belum pernah"
		}
		if k, ok := absent[sn.ID]; ok {
			c.Eligible, c.Why = false, ui.Exclusion(duty.ExclusionKind(k))
		}
		n.Candidates = append(n.Candidates, c)
	}
	slices.SortStableFunc(n.Candidates, func(x, y templates.Candidate) int {
		return tally[x.SantriID] - tally[y.SantriID]
	})
	if n.Gap && facts.BorrowSantriID != "" {
		bw, err := loadWorld(ctx, q, day, 1)
		if err == nil {
			n.Borrow = &templates.Candidate{SantriID: facts.BorrowSantriID, Name: bw.name(facts.BorrowSantriID)}
			n.BorrowRoom = bw.name(facts.BorrowRoomID)
		}
	}
	changes, err := q.AssignmentChanges(ctx, id)
	if err != nil {
		return n, err
	}
	for _, c := range changes {
		from := c.FromName
		if from == "" {
			from = "celah"
		}
		n.Changes = append(n.Changes, ui.When(c.At, s.now())+" · "+ui.FirstName(c.ChangedByName)+": "+from+" → "+c.ToName)
	}
	return n, nil
}

func (s *Server) rosterCell(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var note templates.CellNote
	err = s.tx(r, func(q *sqlc.Queries, _ pgx.Tx) error {
		note, err = s.cellNote(r.Context(), q, id, duty.DateOf(s.now()), "")
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.render(w, r, templates.NotePanel(note))
}

// rosterSwap replaces the santri of one cell, checking the engine's rules
// first. A blocking conflict leaves the cell as it was.
func (s *Server) rosterSwap(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	cellID, err1 := uuid.Parse(r.FormValue("cell"))
	santriID, err2 := uuid.Parse(r.FormValue("santri"))
	kind := r.FormValue("kind")
	if err1 != nil || err2 != nil || (kind != "manual" && kind != "borrow_from_room") {
		http.Error(w, "Permintaan tidak lengkap.", http.StatusBadRequest)
		return
	}
	today := duty.DateOf(s.now())
	var note templates.CellNote
	var done string
	err := s.tx(r, func(q *sqlc.Queries, _ pgx.Tx) error {
		a, err := q.Assignment(ctx, cellID)
		if err != nil {
			return err
		}
		day := duty.DateOf(a.DutyDate)
		if day.Before(today) {
			note, err = s.cellNote(ctx, q, cellID, today, "Malam yang sudah lewat tidak bisa diubah.")
			return err
		}
		ro, err := q.Roster(ctx, a.RosterID)
		if err != nil {
			return err
		}
		start := duty.DateOf(ro.PeriodStart)
		wd, err := loadWorld(ctx, q, start, duty.DateOf(ro.PeriodEnd).Sub(start)+1)
		if err != nil {
			return err
		}
		cells, err := q.RosterAssignments(ctx, ro.ID)
		if err != nil {
			return err
		}
		var plan duty.Roster
		for _, c := range cells {
			who := ""
			if c.SantriID != nil {
				who = c.SantriID.String()
			}
			if c.ID == cellID {
				who = santriID.String()
			}
			plan.Assignments = append(plan.Assignments, duty.Assignment{Date: duty.DateOf(c.DutyDate), RoomID: c.RoomID.String(), SantriID: who})
		}
		var blocking []string
		var warnings []string
		for _, c := range duty.Check(wd.in, plan, santriID.String()) {
			msg := ui.Conflict(c, wd.name(santriID.String()))
			if c.Blocking() {
				blocking = append(blocking, msg)
			} else if kind == "manual" {
				warnings = append(warnings, msg)
			}
		}
		if len(blocking) > 0 {
			note, err = s.cellNote(ctx, q, cellID, today, "Tidak diganti: "+strings.Join(blocking, " "))
			return err
		}
		status := sqlc.AssignmentStatusPlanned
		if err := q.SetAssignmentSantri(ctx, sqlc.SetAssignmentSantriParams{
			ID: cellID, SantriID: &santriID, Status: status, ReasonCode: kind,
		}); err != nil {
			return err
		}
		if err := q.InsertDutyChange(ctx, sqlc.InsertDutyChangeParams{
			AssignmentID: cellID, Kind: sqlc.DutyChangeKind(kind), FromSantriID: a.SantriID, ToSantriID: &santriID,
			Reason: "Diubah dari panel alasan",
		}); err != nil {
			return err
		}
		diff, _ := json.Marshal(map[string]any{"from": a.SantriID, "to": santriID, "kind": kind})
		if err := q.InsertAudit(ctx, sqlc.InsertAuditParams{Action: "duty.change", Entity: "duty_assignments", EntityID: &cellID, Diff: diff}); err != nil {
			return err
		}
		done = "/app/piket?roster=" + a.RosterID.String() + "&sel=" + cellID.String()
		if len(warnings) > 0 {
			done += "&warn=" + url.QueryEscape(strings.Join(warnings, " "))
		}
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if done != "" {
		// The grid changed too, so the whole page is fetched again.
		w.Header().Set("HX-Location", done)
		return
	}
	s.render(w, r, templates.NotePanel(note))
}

// rosterGenerate plans the 14 nights after the last published period as a
// new draft, replacing an older draft.
func (s *Server) rosterGenerate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	today := duty.DateOf(s.now())
	var id uuid.UUID
	err := s.tx(r, func(q *sqlc.Queries, tx pgx.Tx) error {
		rosters, err := q.ListRosters(ctx, today.Time())
		if err != nil {
			return err
		}
		start := today.AddDays(1)
		for _, ro := range rosters {
			if ro.Status == sqlc.RosterStatusPublished {
				start = duty.DateOf(ro.PeriodEnd).AddDays(1)
			}
		}
		if err := q.DeleteDrafts(ctx); err != nil {
			return err
		}
		// Nights between today and the new period count as history for the
		// engine, so the published plan feeds the next one.
		wd, err := loadWorld(ctx, q, start, rosterDays)
		if err != nil {
			return err
		}
		for _, ro := range rosters {
			if ro.Status != sqlc.RosterStatusPublished {
				continue
			}
			cells, err := q.RosterAssignments(ctx, ro.ID)
			if err != nil {
				return err
			}
			for _, c := range cells {
				if c.SantriID != nil && !duty.DateOf(c.DutyDate).Before(today) {
					wd.in.History = append(wd.in.History, duty.Past{SantriID: c.SantriID.String(), Date: duty.DateOf(c.DutyDate)})
				}
			}
		}
		plan := duty.Plan(wd.in)
		ro, err := q.CreateRoster(ctx, sqlc.CreateRosterParams{
			PeriodStart: start.Time(), PeriodEnd: start.AddDays(rosterDays - 1).Time(), EngineVersion: duty.EngineVersion,
		})
		if err != nil {
			return err
		}
		id = ro.ID
		var rows []sqlc.InsertAssignmentsParams
		for _, a := range plan.Assignments {
			p := sqlc.InsertAssignmentsParams{
				PesantrenID: s.pesantren.ID, RosterID: ro.ID, DutyDate: a.Date.Time(),
				RoomID: uuid.MustParse(a.RoomID), Status: sqlc.AssignmentStatusPlanned,
				ReasonCode: string(a.Reason), ReasonFacts: a.Facts,
			}
			if a.Gap() {
				p.Status = sqlc.AssignmentStatusGap
			} else {
				sid := uuid.MustParse(a.SantriID)
				p.SantriID = &sid
			}
			rows = append(rows, p)
		}
		if _, err := q.InsertAssignments(ctx, rows); err != nil {
			return err
		}
		diff, _ := json.Marshal(map[string]any{"start": start.String(), "days": rosterDays})
		return q.InsertAudit(ctx, sqlc.InsertAuditParams{Action: "duty.generate", Entity: "duty_rosters", EntityID: &id, Diff: diff})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	http.Redirect(w, r, "/app/piket?ok=susun&roster="+id.String(), http.StatusSeeOther)
}

func (s *Server) rosterPublish(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := uuid.Parse(r.FormValue("roster"))
	if err != nil {
		http.Error(w, "Jadwal tidak dikenal.", http.StatusBadRequest)
		return
	}
	err = s.tx(r, func(q *sqlc.Queries, _ pgx.Tx) error {
		ro, err := q.Roster(ctx, id)
		if err != nil {
			return err
		}
		if ro.Status != sqlc.RosterStatusDraft {
			return errors.New("roster is not a draft")
		}
		if err := q.PublishRoster(ctx, id); err != nil {
			return err
		}
		staff, err := q.ListStaff(ctx)
		if err != nil {
			return err
		}
		payload, _ := json.Marshal(map[string]any{"roster": id, "start": ro.PeriodStart, "end": ro.PeriodEnd})
		for _, u := range staff {
			if u.Role == sqlc.UserRoleMusyrif {
				if err := q.InsertNotification(ctx, sqlc.InsertNotificationParams{
					RecipientID: u.ID, Template: "duty_published", Payload: payload,
					Channel: sqlc.NotificationChannelInApp, SentAt: s.now(),
				}); err != nil {
					return err
				}
			}
		}
		return q.InsertAudit(ctx, sqlc.InsertAuditParams{Action: "duty.publish", Entity: "duty_rosters", EntityID: &id, Diff: []byte("{}")})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	http.Redirect(w, r, "/app/piket?ok=terbit&roster="+id.String(), http.StatusSeeOther)
}
