package web

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/altovesper/santrilink/internal/leave"
	"github.com/altovesper/santrilink/internal/pass"
	"github.com/altovesper/santrilink/internal/store/sqlc"
	"github.com/altovesper/santrilink/internal/ui"
	"github.com/altovesper/santrilink/web/templates"
)

func (s *Server) gateHome(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	now := s.now()
	d := templates.Gate{Phone: s.phone(r, "gerbang", "", "SantriLink Gerbang")}
	err := s.tx(r, func(q *sqlc.Queries, _ pgx.Tx) error {
		gates, err := q.Gates(ctx)
		if err != nil {
			return err
		}
		if len(gates) > 0 {
			d.GateName = gates[0].Name
		}
		scans, err := q.RecentScans(ctx, pageSize)
		if err != nil {
			return err
		}
		for _, sc := range scans {
			d.Recent = append(d.Recent, scanRow(sc.SantriName, sc.RoomName, string(sc.Direction), int(sc.LateMinutes), sc.ScannedAt, sc.CapturedOffline, now))
		}
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.render(w, r, templates.GatePage(d))
}

func scanRow(name, room, dir string, late int, at time.Time, offline bool, now time.Time) templates.ScanRow {
	row := templates.ScanRow{Name: name, Room: room, When: ui.Clock(at), Label: "Keluar", Tone: "olive"}
	if dir == "in" {
		row.Label, row.Tone = "Kembali", "ok"
		if late > 0 {
			row.Label, row.Tone = "Kembali, terlambat "+ui.Minutes(late), "late"
		}
	}
	if offline {
		row.Note = "dipindai tanpa sinyal"
	}
	_ = now
	return row
}

// gateKey is what the phone keeps to decide on a pass without signal.
type gateKey struct {
	Now     int64               `json:"now"`
	Keys    []string            `json:"keys"`
	Revoked []string            `json:"revoked"`
	Passes  map[string]gatePass `json:"passes"`
}

type gatePass struct {
	Name   string `json:"name"`
	Room   string `json:"room"`
	NIS    string `json:"nis"`
	Status string `json:"status"`
	Due    int64  `json:"due"`
	Token  string `json:"token,omitempty"`
}

// gateKeys sends public keys, revoked passes and the passes that may cross
// the gate today. The private key never leaves the server.
func (s *Server) gateKeys(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	out := gateKey{Now: s.now().UnixMilli(), Passes: map[string]gatePass{}, Revoked: []string{}}
	out.Keys = []string{base64.StdEncoding.EncodeToString(s.Key.Public().(ed25519.PublicKey))}
	err := s.tx(r, func(q *sqlc.Queries, _ pgx.Tx) error {
		revoked, err := q.RevokedPasses(ctx)
		if err != nil {
			return err
		}
		for _, id := range revoked {
			out.Revoked = append(out.Revoked, id.String())
		}
		active, err := q.ActivePasses(ctx)
		if err != nil {
			return err
		}
		for _, p := range active {
			out.Passes[p.ID.String()] = gatePass{
				Name: p.SantriName, Room: p.RoomName, NIS: p.Nis, Status: string(p.Status),
				Due: p.ReturnDueAt.UnixMilli(), Token: p.Token,
			}
		}
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(out)
}

type scanIn struct {
	ID        string `json:"id"`
	Token     string `json:"token"`
	Direction string `json:"direction"`
	At        int64  `json:"at"`
	Offline   bool   `json:"offline"`
}

type scanOut struct {
	Result  string `json:"result"` // out, in, late, duplicate, refused
	Message string `json:"message"`
}

// gateScan records one scan. The phone already decided; the server checks
// again and stays idempotent, because an offline queue may send twice.
func (s *Server) gateScan(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	reply := func(code int, out scanOut) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(out)
	}
	var in scanIn
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in); err != nil {
		reply(http.StatusBadRequest, scanOut{Result: "refused", Message: "Data pindaian tidak terbaca."})
		return
	}
	id, err := uuid.Parse(in.ID)
	if err != nil || id.Version() != 7 {
		reply(http.StatusBadRequest, scanOut{Result: "refused", Message: "Id pindaian harus UUID v7."})
		return
	}
	now := s.now()
	at := time.UnixMilli(in.At)
	// Offline scans keep their own time, within reason.
	if at.After(now.Add(5*time.Minute)) || at.Before(now.Add(-48*time.Hour)) {
		at = now
	}
	kind := map[string]leave.Kind{"out": leave.EvScanOut, "in": leave.EvScanIn}[in.Direction]
	if kind == "" {
		reply(http.StatusBadRequest, scanOut{Result: "refused", Message: "Arah pindai tidak dikenal."})
		return
	}
	var out scanOut
	code := http.StatusOK
	err = s.tx(r, func(q *sqlc.Queries, _ pgx.Tx) error {
		if _, err := q.ScanByID(ctx, id); err == nil {
			out = scanOut{Result: "duplicate", Message: "Pindaian ini sudah tercatat."}
			return nil
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		claims, err := pass.Verify([]ed25519.PublicKey{s.Key.Public().(ed25519.PublicKey)}, in.Token, at)
		if err != nil {
			code, out = http.StatusUnprocessableEntity, scanOut{Result: "refused", Message: sentence(err.Error())}
			return nil
		}
		pid, _ := uuid.Parse(claims.PassID)
		p, err := q.PassByID(ctx, pid)
		if errors.Is(err, pgx.ErrNoRows) {
			code, out = http.StatusUnprocessableEntity, scanOut{Result: "refused", Message: "Surat izin tidak dikenal di pondok ini."}
			return nil
		} else if err != nil {
			return err
		}
		if p.RevokedAt != nil {
			code, out = http.StatusConflict, scanOut{Result: "refused", Message: "Surat izin ini sudah dicabut."}
			return nil
		}
		gates, err := q.Gates(ctx)
		if err != nil || len(gates) == 0 {
			return errors.New("no gate configured")
		}
		res, err := s.applyLeave(ctx, q, step{
			id: p.LeaveRequestID, kind: kind, role: leave.RoleGate,
			scanID: id, gate: gates[0].ID, offline: in.Offline, at: at,
		})
		var te leave.TransitionError
		if errors.As(err, &te) || errors.Is(err, leave.ErrFinal) {
			msg := p.SantriName + " sudah tercatat " + map[string]string{"out": "keluar", "in": "kembali"}[in.Direction] + " sebelumnya."
			code, out = http.StatusConflict, scanOut{Result: "duplicate", Message: msg}
			return nil
		} else if err != nil {
			return err
		}
		switch {
		case kind == leave.EvScanOut:
			out = scanOut{Result: "out", Message: p.SantriName + " keluar. Kembali paling lambat " + ui.DayMonth(p.ReturnDueAt) + " " + ui.Clock(p.ReturnDueAt) + "."}
		case res.LateMinutes > 0:
			out = scanOut{Result: "late", Message: p.SantriName + " kembali, terlambat " + ui.Minutes(res.LateMinutes) + "."}
		default:
			out = scanOut{Result: "in", Message: p.SantriName + " kembali tepat waktu."}
		}
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if out.Result == "out" || out.Result == "in" || out.Result == "late" {
		s.publishFigures(ctx)
	}
	reply(code, out)
}

// sentence capitalizes an error message for the gate screen.
func sentence(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:] + "."
}
