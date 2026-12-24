// Package seed builds the fixed demo data. The same seed always gives the
// same pesantren, so screenshots and the landing numbers never drift.
package seed

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/altovesper/santrilink/internal/duty"
)

// WIB is the demo pesantren's zone.
var WIB = time.FixedZone("WIB", 7*3600)

// Now is the locked demo clock: Selasa, 22 Des 2026, 20.15 WIB, after isya,
// when tonight's duty and the late list matter most.
var Now = time.Date(2026, 12, 22, 20, 15, 0, 0, WIB)

// Today is the demo date.
var Today = duty.DateOf(Now)

const (
	Slug = "pcn"
	Name = "Pondok Pesantren Darul Khatam"
)

type User struct {
	Key, Name, Login, Role, Phone string
}

type Room struct {
	Key, Name, Building string
	Capacity            int
	Musyrif             string // user key
}

type Santri struct {
	Key, NIS, Name, NameArabic, Class string
	Birth                             time.Time
	Room                              string
	Guardian                          string // user key
	Relation                          string
}

type LeaveType struct {
	Code, Name          string
	MaxHours, Levels    int
	AutoApproveMaxHours int
}

type Condition struct {
	Santri   string
	Kind     string // sick, exempt
	From, To duty.Date
	Note     string
}

// Leave is a request with its whole story; the loader replays it through
// the leave state machine so events and passes are consistent.
type Leave struct {
	Key, Santri, Type, Destination, Reason, Pickup string
	SubmittedBy                                    string // user key
	Created, Depart, Due                           time.Time
	Steps                                          []Step
}

// Step is one event after submission.
type Step struct {
	Kind string // approve, reject, cancel, scan_out, scan_in
	By   string // user key
	At   time.Time
	Note string
}

type Data struct {
	Users      []User
	Rooms      []Room
	Santri     []Santri
	LeaveTypes []LeaveType
	Conditions []Condition
	Leaves     []Leave
	// Published duty nights for the 60 days before today.
	History []duty.Past
}

var roomNames = []string{
	"Al-Fatih", "Abu Bakar", "Umar", "Utsman", "Ali", "Hamzah",
	"Bilal", "Khalid", "Salman", "Zaid", "Mush'ab", "Anas",
	"Ammar", "Sa'ad", "Thalhah", "Zubair", "Ubay", "Muadz", "Jabir", "Usamah",
}

var firstNames = []string{
	"Ahmad", "Muhammad", "Rizki", "Fadil", "Hafiz", "Ilham", "Fauzan", "Naufal",
	"Arif", "Bagas", "Dimas", "Rafi", "Zaki", "Hilmi", "Faris", "Yusuf",
	"Ikhsan", "Habib", "Azka", "Daffa", "Rayhan", "Alif", "Ghani", "Syauqi",
	"Rasyid", "Kamal", "Luthfi", "Nabil", "Raihan", "Fikri", "Wildan", "Haikal",
}

var lastNames = []string{
	"Pratama", "Ramadhan", "Hidayat", "Maulana", "Firmansyah", "Nugroho", "Saputra",
	"Kurniawan", "Hakim", "Syahputra", "Fadhillah", "Wibowo", "Setiawan", "Hanafi",
	"Rahman", "Akbar", "Habibi", "Zulkarnain", "Iskandar", "Munawar",
}

var arabic = map[string]string{
	"Ahmad": "أحمد", "Muhammad": "محمد", "Yusuf": "يوسف", "Habib": "حبيب",
	"Kamal": "كمال", "Nabil": "نبيل", "Rasyid": "رشيد", "Faris": "فارس",
}

var guardianFirst = []string{
	"Aminah", "Siti", "Nur", "Fatimah", "Khadijah", "Halimah", "Maryam", "Zainab",
	"Ruqayyah", "Salamah", "Hasanah", "Rohmah",
}

var guardianMale = []string{
	"Abdul Karim", "Sulaiman", "Mahmud", "Hasan", "Ridwan", "Syarif", "Ismail", "Bakri",
	"Jamaluddin", "Nasrullah", "Ilyas", "Ma'ruf",
}

var classes = []string{"1 Tsanawiyah", "2 Tsanawiyah", "3 Tsanawiyah", "1 Aliyah", "2 Aliyah", "3 Aliyah"}

// Build returns the demo data for rooms rooms (12 by default, 20 also used).
func Build(rooms int) Data {
	rng := rand.New(rand.NewPCG(20261222, uint64(rooms)))
	d := Data{}

	d.Users = append(d.Users,
		User{"pengasuh", "KH. Abdullah Faqih", "pengasuh", "pengasuh", ""},
		User{"fauzan", "Ustadz Fauzan Hakim", "fauzan", "pengurus", ""},
		User{"ujang", "Kang Ujang Suryana", "ujang", "petugas_gerbang", ""},
	)
	musyrifNames := []string{
		"Ustadz Hamid", "Ustadz Zainal", "Ustadz Ridho", "Ustadz Fikri",
		"Ustadz Amin", "Ustadz Syukri", "Ustadz Lukman", "Ustadz Habibullah",
	}
	for i, n := range musyrifNames {
		d.Users = append(d.Users, User{fmt.Sprintf("musyrif%d", i+1), n, fmt.Sprintf("musyrif%d", i+1), "musyrif", ""})
	}

	used := map[string]bool{}
	name := func() string {
		for {
			n := firstNames[rng.IntN(len(firstNames))] + " " + lastNames[rng.IntN(len(lastNames))]
			if !used[n] {
				used[n] = true
				return n
			}
		}
	}

	nis := 2401
	for r := range rooms {
		building := "Asrama Barat"
		if r%2 == 1 {
			building = "Asrama Timur"
		}
		room := Room{
			Key:      fmt.Sprintf("room%02d", r+1),
			Name:     "Kamar " + roomNames[r%len(roomNames)],
			Building: building,
			Capacity: 8,
			Musyrif:  fmt.Sprintf("musyrif%d", r%len(musyrifNames)+1),
		}
		d.Rooms = append(d.Rooms, room)
		size := 6 + rng.IntN(3)
		for range size {
			n := name()
			first := n[:indexSpace(n)]
			s := Santri{
				Key:        fmt.Sprintf("s%d", nis),
				NIS:        fmt.Sprintf("24.%04d", nis),
				Name:       n,
				NameArabic: arabic[first],
				Class:      classes[rng.IntN(len(classes))],
				Birth:      time.Date(2009+rng.IntN(5), time.Month(1+rng.IntN(12)), 1+rng.IntN(28), 0, 0, 0, 0, time.UTC),
				Room:       room.Key,
			}
			nis++
			g := User{Key: "wali-" + s.Key, Role: "wali", Login: "wali" + s.NIS[3:]}
			if rng.IntN(3) == 0 {
				g.Name = "Bapak " + guardianMale[rng.IntN(len(guardianMale))]
				s.Relation = "ayah"
			} else {
				g.Name = "Ibu " + guardianFirst[rng.IntN(len(guardianFirst))]
				s.Relation = "ibu"
			}
			s.Guardian = g.Key
			d.Users = append(d.Users, g)
			d.Santri = append(d.Santri, s)
		}
	}

	// Persona: Ibu Aminah is the wali of the first santri in Kamar Al-Fatih.
	ahmad := &d.Santri[0]
	used[ahmad.Name] = false
	ahmad.Name, ahmad.NameArabic, ahmad.Class = "Ahmad Fauzi", "أحمد فوزي", "2 Tsanawiyah"
	ahmad.Relation = "ibu"
	for i := range d.Users {
		if d.Users[i].Key == ahmad.Guardian {
			d.Users[i].Name, d.Users[i].Login = "Ibu Aminah", "aminah"
		}
	}

	d.LeaveTypes = []LeaveType{
		{"pulang", "Pulang", 72, 2, 0},
		{"berobat", "Berobat", 6, 1, 4},
		{"keluarga", "Keperluan keluarga", 24, 2, 0},
		{"kegiatan", "Kegiatan luar", 12, 1, 0},
	}

	d.History = history(d, rng)
	d.Conditions = conditions(d)
	d.Leaves = leaves(d, rng)
	return d
}

func indexSpace(s string) int {
	for i, c := range s {
		if c == ' ' {
			return i
		}
	}
	return len(s)
}

// history replays the engine over the 60 days before today, so past nights
// follow the same rules the screen explains.
func history(d Data, rng *rand.Rand) []duty.Past {
	in := duty.Input{Start: Today.AddDays(-60), Days: 60}
	for _, r := range d.Rooms {
		in.Rooms = append(in.Rooms, duty.Room{ID: r.Key, Name: r.Name})
	}
	for _, s := range d.Santri {
		in.Santri = append(in.Santri, duty.Santri{ID: s.Key, Name: s.Name, RoomID: s.Room})
	}
	// Scattered past absences make the counts uneven, as in real life.
	for i := range 40 {
		s := d.Santri[rng.IntN(len(d.Santri))]
		from := in.Start.AddDays(rng.IntN(58))
		in.Absences = append(in.Absences, duty.Absence{
			SantriID: s.Key, From: from, To: from.AddDays(1 + rng.IntN(4)),
			Kind: []duty.AbsenceKind{duty.AbsenceLeave, duty.AbsenceSick}[i%2],
		})
	}
	var out []duty.Past
	for _, a := range duty.Plan(in).Assignments {
		if !a.Gap() {
			out = append(out, duty.Past{SantriID: a.SantriID, Date: a.Date})
		}
	}
	return out
}

func conditions(d Data) []Condition {
	pick := func(room, idx int) string {
		var keys []string
		for _, s := range d.Santri {
			if s.Room == d.Rooms[room].Key {
				keys = append(keys, s.Key)
			}
		}
		return keys[idx%len(keys)]
	}
	return []Condition{
		{pick(0, 3), "sick", Today.AddDays(-1), Today.AddDays(1), "Demam, istirahat di kamar"},
		{pick(4, 2), "sick", Today, Today.AddDays(2), "Cacar air, dipisah di UKS"},
		{pick(6, 1), "exempt", Today.AddDays(-20), Today.AddDays(30), "Persiapan musabaqah tilawah"},
	}
}

func at(day duty.Date, h, m int) time.Time {
	return time.Date(day.Year, day.Month, day.Day, h, m, 0, 0, WIB)
}

func leaves(d Data, rng *rand.Rand) []Leave {
	musyrifOf := map[string]string{}
	for _, r := range d.Rooms {
		musyrifOf[r.Key] = r.Musyrif
	}
	var out []Leave
	add := func(s Santri, typ string, depart, due time.Time, dest, reason, pickup string, steps ...Step) {
		out = append(out, Leave{
			Key: fmt.Sprintf("leave%03d", len(out)+1), Santri: s.Key, Type: typ,
			Destination: dest, Reason: reason, Pickup: pickup, SubmittedBy: s.Guardian,
			Created: depart.Add(-time.Duration(20+rng.IntN(30)) * time.Hour),
			Depart:  depart, Due: due, Steps: steps,
		})
	}
	ap := func(by string, at time.Time) Step { return Step{Kind: "approve", By: by, At: at} }
	out1 := func(at time.Time) Step { return Step{Kind: "scan_out", By: "ujang", At: at} }
	in1 := func(at time.Time) Step { return Step{Kind: "scan_in", By: "ujang", At: at} }

	dests := []string{"Rumah, Tasikmalaya", "Rumah, Garut", "Klinik Pratama, Ciamis", "Rumah, Bandung", "Rumah, Cirebon", "Rumah, Kuningan", "RSUD, Banjar", "Rumah, Sumedang"}
	pickups := []string{"Ayah", "Ibu", "Paman", "Kakak", "Ayah dan ibu"}

	// Past month: finished leaves, a few late.
	for i := range 26 {
		s := d.Santri[(i*7+3)%len(d.Santri)]
		day := Today.AddDays(-28 + i)
		typ := []string{"pulang", "berobat", "keluarga", "kegiatan"}[i%4]
		dur := map[string]int{"pulang": 48, "berobat": 4, "keluarga": 20, "kegiatan": 8}[typ]
		depart := at(day, 8+i%5, 0)
		due := depart.Add(time.Duration(dur) * time.Hour)
		back := due.Add(-time.Duration(30+rng.IntN(90)) * time.Minute)
		if i%6 == 2 {
			back = due.Add(time.Duration(35+rng.IntN(120)) * time.Minute)
		}
		// Berobat up to 4 hours is approved by rule, with no one to ask.
		var steps []Step
		if typ != "berobat" {
			steps = append(steps, ap(musyrifOf[s.Room], depart.Add(-18*time.Hour)))
		}
		if typ == "pulang" || typ == "keluarga" {
			steps = append(steps, ap("pengasuh", depart.Add(-15*time.Hour)))
		}
		steps = append(steps, out1(depart.Add(5*time.Minute)), in1(back))
		add(s, typ, depart, due, dests[i%len(dests)], reasonFor(typ, i), pickups[i%len(pickups)], steps...)
	}
	// A couple rejected and cancelled for the history list.
	add(d.Santri[11], "kegiatan", at(Today.AddDays(-9), 9, 0), at(Today.AddDays(-9), 21, 0), "Lapangan Merdeka, Ciamis", "Menonton pertandingan sepak bola", "Teman",
		Step{Kind: "reject", By: musyrifOf[d.Santri[11].Room], At: at(Today.AddDays(-10), 16, 0), Note: "Bertepatan dengan ujian tahfiz"})
	add(d.Santri[19], "keluarga", at(Today.AddDays(-5), 7, 0), at(Today.AddDays(-4), 17, 0), "Rumah, Garut", "Acara keluarga", "Ayah",
		Step{Kind: "cancel", By: d.Santri[19].Guardian, At: at(Today.AddDays(-6), 10, 0)})

	// Now: out and late (these make the dashboard).
	late := []int{5, 23, 41}
	for n, idx := range late {
		s := d.Santri[idx%len(d.Santri)]
		depart := at(Today, 7+n, 30)
		due := at(Today, 17+n, 0)
		add(s, "keluarga", depart, due, dests[(idx+2)%len(dests)], reasonFor("keluarga", idx), pickups[idx%len(pickups)],
			ap(musyrifOf[s.Room], depart.Add(-20*time.Hour)), ap("pengasuh", depart.Add(-17*time.Hour)), out1(depart.Add(4*time.Minute)))
	}
	// Out, still on time (due tomorrow or later).
	for n, idx := range []int{9, 30, 48, 57, 66} {
		s := d.Santri[idx%len(d.Santri)]
		depart := at(Today.AddDays(-n%2), 8+n, 15)
		due := at(Today.AddDays(1+n%2), 16, 0)
		add(s, "pulang", depart, due, dests[idx%len(dests)], reasonFor("pulang", idx), pickups[n%len(pickups)],
			ap(musyrifOf[s.Room], depart.Add(-22*time.Hour)), ap("pengasuh", depart.Add(-19*time.Hour)), out1(depart.Add(6*time.Minute)))
	}
	// Ahmad: approved, leaving tomorrow morning, QR ready for the wali PWA.
	ahmad := d.Santri[0]
	add(ahmad, "pulang", at(Today.AddDays(1), 13, 0), at(Today.AddDays(3), 17, 0), "Rumah, Tasikmalaya", "Pulang menghadiri pernikahan kakak", "Ibu Aminah",
		ap(musyrifOf[ahmad.Room], at(Today, 9, 12)), ap("pengasuh", at(Today, 10, 40)))
	// Waiting: level 1, level 2.
	for n, idx := range []int{14, 27, 36, 52, 61} {
		s := d.Santri[idx%len(d.Santri)]
		typ := []string{"pulang", "keluarga", "kegiatan", "pulang", "keluarga"}[n]
		depart := at(Today.AddDays(2+n), 8, 0)
		due := depart.Add(time.Duration(map[string]int{"pulang": 52, "keluarga": 22, "kegiatan": 9}[typ]) * time.Hour)
		var steps []Step
		if n%2 == 1 {
			steps = append(steps, ap(musyrifOf[s.Room], at(Today, 11+n, 5)))
		}
		add(s, typ, depart, due, dests[(idx+1)%len(dests)], reasonFor(typ, idx), pickups[idx%len(pickups)], steps...)
	}
	slices.SortStableFunc(out, func(a, b Leave) int { return a.Created.Compare(b.Created) })
	for i := range out {
		out[i].Key = fmt.Sprintf("leave%03d", i+1)
	}
	return out
}

func reasonFor(typ string, i int) string {
	r := map[string][]string{
		"pulang":   {"Libur akhir semester", "Menghadiri pernikahan saudara", "Kakek sakit, keluarga berkumpul", "Pulang terjadwal bulanan"},
		"berobat":  {"Kontrol gigi", "Periksa mata", "Kontrol pascaoperasi usus buntu", "Cek alergi"},
		"keluarga": {"Akikah adik", "Mengurus KTP dan KK", "Takziah ke rumah paman", "Wisuda kakak"},
		"kegiatan": {"Lomba pidato bahasa Arab", "Olimpiade matematika kabupaten", "Kunjungan perpustakaan daerah", "Latihan pramuka gabungan"},
	}[typ]
	return r[i%len(r)]
}
