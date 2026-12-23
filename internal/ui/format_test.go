package ui

import (
	"testing"
	"time"

	"github.com/altovesper/santrilink/internal/duty"
	"github.com/altovesper/santrilink/internal/leave"
)

var now = time.Date(2026, 12, 22, 20, 15, 0, 0, WIB)

func TestFormats(t *testing.T) {
	cases := map[string]string{
		Date(now):                            "Sel, 22 Des 2026",
		LongDate(now):                        "Selasa, 22 Desember 2026",
		Clock(now.Add(-13 * time.Hour)):      "07.15",
		Number(1204):                         "1.204",
		Number(1234567):                      "1.234.567",
		Number(-5):                           "-5",
		Minutes(40):                          "40 menit",
		Minutes(125):                         "2 jam 5 menit",
		Duration(now, now.Add(52*time.Hour)): "2 hari 4 jam",
		DaysAgo(9):                           "9 hari lalu",
		DaysAgo(-1):                          "belum pernah",
		When(now.Add(-24*time.Hour), now):    "kemarin 20.15",
		Initials("KH. Abdullah Faqih"):       "AF",
		Initials("Ahmad Fauzi"):              "AF",
		FirstName("Ustadz Fauzan Hakim"):     "Fauzan",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

// Every status and reason must have Indonesian wording; web and PWA both
// read these functions.
func TestEveryCodeHasWords(t *testing.T) {
	for _, s := range []leave.Status{leave.Submitted, leave.InReview, leave.Approved, leave.Rejected, leave.Cancelled, leave.Out, leave.Returned, leave.ReturnedLate, leave.Expired} {
		if s.Label() == string(s) {
			t.Errorf("status %s has no label", s)
		}
	}
	for _, k := range []duty.ExclusionKind{duty.ExcludedLeave, duty.ExcludedSick, duty.ExcludedExempt, duty.ExcludedLastNight} {
		if Exclusion(k) == string(k) {
			t.Errorf("exclusion %s has no words", k)
		}
	}
	for _, r := range []string{"pengasuh", "pengurus", "musyrif", "petugas_gerbang", "wali"} {
		if Role(r) == r {
			t.Errorf("role %s has no label", r)
		}
	}
	for _, tpl := range []string{"leave_approved", "leave_rejected", "santri_out", "santri_in", "santri_late"} {
		if title, _ := Notification(tpl, "Ahmad Fauzi", "17.00"); title == tpl {
			t.Errorf("notification %s has no words", tpl)
		}
	}
}

func TestReasonSentences(t *testing.T) {
	names := func(id string) string {
		return map[string]string{"a": "Ahmad Fauzi", "b": "Rizki Pratama", "r2": "Kamar Umar"}[id]
	}
	got := Reason(duty.ReasonFewestDuties, duty.Facts{Count: 3, DaysSinceLast: 9}, "Ahmad Fauzi", names)
	want := "Ahmad Fauzi bertugas karena paling sedikit piket di kamarnya: 3 kali piket dalam 30 hari, terakhir piket 9 hari lalu."
	if got != want {
		t.Errorf("got %q", got)
	}
	got = Reason(duty.ReasonGap, duty.Facts{BorrowSantriID: "b", BorrowRoomID: "r2"}, "", names)
	if got != "Tidak ada penghuni yang bisa piket malam ini. Saran: pinjam Rizki Pratama dari Kamar Umar." {
		t.Errorf("got %q", got)
	}
}

func TestWaktu(t *testing.T) {
	for h, want := range map[int]string{0: "malam", 3: "subuh", 6: "pagi", 12: "siang", 16: "sore", 18: "malam", 20: "malam"} {
		at := time.Date(2026, 12, 22, h, 15, 0, 0, WIB)
		if got := Waktu(at); got != want {
			t.Errorf("Waktu(%02d.15) = %q, want %q", h, got, want)
		}
	}
}
