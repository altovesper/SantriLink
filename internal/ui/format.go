// Package ui holds the wording and number formats shared by the web app and
// both PWAs, so every surface says the same thing the same way.
package ui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/altovesper/santrilink/internal/duty"
)

var days = []string{"Min", "Sen", "Sel", "Rab", "Kam", "Jum", "Sab"}
var longDays = []string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}
var months = []string{"", "Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}
var longMonths = []string{"", "Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

// WIB is the zone every time is shown in.
var WIB = time.FixedZone("WIB", 7*3600)

// Date is "Sel, 22 Des 2026".
func Date(t time.Time) string {
	t = t.In(WIB)
	return fmt.Sprintf("%s, %d %s %d", days[t.Weekday()], t.Day(), months[t.Month()], t.Year())
}

// LongDate is "Selasa, 22 Desember 2026".
func LongDate(t time.Time) string {
	t = t.In(WIB)
	return fmt.Sprintf("%s, %d %s %d", longDays[t.Weekday()], t.Day(), longMonths[t.Month()], t.Year())
}

// DayMonth is "22 Des".
func DayMonth(t time.Time) string {
	t = t.In(WIB)
	return fmt.Sprintf("%d %s", t.Day(), months[t.Month()])
}

// Weekday is "Sel".
func Weekday(t time.Time) string { return days[t.In(WIB).Weekday()] }

// Clock is "07.15".
func Clock(t time.Time) string { return t.In(WIB).Format("15.04") }

// DateTime is "Sel, 22 Des 2026 · 20.15".
func DateTime(t time.Time) string { return Date(t) + " · " + Clock(t) }

// When is short for recent times: "20.15" today, "kemarin 20.15", or a date.
func When(t, now time.Time) string {
	a, b := duty.DateOf(t.In(WIB)), duty.DateOf(now.In(WIB))
	switch b.Sub(a) {
	case 0:
		return Clock(t)
	case 1:
		return "kemarin " + Clock(t)
	case -1:
		return "besok " + Clock(t)
	}
	return DayMonth(t) + " " + Clock(t)
}

// Number is "1.204".
func Number(n int) string {
	s := strconv.Itoa(max(n, -n))
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	if n < 0 {
		return "-" + b.String()
	}
	return b.String()
}

// Minutes is "40 menit" or "2 jam 5 menit".
func Minutes(m int) string {
	switch {
	case m < 60:
		return fmt.Sprintf("%d menit", m)
	case m%60 == 0:
		return fmt.Sprintf("%d jam", m/60)
	}
	return fmt.Sprintf("%d jam %d menit", m/60, m%60)
}

// Duration between two times in hours or days, for leave lengths.
func Duration(from, to time.Time) string {
	h := int(to.Sub(from).Hours() + 0.5)
	if h < 24 {
		return fmt.Sprintf("%d jam", h)
	}
	if h%24 == 0 {
		return fmt.Sprintf("%d hari", h/24)
	}
	return fmt.Sprintf("%d hari %d jam", h/24, h%24)
}

// DaysAgo is "9 hari lalu", "kemarin", or "belum pernah".
func DaysAgo(n int) string {
	switch {
	case n < 0:
		return "belum pernah"
	case n == 0:
		return "hari ini"
	case n == 1:
		return "kemarin"
	}
	return fmt.Sprintf("%d hari lalu", n)
}

// Initials is "AF" for "Ahmad Fauzi", for the initial avatars.
func Initials(name string) string {
	var out []rune
	for _, w := range strings.Fields(name) {
		r := []rune(w)
		if len(r) == 0 || !isLetter(r[0]) || honorific(w) {
			continue
		}
		out = append(out, r[0])
		if len(out) == 2 {
			break
		}
	}
	return strings.ToUpper(string(out))
}

func isLetter(r rune) bool { return (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') }

// FirstName drops honorifics: "Ustadz Fauzan Hakim" -> "Fauzan".
func FirstName(name string) string {
	for _, w := range strings.Fields(name) {
		if !honorific(w) {
			return w
		}
	}
	return name
}

func honorific(w string) bool {
	switch strings.ToLower(strings.TrimSuffix(w, ".")) {
	case "ustadz", "kh", "ibu", "bapak", "kang", "hj", "h":
		return true
	}
	return false
}

// Month is "Desember 2026".
func Month(t time.Time) string {
	t = t.In(WIB)
	return fmt.Sprintf("%s %d", longMonths[t.Month()], t.Year())
}

// Waktu names the part of the day in WIB. The canopy at the top of every
// screen follows it, so the app at night looks like night.
func Waktu(t time.Time) string {
	switch h := t.In(WIB).Hour(); {
	case h >= 3 && h < 5:
		return "subuh"
	case h >= 5 && h < 11:
		return "pagi"
	case h >= 11 && h < 15:
		return "siang"
	case h >= 15 && h < 18:
		return "sore"
	default:
		return "malam"
	}
}
