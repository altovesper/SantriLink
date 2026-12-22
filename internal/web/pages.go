package web

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/altovesper/santrilink/internal/store/sqlc"
	"github.com/altovesper/santrilink/internal/ui"
	"github.com/altovesper/santrilink/web/templates"
)

func (s *Server) santriList(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	room, _ := uuid.Parse(r.URL.Query().Get("kamar"))
	p := pageParam(r, "p")
	d := templates.SantriList{Q: q}
	err := s.tx(r, func(db *sqlc.Queries, _ pgx.Tx) error {
		d.Shell = s.shell(r, db, "santri", "Santri", "Santri")
		rooms, err := db.ListRooms(ctx, s.now())
		if err != nil {
			return err
		}
		for _, rm := range rooms {
			d.Rooms = append(d.Rooms, templates.RoomOption{ID: rm.ID.String(), Name: rm.Name, Selected: rm.ID == room})
		}
		total, err := db.CountSantri(ctx, sqlc.CountSantriParams{Room: room, Q: q})
		if err != nil {
			return err
		}
		rows, err := db.ListSantri(ctx, sqlc.ListSantriParams{Room: room, Q: q, Lim: pageSize, Off: int32((p - 1) * pageSize)})
		if err != nil {
			return err
		}
		for _, sn := range rows {
			row := templates.SantriRow{
				Name: sn.Name, NIS: sn.Nis, Class: sn.ClassLevel, Room: sn.RoomName, Guardian: sn.GuardianName,
				State: ui.CampusState(sn.State), Tone: ui.CampusTone(sn.State),
			}
			if sn.State != "on_campus" {
				row.Href = "/app/izin?tab=di-luar"
			}
			d.Rows = append(d.Rows, row)
		}
		base := "/app/santri?q=" + urlQuery(q)
		if room != uuid.Nil {
			base += "&kamar=" + room.String()
		}
		d.Page = templates.Page{N: p, Total: int(total), Size: pageSize, Href: func(n int) string { return base + "&p=" + strconv.Itoa(n) }}
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.render(w, r, templates.SantriPage(d))
}

func (s *Server) report(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	now := s.now().In(ui.WIB)
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, ui.WIB)
	if m, err := time.ParseInLocation("2006-01", r.URL.Query().Get("bulan"), ui.WIB); err == nil && !m.After(start) {
		start = m
	}
	until := start.AddDate(0, 1, 0)
	d := templates.Report{Month: ui.Month(start), Printed: ui.DateTime(now)}
	// The seed holds about two months, so only one month back is offered.
	if !start.Before(time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, ui.WIB)) {
		d.Prev = "/app/laporan?bulan=" + start.AddDate(0, -1, 0).Format("2006-01")
	}
	err := s.tx(r, func(q *sqlc.Queries, _ pgx.Tx) error {
		d.Shell = s.shell(r, q, "laporan", "Laporan", "Laporan")
		d.Pesantren = d.Shell.Pesantren
		st, err := q.MonthlyLeaveStats(ctx, sqlc.MonthlyLeaveStatsParams{Since: start, Until: until})
		if err != nil {
			return err
		}
		late, err := q.LateReturnsBySantri(ctx, sqlc.LateReturnsBySantriParams{Since: start, Until: until})
		if err != nil {
			return err
		}
		onTime := "—"
		if st.Taken > 0 {
			onTime = strconv.Itoa(int(100*(st.Taken-st.Late)/st.Taken)) + "%"
		}
		d.Figs = []templates.ReportFig{
			{Label: "Izin dipakai", Value: ui.Number(int(st.Taken)), Note: "keluar lewat gerbang"},
			{Label: "Kembali tepat waktu", Value: onTime, Note: ui.Number(int(st.Late)) + " terlambat"},
			{Label: "Ditolak", Value: ui.Number(int(st.Rejected)), Note: "dengan catatan ke wali"},
			{Label: "Masih menunggu", Value: ui.Number(int(st.Waiting)), Note: "per " + ui.DayMonth(now)},
		}
		for _, l := range late {
			d.Late = append(d.Late, templates.ReportLate{Name: l.Name, Room: l.RoomName, Times: strconv.Itoa(int(l.Times)) + "×", Minutes: ui.Minutes(int(l.Minutes))})
		}
		fair, _, err := fairnessFor(ctx, q, start, until)
		if err != nil {
			return err
		}
		d.Fair = fair
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.render(w, r, templates.ReportPage(d))
}

func (s *Server) guide(w http.ResponseWriter, r *http.Request) {
	var sh templates.Shell
	err := s.tx(r, func(q *sqlc.Queries, _ pgx.Tx) error {
		sh = s.shell(r, q, "panduan", "Panduan", "Panduan")
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.render(w, r, templates.GuidePage(sh))
}

func urlQuery(s string) string { return url.QueryEscape(s) }

// fairnessFor sums the published duty nights per resident between since and
// until, then reports the lowest and highest count in each room.
func fairnessFor(ctx context.Context, q *sqlc.Queries, since, until time.Time) ([]templates.ReportFair, int, error) {
	hist, err := q.DutyHistory(ctx, sqlc.DutyHistoryParams{Before: until, Since: since})
	if err != nil {
		return nil, 0, err
	}
	counts := map[uuid.UUID]int{}
	for _, h := range hist {
		counts[h.SantriID]++
	}
	rooms, err := q.ListRooms(ctx, since)
	if err != nil {
		return nil, 0, err
	}
	residents, err := q.ListResidents(ctx, since)
	if err != nil {
		return nil, 0, err
	}
	var out []templates.ReportFair
	worst := 0
	for _, rm := range rooms {
		lo, hi, n := 1<<30, 0, 0
		for _, sn := range residents {
			if sn.RoomID != rm.ID {
				continue
			}
			c := counts[sn.ID]
			lo, hi, n = min(lo, c), max(hi, c), n+1
		}
		if n == 0 {
			continue
		}
		worst = max(worst, hi-lo)
		out = append(out, templates.ReportFair{Room: rm.Name, Range: strconv.Itoa(lo) + "–" + strconv.Itoa(hi), Spread: "±" + strconv.Itoa(hi-lo)})
	}
	return out, worst, nil
}
