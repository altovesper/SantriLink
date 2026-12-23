package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/altovesper/santrilink/internal/leave"
	"github.com/altovesper/santrilink/internal/qr"
	"github.com/altovesper/santrilink/internal/store/sqlc"
	"github.com/altovesper/santrilink/internal/ui"
	"github.com/altovesper/santrilink/web/templates"
)

func (s *Server) phone(r *http.Request, kind, active, title string) templates.Phone {
	return templates.Phone{Title: title, Kind: kind, Active: active, UserName: sessionOf(r).Name, Dark: kind == "gerbang", Waktu: ui.Waktu(s.now())}
}

func kabarOf(n sqlc.Notification, names map[uuid.UUID]string, now time.Time) templates.Kabar {
	var p struct {
		Santri uuid.UUID `json:"santri"`
		Due    time.Time `json:"due"`
	}
	_ = json.Unmarshal(n.Payload, &p)
	due := ""
	if !p.Due.IsZero() {
		due = ui.DayMonth(p.Due) + " " + ui.Clock(p.Due)
	}
	title, body := ui.Notification(n.Template, names[p.Santri], due)
	return templates.Kabar{Title: title, Body: body, When: ui.When(n.SentAt, now), Unread: n.ReadAt == nil}
}

func (s *Server) waliHome(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	now := s.now()
	sess := sessionOf(r)
	d := templates.WaliHome{Phone: s.phone(r, "wali", "beranda", "SantriLink Wali")}
	d.Phone.Serambi = true
	d.Greeting = "Assalamu'alaikum, " + sess.Name + "."
	switch r.URL.Query().Get("ok") {
	case "kirim":
		d.Flash = "Pengajuan terkirim. Anda akan dikabari setelah diputuskan."
	case "otomatis":
		d.Flash = "Izin langsung disetujui sesuai aturan pondok. Surat izin sudah siap."
	}
	err := s.tx(r, func(q *sqlc.Queries, _ pgx.Tx) error {
		kids, err := q.Children(ctx)
		if err != nil {
			return err
		}
		names := map[uuid.UUID]string{}
		for _, c := range kids {
			names[c.ID] = c.Name
			d.Children = append(d.Children, templates.ChildCard{
				Name: c.Name, Room: c.RoomName, Class: c.ClassLevel, State: ui.CampusState(c.State), Tone: ui.CampusTone(c.State),
				Musyrif: c.MusyrifName,
			})
			leaves, err := q.ChildLeaves(ctx, sqlc.ChildLeavesParams{SantriID: c.ID, Lim: pageSize})
			if err != nil {
				return err
			}
			var first *sqlc.ChildLeavesRow
			for i, l := range leaves {
				if !leave.Status(l.Status).Final() && (first == nil || l.DepartAt.Before(first.DepartAt)) {
					first = &leaves[i]
				}
			}
			for _, l := range leaves {
				st := leave.Status(l.Status)
				d.Leaves = append(d.Leaves, templates.WaliLeaveRow{
					ID: l.ID.String(), Type: l.TypeName, Status: st.Label(), Tone: st.Tone(),
					Range: ui.DayMonth(l.DepartAt) + " – " + ui.DayMonth(l.ReturnDueAt),
				})
				if first == nil || l.ID != first.ID {
					continue
				}
				a := &templates.ActiveLeave{
					ID: l.ID.String(), Type: strings.ToLower(l.TypeName), Status: st.Label(), Tone: st.Tone(),
					Range: ui.DayMonth(l.DepartAt) + " " + ui.Clock(l.DepartAt) + " sampai " + ui.DayMonth(l.ReturnDueAt) + " " + ui.Clock(l.ReturnDueAt),
				}
				switch st {
				case leave.Submitted:
					a.Next = "Menunggu keputusan musyrif atau pengurus."
				case leave.InReview:
					a.Next = "Disetujui tingkat pertama, menunggu pengasuh."
				case leave.Approved:
					a.Next = "Tunjukkan surat izin di gerbang saat keluar."
				case leave.Out:
					a.Next = "Kembali paling lambat " + ui.When(l.ReturnDueAt, now) + "."
					if leave.Overdue(leave.Request{Status: st, ReturnDueAt: l.ReturnDueAt}, now) {
						a.Status, a.Tone = "Terlambat kembali", "late"
						a.Next = "Sudah lewat " + ui.Minutes(int(now.Sub(l.ReturnDueAt).Minutes())) + " dari batas. Mohon segera kembali."
					}
				}
				if st == leave.Approved || st == leave.Out {
					if p, err := q.PassForLeave(ctx, l.ID); err == nil && p.RevokedAt == nil {
						if a.QR, err = qr.SVG(p.Token, "Surat izin "+c.Name); err != nil {
							return err
						}
						a.PassValid = "Berlaku sampai " + ui.DayMonth(p.ValidUntil) + " " + ui.Clock(p.ValidUntil)
					}
				}
				d.Active = a
			}
		}
		ns, err := q.Notifications(ctx, sqlc.NotificationsParams{RecipientID: sess.User, Lim: 3})
		if err != nil {
			return err
		}
		for _, n := range ns {
			d.Kabar = append(d.Kabar, kabarOf(n, names, now))
		}
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.render(w, r, templates.WaliHomePage(d))
}

func (s *Server) waliForm(r *http.Request, q *sqlc.Queries, d *templates.WaliForm) error {
	ctx := r.Context()
	kids, err := q.Children(ctx)
	if err != nil {
		return err
	}
	if len(kids) == 0 {
		return pgx.ErrNoRows
	}
	d.Child, d.ChildID = ui.FirstName(kids[0].Name), kids[0].ID.String()
	types, err := q.LeaveTypes(ctx)
	if err != nil {
		return err
	}
	for i, t := range types {
		rule := "paling lama " + ui.Duration(time.Time{}, time.Time{}.Add(time.Duration(t.DefaultMaxHours)*time.Hour))
		if t.ApprovalLevels == 2 {
			rule += " · disetujui musyrif lalu pengasuh"
		} else {
			rule += " · disetujui musyrif"
		}
		if t.AutoApproveMaxHours > 0 {
			rule += " · sampai " + strconv.Itoa(int(t.AutoApproveMaxHours)) + " jam langsung disetujui"
		}
		checked := t.ID.String() == r.FormValue("type") || (r.FormValue("type") == "" && i == 0)
		d.Types = append(d.Types, templates.TypeOption{ID: t.ID.String(), Name: t.Name, Rule: rule, Checked: checked})
	}
	d.MinDate = s.now().In(ui.WIB).Format("2006-01-02")
	return nil
}

func (s *Server) waliNew(w http.ResponseWriter, r *http.Request) {
	tomorrow := s.now().In(ui.WIB).AddDate(0, 0, 1)
	d := templates.WaliForm{
		Phone:      s.phone(r, "wali", "ajukan", "Ajukan izin"),
		DepartDate: tomorrow.Format("2006-01-02"), DepartTime: "08.00",
		DueDate: tomorrow.AddDate(0, 0, 2).Format("2006-01-02"), DueTime: "17.00",
		Pickup: sessionOf(r).Name,
	}
	d.DepartTime, d.DueTime = "08:00", "17:00"
	err := s.tx(r, func(q *sqlc.Queries, _ pgx.Tx) error { return s.waliForm(r, q, &d) })
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.render(w, r, templates.WaliNewPage(d))
}

func parseLocal(date, clock string) (time.Time, bool) {
	t, err := time.ParseInLocation("2006-01-02 15:04", date+" "+strings.ReplaceAll(clock, ".", ":"), ui.WIB)
	return t, err == nil
}

// waliSubmit checks the form, then files the request through the same
// state machine the web uses. A rule may approve it at once.
func (s *Server) waliSubmit(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	now := s.now()
	d := templates.WaliForm{
		Phone:      s.phone(r, "wali", "ajukan", "Ajukan izin"),
		DepartDate: r.FormValue("depart_date"), DepartTime: r.FormValue("depart_time"),
		DueDate: r.FormValue("due_date"), DueTime: r.FormValue("due_time"),
		Destination: strings.TrimSpace(r.FormValue("destination")), Pickup: strings.TrimSpace(r.FormValue("pickup")),
		Reason: strings.TrimSpace(r.FormValue("reason")), Errors: map[string]string{},
	}
	var done, approvedNow bool
	err := s.tx(r, func(q *sqlc.Queries, _ pgx.Tx) error {
		if err := s.waliForm(r, q, &d); err != nil {
			return err
		}
		santri, err := uuid.Parse(r.FormValue("santri"))
		if err != nil || santri.String() != d.ChildID {
			return errors.New("wali submitted for a santri that is not theirs")
		}
		typeID, err := uuid.Parse(r.FormValue("type"))
		if err != nil {
			d.Errors["type"] = "Pilih jenis izin."
		}
		lt, err := q.LeaveType(ctx, typeID)
		if err != nil {
			d.Errors["type"] = "Pilih jenis izin."
		}
		depart, ok1 := parseLocal(d.DepartDate, d.DepartTime)
		due, ok2 := parseLocal(d.DueDate, d.DueTime)
		switch {
		case !ok1:
			d.Errors["depart"] = "Isi tanggal dan jam keluar."
		case depart.Before(now):
			d.Errors["depart"] = "Jam keluar sudah lewat. Pilih waktu setelah " + ui.Clock(now) + " hari ini."
		}
		switch {
		case !ok2:
			d.Errors["due"] = "Isi tanggal dan jam kembali."
		case ok1 && !due.After(depart):
			d.Errors["due"] = "Waktu kembali harus setelah waktu keluar."
		case ok1 && lt.ID != uuid.Nil && due.Sub(depart) > time.Duration(lt.DefaultMaxHours)*time.Hour:
			d.Errors["due"] = "Izin " + strings.ToLower(lt.Name) + " paling lama " + strconv.Itoa(int(lt.DefaultMaxHours)) + " jam. Majukan waktu kembali, atau pilih jenis izin lain."
		}
		if d.Destination == "" {
			d.Errors["destination"] = "Tulis tujuan, misalnya kota atau nama klinik."
		}
		if d.Pickup == "" {
			d.Errors["pickup"] = "Tulis nama penjemput."
		}
		if d.Reason == "" {
			d.Errors["reason"] = "Tulis alasan singkat agar pengurus bisa memutuskan."
		}
		if len(d.Errors) > 0 {
			return nil
		}
		var auto int
		rules, err := q.LeaveTypes(ctx)
		if err != nil {
			return err
		}
		for _, t := range rules {
			if t.ID == lt.ID {
				auto = int(t.AutoApproveMaxHours)
			}
		}
		req := leave.Submit(leave.Request{ApprovalLevels: int(lt.ApprovalLevels), DepartAt: depart, ReturnDueAt: due, AutoApproveMaxHours: auto})
		row, err := q.InsertLeave(ctx, sqlc.InsertLeaveParams{
			SantriID: santri, LeaveTypeID: lt.ID, DepartAt: depart, ReturnDueAt: due,
			Destination: d.Destination, Reason: d.Reason, PickupPerson: d.Pickup,
			Status: sqlc.LeaveStatus(req.Status), CreatedAt: now,
		})
		if err != nil {
			return err
		}
		if err := q.InsertLeaveEvent(ctx, sqlc.InsertLeaveEventParams{LeaveRequestID: row.ID, ToStatus: sqlc.LeaveStatusSubmitted, At: now}); err != nil {
			return err
		}
		if req.Status == leave.Approved {
			from := sqlc.LeaveStatusSubmitted
			if err := q.InsertSystemLeaveEvent(ctx, sqlc.InsertSystemLeaveEventParams{
				LeaveRequestID: row.ID, FromStatus: &from, ToStatus: sqlc.LeaveStatusApproved, Note: "Disetujui otomatis", At: now,
			}); err != nil {
				return err
			}
			if err := q.InsertAutoApproval(ctx, sqlc.InsertAutoApprovalParams{LeaveRequestID: row.ID, At: now}); err != nil {
				return err
			}
			if err := s.issuePass(ctx, q, row.ID, santri, depart, due); err != nil {
				return err
			}
			if err := s.notifyWali(ctx, q, row, "leave_approved", now); err != nil {
				return err
			}
		}
		done = true
		approvedNow = req.Status == leave.Approved
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !done {
		w.WriteHeader(http.StatusUnprocessableEntity)
		s.render(w, r, templates.WaliNewPage(d))
		return
	}
	s.publishFigures(ctx)
	if approvedNow {
		http.Redirect(w, r, "/wali?ok=otomatis", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/wali?ok=kirim", http.StatusSeeOther)
}

func (s *Server) waliLeave(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	d := templates.WaliLeave{Phone: s.phone(r, "wali", "beranda", "Garis waktu izin")}
	err = s.tx(r, func(q *sqlc.Queries, _ pgx.Tx) error {
		// RLS hides other families' requests, so a foreign id is not found.
		v, err := s.leaveView(r.Context(), q, r, id)
		v.CanApprove, v.CanReject, v.Blocked = false, false, ""
		d.View = v
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.render(w, r, templates.WaliLeavePage(d))
}

func (s *Server) waliInbox(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	now := s.now()
	p := pageParam(r, "p")
	d := templates.WaliInbox{Phone: s.phone(r, "wali", "kabar", "Kabar")}
	err := s.tx(r, func(q *sqlc.Queries, _ pgx.Tx) error {
		kids, err := q.Children(ctx)
		if err != nil {
			return err
		}
		names := map[uuid.UUID]string{}
		for _, c := range kids {
			names[c.ID] = c.Name
		}
		me := sessionOf(r).User
		total, err := q.CountNotifications(ctx, me)
		if err != nil {
			return err
		}
		ns, err := q.NotificationsPage(ctx, sqlc.NotificationsPageParams{RecipientID: me, Lim: pageSize, Off: int32((p - 1) * pageSize)})
		if err != nil {
			return err
		}
		for _, n := range ns {
			d.Kabar = append(d.Kabar, kabarOf(n, names, now))
		}
		d.Page = templates.Page{N: p, Total: int(total), Size: pageSize, Href: func(n int) string { return "/wali/kabar?p=" + strconv.Itoa(n) }}
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.render(w, r, templates.WaliInboxPage(d))
}
