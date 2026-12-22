// Package duty builds the nightly duty roster: one santri per room per night.
//
// The engine is pure and deterministic. The same input always gives the same
// roster, and every assignment carries the facts it was decided on, so the
// screen can explain a choice ("fewest duties in the room, last duty 9 days
// ago") instead of asking people to trust it.
package duty

import (
	"cmp"
	"slices"
	"time"
)

// EngineVersion is stored with every generated roster.
const EngineVersion = "duty/1"

// Date is a calendar day with no time zone attached.
type Date struct {
	Year  int
	Month time.Month
	Day   int
}

// DateOf drops the clock and zone from t.
func DateOf(t time.Time) Date {
	y, m, d := t.Date()
	return Date{y, m, d}
}

// Time returns midnight UTC, which keeps day arithmetic exact.
func (d Date) Time() time.Time { return time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC) }

// AddDays moves n days forward (or back when n is negative).
func (d Date) AddDays(n int) Date { return DateOf(d.Time().AddDate(0, 0, n)) }

// Sub returns the number of days from o to d.
func (d Date) Sub(o Date) int { return int(d.Time().Sub(o.Time()).Hours() / 24) }

// Before reports whether d is earlier than o.
func (d Date) Before(o Date) bool { return d.Sub(o) < 0 }

func (d Date) String() string { return d.Time().Format("2006-01-02") }

// Santri is a room resident who can be put on duty.
type Santri struct {
	ID     string
	Name   string
	RoomID string
}

// Room is one dormitory room; each needs one person on duty per night.
type Room struct {
	ID   string
	Name string
}

// AbsenceKind is why a santri cannot take a night.
type AbsenceKind string

const (
	AbsenceLeave  AbsenceKind = "leave"  // izin keluar atau pulang
	AbsenceSick   AbsenceKind = "sick"   // sakit
	AbsenceExempt AbsenceKind = "exempt" // dibebaskan
)

// Absence covers the nights From through To, both inclusive.
type Absence struct {
	SantriID string
	From, To Date
	Kind     AbsenceKind
}

// Past is a duty night already served before the planned period.
type Past struct {
	SantriID string
	Date     Date
}

// Input is everything the engine looks at.
type Input struct {
	Rooms    []Room
	Santri   []Santri
	Start    Date
	Days     int
	History  []Past
	Absences []Absence
	// Duty counts only include nights on or after CountFrom, so an old
	// season does not decide this month. The zero value counts everything.
	CountFrom Date
}

// ReasonCode names the rule that decided an assignment.
type ReasonCode string

const (
	// Only one eligible santri had the fewest duties.
	ReasonFewestDuties ReasonCode = "fewest_duties"
	// Several tied on duties; this one waited longest since the last night.
	ReasonLongestSinceLast ReasonCode = "longest_since_last"
	// Still tied after both rules; the stable id order decided.
	ReasonIDTiebreak ReasonCode = "id_tiebreak"
	// Nobody in the room was eligible.
	ReasonGap ReasonCode = "gap"
)

// ExclusionKind is why a resident was left out of a night.
type ExclusionKind string

const (
	ExcludedLeave     ExclusionKind = "leave"
	ExcludedSick      ExclusionKind = "sick"
	ExcludedExempt    ExclusionKind = "exempt"
	ExcludedLastNight ExclusionKind = "duty_last_night"
)

// Exclusion records a resident who was not a candidate.
type Exclusion struct {
	SantriID string        `json:"santri_id"`
	Kind     ExclusionKind `json:"kind"`
}

// Facts are stored as reason_facts; sentences are built from them.
type Facts struct {
	// Duties counted for the chosen santri before this night.
	Count int `json:"count"`
	// Days since the chosen santri's last duty; -1 when never.
	DaysSinceLast int `json:"days_since_last"`
	// Eligible candidates, in the order the rules ranked them.
	Candidates int `json:"candidates"`
	// Santri who tied with the chosen one on the deciding rule's input.
	TiedWith []string    `json:"tied_with,omitempty"`
	Excluded []Exclusion `json:"excluded,omitempty"`
	// For a gap: the room that could lend someone, if any.
	BorrowRoomID   string `json:"borrow_room_id,omitempty"`
	BorrowSantriID string `json:"borrow_santri_id,omitempty"`
}

// Assignment is one cell of the room × night grid.
type Assignment struct {
	Date     Date
	RoomID   string
	SantriID string // empty for a gap
	Reason   ReasonCode
	Facts    Facts
}

// Gap reports whether the room has nobody on duty that night.
func (a Assignment) Gap() bool { return a.SantriID == "" }

// Roster is the engine's output, ordered by date and then by room order.
type Roster struct {
	Assignments []Assignment
}

type tally struct {
	count int
	last  Date
	ever  bool
}

// Plan builds the roster. It never mutates the input.
func Plan(in Input) Roster {
	residents := map[string][]Santri{}
	for _, s := range in.Santri {
		residents[s.RoomID] = append(residents[s.RoomID], s)
	}
	for id := range residents {
		slices.SortFunc(residents[id], func(a, b Santri) int { return cmp.Compare(a.ID, b.ID) })
	}

	tallies := map[string]*tally{}
	get := func(id string) *tally {
		t, ok := tallies[id]
		if !ok {
			t = &tally{}
			tallies[id] = t
		}
		return t
	}
	history := slices.Clone(in.History)
	slices.SortFunc(history, func(a, b Past) int { return a.Date.Sub(b.Date) })
	for _, p := range history {
		if !p.Date.Before(in.Start) {
			continue // the planned period is decided here, not by history
		}
		t := get(p.SantriID)
		if !p.Date.Before(in.CountFrom) || in.CountFrom == (Date{}) {
			t.count++
		}
		if !t.ever || t.last.Before(p.Date) {
			t.last, t.ever = p.Date, true
		}
	}

	absences := map[string][]Absence{}
	for _, a := range in.Absences {
		absences[a.SantriID] = append(absences[a.SantriID], a)
	}
	absentOn := func(id string, d Date) (AbsenceKind, bool) {
		for _, a := range absences[id] {
			if !d.Before(a.From) && !a.To.Before(d) {
				return a.Kind, true
			}
		}
		return "", false
	}

	var out Roster
	for day := range max(in.Days, 0) {
		date := in.Start.AddDays(day)
		tonight := map[string]bool{}
		start := len(out.Assignments)
		for _, room := range in.Rooms {
			a := assign(date, room, residents[room.ID], get, absentOn)
			if !a.Gap() {
				tonight[a.SantriID] = true
			}
			out.Assignments = append(out.Assignments, a)
		}
		// Gaps are filled in only after every room had its own pick, so a
		// suggestion never takes someone another room needs tonight.
		for i := start; i < len(out.Assignments); i++ {
			if out.Assignments[i].Gap() {
				suggestBorrow(&out.Assignments[i], in.Rooms, residents, get, absentOn, tonight)
			}
		}
		for _, a := range out.Assignments[start:] {
			if a.Gap() {
				continue
			}
			t := get(a.SantriID)
			t.count++
			t.last, t.ever = date, true
		}
	}
	return out
}

type candidate struct {
	santri Santri
	tally  tally
}

// since returns days since the last duty, or a large number when never, so
// that "never served" ranks as the longest wait.
func (c candidate) since(d Date) int {
	if !c.tally.ever {
		return 1 << 30
	}
	return d.Sub(c.tally.last)
}

func rank(cands []candidate, date Date) {
	slices.SortFunc(cands, func(a, b candidate) int {
		return cmp.Or(
			cmp.Compare(a.tally.count, b.tally.count),
			cmp.Compare(b.since(date), a.since(date)),
			cmp.Compare(a.santri.ID, b.santri.ID),
		)
	})
}

func eligible(
	date Date,
	people []Santri,
	get func(string) *tally,
	absentOn func(string, Date) (AbsenceKind, bool),
) (cands []candidate, excluded []Exclusion) {
	for _, s := range people {
		t := get(s.ID)
		if kind, ok := absentOn(s.ID, date); ok {
			excluded = append(excluded, Exclusion{s.ID, ExclusionKind(kind)})
			continue
		}
		if t.ever && date.Sub(t.last) == 1 {
			excluded = append(excluded, Exclusion{s.ID, ExcludedLastNight})
			continue
		}
		cands = append(cands, candidate{s, *t})
	}
	return cands, excluded
}

func assign(
	date Date,
	room Room,
	people []Santri,
	get func(string) *tally,
	absentOn func(string, Date) (AbsenceKind, bool),
) Assignment {
	cands, excluded := eligible(date, people, get, absentOn)
	a := Assignment{Date: date, RoomID: room.ID, Facts: Facts{Excluded: excluded, Candidates: len(cands)}}
	if len(cands) == 0 {
		a.Reason = ReasonGap
		a.Facts.DaysSinceLast = -1
		return a
	}
	rank(cands, date)
	best := cands[0]
	a.SantriID = best.santri.ID
	a.Facts.Count = best.tally.count
	a.Facts.DaysSinceLast = -1
	if best.tally.ever {
		a.Facts.DaysSinceLast = date.Sub(best.tally.last)
	}

	var sameCount, sameWait []string
	for _, c := range cands[1:] {
		if c.tally.count != best.tally.count {
			break
		}
		sameCount = append(sameCount, c.santri.ID)
		if c.since(date) == best.since(date) {
			sameWait = append(sameWait, c.santri.ID)
		}
	}
	switch {
	case len(sameCount) == 0:
		a.Reason = ReasonFewestDuties
	case len(sameWait) == 0:
		a.Reason = ReasonLongestSinceLast
		a.Facts.TiedWith = sameCount
	default:
		a.Reason = ReasonIDTiebreak
		a.Facts.TiedWith = sameWait
	}
	return a
}

func suggestBorrow(
	gap *Assignment,
	rooms []Room,
	residents map[string][]Santri,
	get func(string) *tally,
	absentOn func(string, Date) (AbsenceKind, bool),
	tonight map[string]bool,
) {
	var best *candidate
	var bestRoom string
	spare := -1
	for _, room := range rooms {
		if room.ID == gap.RoomID {
			continue
		}
		cands, _ := eligible(gap.Date, residents[room.ID], get, absentOn)
		cands = slices.DeleteFunc(cands, func(c candidate) bool { return tonight[c.santri.ID] })
		if len(cands) == 0 {
			continue
		}
		rank(cands, gap.Date)
		// Prefer the room with the most people to spare, then the fairest pick.
		if len(cands) > spare || (len(cands) == spare && best != nil && less(cands[0], *best, gap.Date)) {
			c := cands[0]
			best, bestRoom, spare = &c, room.ID, len(cands)
		}
	}
	if best != nil {
		gap.Facts.BorrowRoomID = bestRoom
		gap.Facts.BorrowSantriID = best.santri.ID
	}
}

func less(a, b candidate, d Date) bool {
	s := []candidate{b, a}
	rank(s, d)
	return s[0].santri.ID == a.santri.ID
}
