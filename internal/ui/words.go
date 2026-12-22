package ui

import (
	"fmt"
	"strings"

	"github.com/altovesper/santrilink/internal/duty"
)

// Role labels shared by every surface.
func Role(r string) string {
	switch r {
	case "pengasuh":
		return "Pengasuh"
	case "pengurus":
		return "Pengurus"
	case "musyrif":
		return "Musyrif"
	case "petugas_gerbang":
		return "Petugas gerbang"
	case "wali":
		return "Wali santri"
	}
	return r
}

// CampusState labels on_campus_now.state.
func CampusState(s string) string {
	switch s {
	case "late":
		return "Terlambat kembali"
	case "on_leave":
		return "Sedang izin"
	}
	return "Di pondok"
}

// CampusTone is the colour token for a campus state.
func CampusTone(s string) string {
	switch s {
	case "late":
		return "late"
	case "on_leave":
		return "olive"
	}
	return "ok"
}

// Exclusion explains why someone was not a candidate.
func Exclusion(k duty.ExclusionKind) string {
	switch k {
	case duty.ExcludedLeave:
		return "izin"
	case duty.ExcludedSick:
		return "sakit"
	case duty.ExcludedExempt:
		return "dibebaskan"
	case duty.ExcludedLastNight:
		return "piket semalam"
	}
	return string(k)
}

// Conflict explains a swap conflict in one line.
func Conflict(c duty.Conflict, name string) string {
	switch c.Kind {
	case duty.ConflictConsecutive:
		return fmt.Sprintf("%s jadi piket dua malam berturut-turut (%s).", name, DayMonth(c.Date.Time()))
	case duty.ConflictTwiceTonight:
		return fmt.Sprintf("%s piket di dua kamar pada %s.", name, DayMonth(c.Date.Time()))
	case duty.ConflictAbsent:
		return fmt.Sprintf("%s %s pada %s.", name, Exclusion(duty.ExclusionKind(c.Absence)), DayMonth(c.Date.Time()))
	case duty.ConflictOtherRoom:
		return fmt.Sprintf("%s bukan penghuni kamar ini; tercatat sebagai pinjaman.", name)
	}
	return string(c.Kind)
}

// Reason builds the sentence for a duty pick from its stored facts, never
// from free text. names maps santri ids to names.
func Reason(code duty.ReasonCode, f duty.Facts, chosen string, names func(string) string) string {
	var b strings.Builder
	switch code {
	case duty.ReasonGap:
		b.WriteString("Tidak ada penghuni yang bisa piket malam ini.")
		if f.BorrowSantriID != "" {
			fmt.Fprintf(&b, " Saran: pinjam %s dari %s.", names(f.BorrowSantriID), names(f.BorrowRoomID))
		}
		return b.String()
	case "history":
		return fmt.Sprintf("%s sudah menjalankan piket malam ini.", chosen)
	}
	count := fmt.Sprintf("%d kali piket dalam 30 hari", f.Count)
	if f.Count == 0 {
		count = "belum piket dalam 30 hari"
	}
	switch code {
	case duty.ReasonFewestDuties:
		fmt.Fprintf(&b, "%s bertugas karena paling sedikit piket di kamarnya: %s", chosen, count)
	case duty.ReasonLongestSinceLast:
		fmt.Fprintf(&b, "%s sama sedikitnya dengan %s (%s), tetapi paling lama tidak piket", chosen, list(f.TiedWith, names), count)
	case duty.ReasonIDTiebreak:
		fmt.Fprintf(&b, "%s, %s, dan jeda sejak piket terakhir sama dengan %s; urutan tetap memilih %s", chosen, count, list(f.TiedWith, names), FirstName(chosen))
	}
	if code != duty.ReasonIDTiebreak {
		if f.DaysSinceLast < 0 {
			b.WriteString(", belum pernah piket sebelumnya.")
		} else {
			fmt.Fprintf(&b, ", terakhir piket %s.", DaysAgo(f.DaysSinceLast))
		}
	} else {
		b.WriteString(".")
	}
	return b.String()
}

func list(ids []string, names func(string) string) string {
	out := make([]string, 0, len(ids))
	for i, id := range ids {
		if i == 3 {
			out = append(out, fmt.Sprintf("%d lainnya", len(ids)-3))
			break
		}
		out = append(out, FirstName(names(id)))
	}
	switch len(out) {
	case 0:
		return ""
	case 1:
		return out[0]
	}
	return strings.Join(out[:len(out)-1], ", ") + " dan " + out[len(out)-1]
}

// Notification renders a wali notification preview.
func Notification(template, child string, due string) (title, body string) {
	first := FirstName(child)
	switch template {
	case "leave_approved":
		return "Izin disetujui", fmt.Sprintf("Izin %s disetujui. Surat izin QR sudah bisa dibuka di aplikasi.", first)
	case "leave_rejected":
		return "Izin ditolak", fmt.Sprintf("Izin %s tidak disetujui. Lihat catatan pengurus di riwayat izin.", first)
	case "santri_out":
		return "Keluar pondok", fmt.Sprintf("%s keluar pondok. Jadwal kembali %s.", first, due)
	case "santri_in":
		return "Kembali ke pondok", fmt.Sprintf("%s sudah kembali ke pondok.", first)
	case "santri_late":
		return "Terlambat kembali", fmt.Sprintf("%s belum kembali sejak batas %s. Pengurus keamanan sudah diberi tahu.", first, due)
	}
	return template, ""
}
