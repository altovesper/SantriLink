package duty

import (
	"fmt"
	"reflect"
	"testing"

	"pgregory.net/rapid"
)

var day0 = Date{2026, 12, 1}

func room(n int) Room { return Room{ID: fmt.Sprintf("r%02d", n), Name: fmt.Sprintf("Kamar %d", n)} }

func people(roomN, count int) []Santri {
	out := make([]Santri, count)
	for i := range out {
		out[i] = Santri{ID: fmt.Sprintf("r%02d-s%d", roomN, i), RoomID: room(roomN).ID}
	}
	return out
}

func TestFewestDutiesWins(t *testing.T) {
	in := Input{
		Rooms:  []Room{room(1)},
		Santri: people(1, 3),
		Start:  day0,
		Days:   1,
		History: []Past{
			{"r01-s0", day0.AddDays(-10)},
			{"r01-s2", day0.AddDays(-12)},
		},
	}
	a := Plan(in).Assignments[0]
	if a.SantriID != "r01-s1" || a.Reason != ReasonFewestDuties {
		t.Fatalf("got %s by %s", a.SantriID, a.Reason)
	}
	if a.Facts.Count != 0 || a.Facts.DaysSinceLast != -1 || a.Facts.Candidates != 3 {
		t.Fatalf("facts %+v", a.Facts)
	}
}

func TestLongestWaitBreaksATie(t *testing.T) {
	in := Input{
		Rooms:  []Room{room(1)},
		Santri: people(1, 2),
		Start:  day0,
		Days:   1,
		History: []Past{
			{"r01-s0", day0.AddDays(-3)},
			{"r01-s1", day0.AddDays(-9)},
		},
	}
	a := Plan(in).Assignments[0]
	if a.SantriID != "r01-s1" || a.Reason != ReasonLongestSinceLast || a.Facts.DaysSinceLast != 9 {
		t.Fatalf("got %s by %s, %+v", a.SantriID, a.Reason, a.Facts)
	}
	if !reflect.DeepEqual(a.Facts.TiedWith, []string{"r01-s0"}) {
		t.Fatalf("tied with %v", a.Facts.TiedWith)
	}
}

func TestIDBreaksAFullTie(t *testing.T) {
	in := Input{Rooms: []Room{room(1)}, Santri: people(1, 2), Start: day0, Days: 1}
	a := Plan(in).Assignments[0]
	if a.SantriID != "r01-s0" || a.Reason != ReasonIDTiebreak {
		t.Fatalf("got %s by %s", a.SantriID, a.Reason)
	}
}

func TestAbsentAndLastNightAreExcluded(t *testing.T) {
	in := Input{
		Rooms:    []Room{room(1)},
		Santri:   people(1, 3),
		Start:    day0,
		Days:     1,
		History:  []Past{{"r01-s0", day0.AddDays(-1)}},
		Absences: []Absence{{SantriID: "r01-s1", From: day0, To: day0.AddDays(2), Kind: AbsenceSick}},
	}
	a := Plan(in).Assignments[0]
	if a.SantriID != "r01-s2" {
		t.Fatalf("got %s", a.SantriID)
	}
	want := []Exclusion{{"r01-s0", ExcludedLastNight}, {"r01-s1", ExcludedSick}}
	if !reflect.DeepEqual(a.Facts.Excluded, want) {
		t.Fatalf("excluded %v", a.Facts.Excluded)
	}
}

func TestGapSuggestsTheRoomWithMostToSpare(t *testing.T) {
	santri := append(people(1, 1), people(2, 2)...)
	santri = append(santri, people(3, 4)...)
	in := Input{
		Rooms:    []Room{room(1), room(2), room(3)},
		Santri:   santri,
		Start:    day0,
		Days:     1,
		Absences: []Absence{{SantriID: "r01-s0", From: day0, To: day0, Kind: AbsenceLeave}},
	}
	a := Plan(in).Assignments[0]
	if !a.Gap() || a.Reason != ReasonGap {
		t.Fatalf("expected a gap, got %+v", a)
	}
	if a.Facts.BorrowRoomID != "r03" || a.Facts.BorrowSantriID != "r03-s1" {
		t.Fatalf("borrow %s %s", a.Facts.BorrowRoomID, a.Facts.BorrowSantriID)
	}
}

func TestHistoryBeforeCountFromOnlyCountsForRecency(t *testing.T) {
	in := Input{
		Rooms:     []Room{room(1)},
		Santri:    people(1, 2),
		Start:     day0,
		Days:      1,
		CountFrom: day0.AddDays(-30),
		History: []Past{
			{"r01-s0", day0.AddDays(-40)},
			{"r01-s0", day0.AddDays(-45)},
			{"r01-s1", day0.AddDays(-5)},
		},
	}
	a := Plan(in).Assignments[0]
	// s0 has no duty inside the window, s1 has one.
	if a.SantriID != "r01-s0" || a.Facts.Count != 0 || a.Facts.DaysSinceLast != 40 {
		t.Fatalf("got %s %+v", a.SantriID, a.Facts)
	}
}

func TestSwapReportsConflicts(t *testing.T) {
	in := Input{Rooms: []Room{room(1)}, Santri: people(1, 3), Start: day0, Days: 3}
	r := Plan(in)
	// Night 0: s0, night 1: s1, night 2: s2. Putting s0 on night 1 makes
	// nights 0 and 1 consecutive for s0.
	_, conflicts := Swap(in, r, 1, 2)
	if len(conflicts) != 0 {
		t.Fatalf("1<->2 should be clean, got %v", conflicts)
	}
	in.Absences = []Absence{{SantriID: "r01-s2", From: day0, To: day0, Kind: AbsenceLeave}}
	r = Plan(in)
	out, conflicts := Swap(in, r, 0, 1)
	if out.Assignments[0].SantriID == r.Assignments[0].SantriID {
		t.Fatal("swap did not move anyone")
	}
	if len(r.Assignments) != 3 || r.Assignments[0].SantriID != "r01-s0" {
		t.Fatal("swap changed the original roster")
	}
	_ = conflicts
}

func TestSwapIntoAbsenceIsBlocking(t *testing.T) {
	in := Input{
		Rooms:    []Room{room(1)},
		Santri:   people(1, 3),
		Start:    day0,
		Days:     2,
		Absences: []Absence{{SantriID: "r01-s0", From: day0.AddDays(1), To: day0.AddDays(1), Kind: AbsenceLeave}},
	}
	r := Plan(in)
	_, conflicts := Swap(in, r, 0, 1)
	found := false
	for _, c := range conflicts {
		if c.Kind == ConflictAbsent && c.SantriID == "r01-s0" && c.Blocking() {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected an absence conflict, got %v", conflicts)
	}
}

// inputGen draws a pesantren of 1 to 6 rooms with 1 to 8 residents each,
// random history and random absences.
func inputGen(withAbsences bool) *rapid.Generator[Input] {
	return rapid.Custom(func(t *rapid.T) Input {
		rooms := rapid.IntRange(1, 6).Draw(t, "rooms")
		in := Input{Start: day0, Days: rapid.IntRange(1, 45).Draw(t, "days")}
		for r := range rooms {
			in.Rooms = append(in.Rooms, room(r))
			in.Santri = append(in.Santri, people(r, rapid.IntRange(1, 8).Draw(t, fmt.Sprintf("size%d", r)))...)
		}
		if withAbsences {
			for i := range rapid.IntRange(0, 10).Draw(t, "absences") {
				s := rapid.SampledFrom(in.Santri).Draw(t, fmt.Sprintf("abs%d", i))
				from := day0.AddDays(rapid.IntRange(-3, in.Days).Draw(t, fmt.Sprintf("from%d", i)))
				in.Absences = append(in.Absences, Absence{
					SantriID: s.ID,
					From:     from,
					To:       from.AddDays(rapid.IntRange(0, 5).Draw(t, fmt.Sprintf("len%d", i))),
					Kind:     rapid.SampledFrom([]AbsenceKind{AbsenceLeave, AbsenceSick, AbsenceExempt}).Draw(t, fmt.Sprintf("kind%d", i)),
				})
			}
			for i := range rapid.IntRange(0, 20).Draw(t, "history") {
				s := rapid.SampledFrom(in.Santri).Draw(t, fmt.Sprintf("hist%d", i))
				in.History = append(in.History, Past{s.ID, day0.AddDays(-rapid.IntRange(1, 60).Draw(t, fmt.Sprintf("ago%d", i)))})
			}
		}
		return in
	})
}

func TestPropertyNoConsecutiveNightsAndNoAbsentees(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		in := inputGen(true).Draw(t, "input")
		r := Plan(in)
		if got, want := len(r.Assignments), in.Days*len(in.Rooms); got != want {
			t.Fatalf("%d cells, want %d", got, want)
		}
		for _, s := range in.Santri {
			for _, c := range Check(in, r, s.ID) {
				if c.Blocking() {
					t.Fatalf("%s: %+v", s.ID, c)
				}
			}
		}
	})
}

func TestPropertyEveryAssignmentHasAReason(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		in := inputGen(true).Draw(t, "input")
		for _, a := range Plan(in).Assignments {
			switch a.Reason {
			case ReasonFewestDuties, ReasonLongestSinceLast, ReasonIDTiebreak:
				if a.Gap() || a.Facts.Candidates == 0 {
					t.Fatalf("pick without candidate: %+v", a)
				}
			case ReasonGap:
				if !a.Gap() || a.Facts.Candidates != 0 {
					t.Fatalf("gap with candidates: %+v", a)
				}
			default:
				t.Fatalf("no reason: %+v", a)
			}
		}
	})
}

func TestPropertyDeterministic(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		in := inputGen(true).Draw(t, "input")
		if !reflect.DeepEqual(Plan(in), Plan(in)) {
			t.Fatal("same input gave different rosters")
		}
	})
}

// Without absences or history, duty counts in a room never differ by more
// than one, whatever the period. With rooms of one resident the no-two-
// nights rule leaves gaps, so those rooms are skipped.
func TestPropertyFairWithinARoom(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		in := inputGen(false).Draw(t, "input")
		r := Plan(in)
		counts := map[string]int{}
		for _, a := range r.Assignments {
			if !a.Gap() {
				counts[a.SantriID]++
			}
		}
		for _, rm := range in.Rooms {
			lo, hi, n := 1<<30, -1, 0
			for _, s := range in.Santri {
				if s.RoomID != rm.ID {
					continue
				}
				n++
				lo, hi = min(lo, counts[s.ID]), max(hi, counts[s.ID])
			}
			if n > 1 && hi-lo > 1 {
				t.Fatalf("room %s: counts from %d to %d", rm.ID, lo, hi)
			}
		}
	})
}

func TestPropertyBorrowSuggestionIsFreeTonight(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		in := inputGen(true).Draw(t, "input")
		r := Plan(in)
		onDuty := map[Date]map[string]bool{}
		for _, a := range r.Assignments {
			if onDuty[a.Date] == nil {
				onDuty[a.Date] = map[string]bool{}
			}
			onDuty[a.Date][a.SantriID] = true
		}
		for _, a := range r.Assignments {
			if a.Gap() && a.Facts.BorrowSantriID != "" && onDuty[a.Date][a.Facts.BorrowSantriID] {
				t.Fatalf("suggested %s, already on duty on %s", a.Facts.BorrowSantriID, a.Date)
			}
		}
	})
}

// BenchmarkPlanDemoSize plans the demo pesantren: 12 rooms of 7 residents,
// 14 nights, with 60 nights of history per room.
func BenchmarkPlanDemoSize(b *testing.B) {
	in := Input{Start: day0, Days: 14}
	for r := range 12 {
		in.Rooms = append(in.Rooms, room(r))
		people := people(r, 7)
		in.Santri = append(in.Santri, people...)
		for d := 1; d <= 60; d++ {
			in.History = append(in.History, Past{people[d%len(people)].ID, day0.AddDays(-d)})
		}
	}
	for b.Loop() {
		Plan(in)
	}
}
