package duty

import "slices"

// ConflictKind is a rule a manual change would break.
type ConflictKind string

const (
	ConflictConsecutive  ConflictKind = "consecutive_nights" // dua malam berturut-turut
	ConflictTwiceTonight ConflictKind = "twice_same_night"   // dua kamar di malam yang sama
	ConflictAbsent       ConflictKind = "absent"             // izin, sakit, atau dibebaskan
	ConflictOtherRoom    ConflictKind = "other_room"         // bukan penghuni kamar itu
)

// Conflict explains why a swap is risky. OtherRoom is a warning; the rest
// block publishing.
type Conflict struct {
	Kind     ConflictKind
	SantriID string
	Date     Date
	Absence  AbsenceKind
}

// Blocking reports whether the conflict must be resolved before publishing.
func (c Conflict) Blocking() bool { return c.Kind != ConflictOtherRoom }

// Swap exchanges the santri of two cells and returns the new roster with
// every conflict the result has for the two people moved. The original
// roster is left as it was.
func Swap(in Input, r Roster, i, j int) (Roster, []Conflict) {
	out := Roster{Assignments: slices.Clone(r.Assignments)}
	a, b := &out.Assignments[i], &out.Assignments[j]
	a.SantriID, b.SantriID = b.SantriID, a.SantriID
	var conflicts []Conflict
	for _, cell := range []Assignment{*a, *b} {
		if cell.SantriID != "" {
			conflicts = append(conflicts, Check(in, out, cell.SantriID)...)
		}
	}
	return out, dedupe(conflicts)
}

// Check lists the conflicts of one santri across the roster, the history
// before it, and the absences.
func Check(in Input, r Roster, santriID string) []Conflict {
	room := ""
	for _, s := range in.Santri {
		if s.ID == santriID {
			room = s.RoomID
		}
	}
	var nights []Date
	for _, p := range in.History {
		if p.SantriID == santriID && p.Date.Before(in.Start) {
			nights = append(nights, p.Date)
		}
	}
	var out []Conflict
	perNight := map[Date]int{}
	for _, a := range r.Assignments {
		if a.SantriID != santriID {
			continue
		}
		nights = append(nights, a.Date)
		perNight[a.Date]++
		if perNight[a.Date] == 2 {
			out = append(out, Conflict{Kind: ConflictTwiceTonight, SantriID: santriID, Date: a.Date})
		}
		for _, ab := range in.Absences {
			if ab.SantriID == santriID && !a.Date.Before(ab.From) && !ab.To.Before(a.Date) {
				out = append(out, Conflict{Kind: ConflictAbsent, SantriID: santriID, Date: a.Date, Absence: ab.Kind})
			}
		}
		if a.RoomID != room {
			out = append(out, Conflict{Kind: ConflictOtherRoom, SantriID: santriID, Date: a.Date})
		}
	}
	slices.SortFunc(nights, func(x, y Date) int { return x.Sub(y) })
	for k := 1; k < len(nights); k++ {
		if nights[k].Sub(nights[k-1]) == 1 && !nights[k].Before(in.Start) {
			out = append(out, Conflict{Kind: ConflictConsecutive, SantriID: santriID, Date: nights[k]})
		}
	}
	return out
}

func dedupe(cs []Conflict) []Conflict {
	seen := map[Conflict]bool{}
	out := cs[:0]
	for _, c := range cs {
		if !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	return out
}

// Fairness is one santri's duty count over a period, for the fairness chart.
type Fairness struct {
	SantriID string
	RoomID   string
	Count    int
}

// Tally counts duties per santri in the roster plus history on or after
// from. Every resident appears, including those with zero nights.
func Tally(in Input, r Roster, from Date) []Fairness {
	counts := map[string]int{}
	for _, p := range in.History {
		if !p.Date.Before(from) && p.Date.Before(in.Start) {
			counts[p.SantriID]++
		}
	}
	for _, a := range r.Assignments {
		if a.SantriID != "" && !a.Date.Before(from) {
			counts[a.SantriID]++
		}
	}
	out := make([]Fairness, 0, len(in.Santri))
	for _, s := range in.Santri {
		out = append(out, Fairness{SantriID: s.ID, RoomID: s.RoomID, Count: counts[s.ID]})
	}
	return out
}
