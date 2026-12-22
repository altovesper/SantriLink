package seed

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/altovesper/santrilink/internal/duty"
	"github.com/altovesper/santrilink/internal/leave"
	"github.com/altovesper/santrilink/internal/pass"
)

// ids turns seed keys into stable UUID v7 values. The time part comes from
// the demo clock and the rest from the key, so a reseed gives the same ids
// and saved links keep working.
type ids map[string]uuid.UUID

func (m ids) of(key string) uuid.UUID {
	if id, ok := m[key]; ok {
		return id
	}
	sum := uuid.NewSHA1(uuid.NameSpaceOID, []byte("santrilink/"+key))
	ms := Now.Add(-90*24*time.Hour).UnixMilli() + int64(len(m))
	var id uuid.UUID
	copy(id[:], sum[:])
	id[0], id[1], id[2] = byte(ms>>40), byte(ms>>32), byte(ms>>24)
	id[3], id[4], id[5] = byte(ms>>16), byte(ms>>8), byte(ms)
	id[6] = 0x70 | id[6]&0x0f
	id[8] = 0x80 | id[8]&0x3f
	m[key] = id
	return id
}

// Load wipes the demo pesantren and inserts d. It runs as the database
// owner, so RLS does not get in the way of the bulk insert. priv signs the
// passes; only its public key is stored.
func Load(ctx context.Context, conn *pgx.Conn, d Data, priv ed25519.PrivateKey) error {
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			truncate audit_logs, notifications, roll_call_marks, roll_calls, duty_changes,
			    duty_assignments, duty_rosters, gate_scans, gates, leave_passes, leave_approvals,
			    leave_events, leave_requests, approval_rules, leave_types, violations,
			    santri_conditions, guardian_links, room_assignments, santri, rooms, users, pesantren`); err != nil {
			return err
		}
		l := loader{ctx: ctx, tx: tx, id: ids{}, priv: priv}
		return l.run(d)
	})
}

type loader struct {
	ctx  context.Context
	tx   pgx.Tx
	id   ids
	priv ed25519.PrivateKey
	err  error
}

func (l *loader) exec(sql string, args ...any) {
	if l.err != nil {
		return
	}
	if _, err := l.tx.Exec(l.ctx, sql, args...); err != nil {
		l.err = fmt.Errorf("%w\n%s", err, sql)
	}
}

func (l *loader) run(d Data) error {
	org := l.id.of("pesantren")
	pub := base64.StdEncoding.EncodeToString(l.priv.Public().(ed25519.PublicKey))
	settings, _ := json.Marshal(map[string]any{"rooms": len(d.Rooms), "curfew": "21.00", "duty_hours": "22.00-04.00"})
	l.exec(`insert into pesantren (id, slug, name, gender_type, settings, pass_public_keys) values ($1, $2, $3, 'putra', $4, $5)`,
		org, Slug, Name, settings, []string{pub})

	for _, u := range d.Users {
		l.exec(`insert into users (id, pesantren_id, name, login, role) values ($1, $2, $3, $4, $5)`,
			l.id.of(u.Key), org, u.Name, u.Login, u.Role)
	}
	for i, r := range d.Rooms {
		l.exec(`insert into rooms (id, pesantren_id, name, building, capacity, musyrif_id, sort_order) values ($1,$2,$3,$4,$5,$6,$7)`,
			l.id.of(r.Key), org, r.Name, r.Building, r.Capacity, l.id.of(r.Musyrif), i)
	}
	since := Today.AddDays(-200).Time()
	for _, s := range d.Santri {
		var arabic *string
		if s.NameArabic != "" {
			arabic = &s.NameArabic
		}
		l.exec(`insert into santri (id, pesantren_id, nis, name, name_arabic, gender, birth_date, class_level) values ($1,$2,$3,$4,$5,'l',$6,$7)`,
			l.id.of(s.Key), org, s.NIS, s.Name, arabic, s.Birth, s.Class)
		l.exec(`insert into room_assignments (pesantren_id, santri_id, room_id, from_date) values ($1,$2,$3,$4)`,
			org, l.id.of(s.Key), l.id.of(s.Room), since)
		l.exec(`insert into guardian_links (pesantren_id, santri_id, guardian_id, relation, is_primary) values ($1,$2,$3,$4,true)`,
			org, l.id.of(s.Key), l.id.of(s.Guardian), s.Relation)
	}
	for _, c := range d.Conditions {
		l.exec(`insert into santri_conditions (pesantren_id, santri_id, kind, from_date, to_date, note, recorded_by) values ($1,$2,$3,$4,$5,$6,$7)`,
			org, l.id.of(c.Santri), c.Kind, c.From.Time(), c.To.Time(), c.Note, l.id.of("fauzan"))
	}
	l.exec(`insert into gates (id, pesantren_id, name) values ($1, $2, 'Gerbang utama')`, l.id.of("gate"), org)

	types := map[string]LeaveType{}
	for _, t := range d.LeaveTypes {
		types[t.Code] = t
		l.exec(`insert into leave_types (id, pesantren_id, code, name, default_max_hours, approval_levels) values ($1,$2,$3,$4,$5,$6)`,
			l.id.of("type-"+t.Code), org, t.Code, t.Name, t.MaxHours, t.Levels)
		l.exec(`insert into approval_rules (pesantren_id, leave_type_id, auto_approve_max_hours) values ($1,$2,$3)`,
			org, l.id.of("type-"+t.Code), t.AutoApproveMaxHours)
	}
	l.history(org, d)
	for _, lv := range d.Leaves {
		l.leave(org, lv, types[lv.Type], d)
	}
	l.roster(org, d)
	return l.err
}

// history stores the 60 past nights as one published roster.
func (l *loader) history(org uuid.UUID, d Data) {
	roster := l.id.of("roster-history")
	start := Today.AddDays(-60)
	l.exec(`insert into duty_rosters (id, pesantren_id, period_start, period_end, status, engine_version, generated_by, published_at)
	        values ($1,$2,$3,$4,'published',$5,$6,$7)`,
		roster, org, start.Time(), Today.AddDays(-1).Time(), duty.EngineVersion, l.id.of("fauzan"), start.Time())
	byNight := map[duty.Date]map[string]string{}
	santriRoom := map[string]string{}
	for _, s := range d.Santri {
		santriRoom[s.Key] = s.Room
	}
	for _, p := range d.History {
		if byNight[p.Date] == nil {
			byNight[p.Date] = map[string]string{}
		}
		byNight[p.Date][santriRoom[p.SantriID]] = p.SantriID
	}
	rows := [][]any{}
	for day := start; day.Before(Today); day = day.AddDays(1) {
		for _, r := range d.Rooms {
			who, ok := byNight[day][r.Key]
			facts, _ := json.Marshal(duty.Facts{DaysSinceLast: -1})
			if !ok {
				rows = append(rows, []any{org, roster, day.Time(), l.id.of(r.Key), nil, "gap", "gap", facts})
				continue
			}
			rows = append(rows, []any{org, roster, day.Time(), l.id.of(r.Key), l.id.of(who), "done", "history", facts})
		}
	}
	if l.err == nil {
		_, l.err = l.tx.CopyFrom(l.ctx, pgx.Identifier{"duty_assignments"},
			[]string{"pesantren_id", "roster_id", "duty_date", "room_id", "santri_id", "status", "reason_code", "reason_facts"},
			pgx.CopyFromRows(rows))
	}
}

// roster plans the next 14 nights and publishes them, so "tonight" has a
// duty and the grid has explained cells.
func (l *loader) roster(org uuid.UUID, d Data) {
	in := Input(d)
	in.Start, in.Days = Today, 14
	plan := duty.Plan(in)
	roster := l.id.of("roster-current")
	l.exec(`insert into duty_rosters (id, pesantren_id, period_start, period_end, status, engine_version, generated_by, published_at)
	        values ($1,$2,$3,$4,'published',$5,$6,$7)`,
		roster, org, Today.Time(), Today.AddDays(13).Time(), duty.EngineVersion, l.id.of("fauzan"), Now.Add(-26*time.Hour))
	rows := [][]any{}
	for _, a := range plan.Assignments {
		facts, _ := json.Marshal(l.facts(a.Facts))
		var who any
		status := "planned"
		if a.Gap() {
			status = "gap"
		} else {
			who = l.id.of(a.SantriID)
		}
		rows = append(rows, []any{org, roster, a.Date.Time(), l.id.of(a.RoomID), who, status, string(a.Reason), facts})
	}
	if l.err == nil {
		_, l.err = l.tx.CopyFrom(l.ctx, pgx.Identifier{"duty_assignments"},
			[]string{"pesantren_id", "roster_id", "duty_date", "room_id", "santri_id", "status", "reason_code", "reason_facts"},
			pgx.CopyFromRows(rows))
	}
}

// Input is the engine input for the demo data as of Today, built the same
// way the server builds it from the database.
func Input(d Data) duty.Input {
	in := duty.Input{CountFrom: Today.AddDays(-30)}
	for _, r := range d.Rooms {
		in.Rooms = append(in.Rooms, duty.Room{ID: r.Key, Name: r.Name})
	}
	for _, s := range d.Santri {
		in.Santri = append(in.Santri, duty.Santri{ID: s.Key, Name: s.Name, RoomID: s.Room})
	}
	in.History = d.History
	for _, c := range d.Conditions {
		in.Absences = append(in.Absences, duty.Absence{SantriID: c.Santri, From: c.From, To: c.To, Kind: duty.AbsenceKind(c.Kind)})
	}
	for _, lv := range d.Leaves {
		last := lv.Steps
		if len(last) > 0 && (last[len(last)-1].Kind == "reject" || last[len(last)-1].Kind == "cancel" || last[len(last)-1].Kind == "scan_in") {
			continue
		}
		in.Absences = append(in.Absences, duty.Absence{SantriID: lv.Santri, From: duty.DateOf(lv.Depart), To: duty.DateOf(lv.Due), Kind: duty.AbsenceLeave})
	}
	return in
}

func roleOf(d Data, key string) leave.Role {
	for _, u := range d.Users {
		if u.Key == key {
			return leave.Role(u.Role)
		}
	}
	return leave.RoleSystem
}

// leave replays a request through the state machine, writing every event,
// approval, pass, scan and wali notification it produces.
func (l *loader) leave(org uuid.UUID, lv Leave, t LeaveType, d Data) {
	id := l.id.of(lv.Key)
	req := leave.Submit(leave.Request{
		ApprovalLevels: t.Levels, DepartAt: lv.Depart, ReturnDueAt: lv.Due,
		AutoApproveMaxHours: t.AutoApproveMaxHours,
	})
	l.exec(`insert into leave_requests (id, pesantren_id, santri_id, leave_type_id, submitted_by, depart_at, return_due_at,
	          destination, reason, pickup_person, status, created_at, updated_at)
	        values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,'submitted',$11,$11)`,
		id, org, l.id.of(lv.Santri), l.id.of("type-"+t.Code), l.id.of(lv.SubmittedBy), lv.Depart, lv.Due,
		lv.Destination, lv.Reason, lv.Pickup, lv.Created)
	l.exec(`insert into leave_events (pesantren_id, leave_request_id, actor_id, from_status, to_status, at) values ($1,$2,$3,null,'submitted',$4)`,
		org, id, l.id.of(lv.SubmittedBy), lv.Created)
	if req.Status == leave.Approved {
		l.exec(`insert into leave_approvals (pesantren_id, leave_request_id, level, decision, note, at) values ($1,$2,1,'auto_approved','Aturan otomatis',$3)`,
			org, id, lv.Created)
		l.exec(`insert into leave_events (pesantren_id, leave_request_id, from_status, to_status, note, at) values ($1,$2,'submitted','approved','Disetujui otomatis',$3)`,
			org, id, lv.Created)
		l.issue(org, id, lv)
	}
	updated := lv.Created
	for _, st := range lv.Steps {
		res, err := leave.Apply(req, leave.Event{Kind: leave.Kind(st.Kind), Role: roleOf(d, st.By), At: st.At})
		if err != nil {
			if l.err == nil {
				l.err = fmt.Errorf("seed %s %s: %w", lv.Key, st.Kind, err)
			}
			return
		}
		l.exec(`insert into leave_events (pesantren_id, leave_request_id, actor_id, from_status, to_status, note, at) values ($1,$2,$3,$4,$5,$6,$7)`,
			org, id, l.id.of(st.By), res.From, res.To, st.Note, st.At)
		switch st.Kind {
		case "approve":
			l.exec(`insert into leave_approvals (pesantren_id, leave_request_id, approver_id, level, decision, at) values ($1,$2,$3,$4,'approved',$5)`,
				org, id, l.id.of(st.By), res.Level, st.At)
			if res.Status == leave.Approved {
				l.issue(org, id, lv)
				l.notify(org, lv, "leave_approved", st.At)
			}
		case "reject":
			l.exec(`insert into leave_approvals (pesantren_id, leave_request_id, approver_id, level, decision, note, at) values ($1,$2,$3,$4,'rejected',$5,$6)`,
				org, id, l.id.of(st.By), req.Approvals+1, st.Note, st.At)
			l.notify(org, lv, "leave_rejected", st.At)
		case "scan_out", "scan_in":
			dir := map[string]string{"scan_out": "out", "scan_in": "in"}[st.Kind]
			l.exec(`insert into gate_scans (id, pesantren_id, leave_pass_id, gate_id, scanned_by, direction, scanned_at, late_minutes)
			        values ($1,$2,$3,$4,$5,$6,$7,$8)`,
				l.id.of(lv.Key+"-scan-"+dir), org, l.id.of(lv.Key+"-pass"), l.id.of("gate"), l.id.of(st.By), dir, st.At, res.LateMinutes)
			tpl := map[string]string{"out": "santri_out", "in": "santri_in"}[dir]
			if res.Status == leave.ReturnedLate {
				tpl = "santri_late"
			}
			l.notify(org, lv, tpl, st.At)
		}
		req, updated = res.Request, st.At
	}
	l.exec(`update leave_requests set status = $2, approvals = $3, updated_at = $4 where id = $1`, id, req.Status, req.Approvals, updated)
	if leave.Overdue(req, Now) {
		l.notify(org, lv, "santri_late", lv.Due.Add(time.Minute))
	}
}

func (l *loader) issue(org, id uuid.UUID, lv Leave) {
	from, until := lv.Depart.Add(-2*time.Hour), lv.Due.Add(12*time.Hour)
	passID := l.id.of(lv.Key + "-pass")
	tok, err := pass.Sign(l.priv, pass.Claims{
		PassID: passID.String(), SantriID: l.id.of(lv.Santri).String(), Pesantren: Slug,
		ValidFrom: from.Unix(), ValidUntil: until.Unix(),
	})
	if err != nil && l.err == nil {
		l.err = err
	}
	l.exec(`insert into leave_passes (id, pesantren_id, leave_request_id, token, valid_from, valid_until) values ($1,$2,$3,$4,$5,$6)`,
		passID, org, id, tok, from, until)
}

func (l *loader) notify(org uuid.UUID, lv Leave, tpl string, at time.Time) {
	payload, _ := json.Marshal(map[string]any{"leave": l.id.of(lv.Key), "santri": l.id.of(lv.Santri), "due": lv.Due})
	l.exec(`insert into notifications (pesantren_id, recipient_id, template, payload, channel, sent_at, read_at) values ($1,$2,$3,$4,'whatsapp_preview',$5,$6)`,
		org, l.id.of(lv.SubmittedBy), tpl, payload, at, readAt(at))
}

// Everything older than a day reads as read, so the inbox looks lived in.
func readAt(at time.Time) *time.Time {
	if Now.Sub(at) > 24*time.Hour {
		r := at.Add(37 * time.Minute)
		return &r
	}
	return nil
}

// facts swaps seed keys for database ids inside stored reason facts.
func (l *loader) facts(f duty.Facts) duty.Facts {
	for i, id := range f.TiedWith {
		f.TiedWith[i] = l.id.of(id).String()
	}
	for i, e := range f.Excluded {
		f.Excluded[i].SantriID = l.id.of(e.SantriID).String()
	}
	if f.BorrowRoomID != "" {
		f.BorrowRoomID = l.id.of(f.BorrowRoomID).String()
		f.BorrowSantriID = l.id.of(f.BorrowSantriID).String()
	}
	return f
}
