package method

import (
	"strings"
	"testing"

	"bellcast/internal/notation"
	"bellcast/internal/row"
)

func plainBobMinimus(t *testing.T) *Method {
	t.Helper()
	m, err := New("plainbob4", "Plain Bob Minimus", 4, "&-14-14,12", map[byte]string{'b': "14"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return m
}

func plainBobMinor(t *testing.T) *Method {
	t.Helper()
	m, err := New("plainbob6", "Plain Bob Minor", 6, "&-16-16-16,12",
		map[byte]string{'b': "14", 's': "1234"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return m
}

func TestPlainBobMinimus(t *testing.T) {
	m := plainBobMinimus(t)
	if m.Stage() != 4 || m.LeadLength() != 8 {
		t.Fatalf("%d bells, lead of %d", m.Stage(), m.LeadLength())
	}
	if got := m.Notation().String(); got != "x.14.x.14.x.14.x.12" {
		t.Fatalf("notation writes out as %s", got)
	}
	if got := m.LeadEnd().String(); got != "12" {
		t.Fatalf("lead end is %s", got)
	}
	rows, err := m.PlainCourse()
	if err != nil {
		t.Fatalf("PlainCourse: %v", err)
	}
	if len(rows) != 24 {
		t.Fatalf("the plain course is %d rows, want 24", len(rows))
	}
	want := []string{
		"2143", "2413", "4231", "4321", "3412", "3142", "1324", "1342",
		"3124", "3214", "2341", "2431", "4213", "4123", "1432", "1423",
		"4132", "4312", "3421", "3241", "2314", "2134", "1243", "1234",
	}
	for at, text := range want {
		if got := rows[at].String(); got != text {
			t.Fatalf("row %d is %s, want %s", at+1, got, text)
		}
	}
	heads, err := m.LeadHeads()
	if err != nil {
		t.Fatalf("LeadHeads: %v", err)
	}
	var texts []string
	for _, head := range heads {
		texts = append(texts, head.String())
	}
	if got, want := strings.Join(texts, ","), "1234,1342,1423"; got != want {
		t.Fatalf("lead heads are %q, want %q", got, want)
	}
}

func TestPlainCourseLengths(t *testing.T) {
	cases := []struct {
		name     string
		stage    int
		notation string
		lead     int
		leads    int
	}{
		{"Plain Bob Minimus", 4, "&-14-14,12", 8, 3},
		{"Plain Bob Doubles", 5, "&5.1.5.1.5,125", 10, 4},
		{"Plain Bob Minor", 6, "&-16-16-16,12", 12, 5},
		{"Plain Bob Major", 8, "&-18-18-18-18,12", 16, 7},
		{"Grandsire Doubles", 5, "3,&1.5.1.5.1", 10, 3},
		{"Cambridge Surprise Minor", 6, "&-36-14-12-36-14-56,12", 24, 5},
		{"Original Minimus", 4, "-.14", 2, 4},
	}
	for _, c := range cases {
		m, err := New(c.name, c.name, c.stage, c.notation, nil)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if m.LeadLength() != c.lead {
			t.Errorf("%s has a lead of %d rows, want %d", c.name, m.LeadLength(), c.lead)
		}
		rows, err := m.PlainCourse()
		if err != nil {
			t.Fatalf("%s: PlainCourse: %v", c.name, err)
		}
		if len(rows) != c.lead*c.leads {
			t.Errorf("%s has a course of %d rows, want %d", c.name, len(rows), c.lead*c.leads)
		}
		if !rows[len(rows)-1].IsRounds() {
			t.Errorf("%s does not come round; it ends on %s", c.name, rows[len(rows)-1])
		}
		heads, err := m.LeadHeads()
		if err != nil {
			t.Fatalf("%s: LeadHeads: %v", c.name, err)
		}
		if len(heads) != c.leads {
			t.Errorf("%s has %d leads, want %d", c.name, len(heads), c.leads)
		}
		if !heads[0].IsRounds() {
			t.Errorf("%s does not start from rounds", c.name)
		}
	}
}

// TestPathIsThePlaceTheBellStrikesIn covers a bell's line. A line is what a
// ringer follows: for each row, the place that one bell is in. It is not the bell
// that is in one place, which reads alike because both come out as numbers between
// one and the stage, and is a different thing entirely.
func TestPathIsThePlaceTheBellStrikesIn(t *testing.T) {
	m := plainBobMinimus(t)
	rounds, err := row.Rounds(4)
	if err != nil {
		t.Fatalf("Rounds: %v", err)
	}
	rung, err := m.PlainLead(rounds)
	if err != nil {
		t.Fatalf("PlainLead: %v", err)
	}
	// The treble hunts plainly out to the back and home again.
	if got, want := m.Path(1, rung), PlainHunt(4); !sameInts(got, want) {
		t.Fatalf("the treble's line is %v, want plain hunt %v", got, want)
	}
	// Every bell's place in every row agrees with the row read the other way about.
	for _, held := range rung {
		for bell := row.Bell(1); int(bell) <= 4; bell++ {
			place := held.PlaceOf(bell)
			if held.At(place) != bell {
				t.Fatalf("%s: the %s is in place %d and place %d holds the %s",
					held, bell, place, place, held.At(place))
			}
		}
	}
	for bell := row.Bell(1); int(bell) <= 4; bell++ {
		path := m.Path(bell, rung)
		if len(path) != len(rung) {
			t.Fatalf("the %s has a line of %d for %d rows", bell, len(path), len(rung))
		}
		for at, place := range path {
			if rung[at].PlaceOf(bell) != place {
				t.Fatalf("the %s is said to be in place %d of %s", bell, place, rung[at])
			}
			if place < 1 || place > 4 {
				t.Fatalf("the %s is said to be in place %d", bell, place)
			}
		}
		// A bell passes through every place of the row over a whole course, and it
		// moves at most one place from one row to the next or stays put.
		for at := 1; at < len(path); at++ {
			if step := path[at] - path[at-1]; step < -1 || step > 1 {
				t.Fatalf("the %s jumps from place %d to place %d", bell, path[at-1], path[at])
			}
		}
	}
	// The four lines together account for every place in every row exactly once.
	for at := range rung {
		seen := map[int]bool{}
		for bell := row.Bell(1); int(bell) <= 4; bell++ {
			place := m.Path(bell, rung)[at]
			if seen[place] {
				t.Fatalf("row %d has two bells in place %d", at+1, place)
			}
			seen[place] = true
		}
	}
}

func TestHuntBells(t *testing.T) {
	minor := plainBobMinor(t)
	hunt, err := minor.HuntBells()
	if err != nil {
		t.Fatalf("HuntBells: %v", err)
	}
	if len(hunt) != 1 || hunt[0] != 1 {
		t.Fatalf("Plain Bob Minor hunts %v, want the treble alone", hunt)
	}
	grandsire, err := New("grandsire5", "Grandsire Doubles", 5, "3,&1.5.1.5.1", nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	hunt, err = grandsire.HuntBells()
	if err != nil {
		t.Fatalf("HuntBells: %v", err)
	}
	if len(hunt) != 1 || hunt[0] != 1 {
		t.Fatalf("Grandsire Doubles hunts %v", hunt)
	}
	// A method whose lead is not twice the stage has no plain hunting bell to find.
	original, err := New("original4", "Original Minimus", 4, "-.14", nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	hunt, err = original.HuntBells()
	if err != nil {
		t.Fatalf("HuntBells: %v", err)
	}
	if len(hunt) != 0 {
		t.Fatalf("Original Minimus hunts %v, want none found in one lead", hunt)
	}
}

func TestPlainHunt(t *testing.T) {
	if got, want := PlainHunt(4), []int{2, 3, 4, 4, 3, 2, 1, 1}; !sameInts(got, want) {
		t.Fatalf("PlainHunt(4)=%v, want %v", got, want)
	}
	if got := PlainHunt(6); len(got) != 12 || got[0] != 2 || got[5] != 6 || got[11] != 1 {
		t.Fatalf("PlainHunt(6)=%v", got)
	}
}

func TestCalls(t *testing.T) {
	m := plainBobMinor(t)
	if !m.HasCalls() {
		t.Fatalf("Plain Bob Minor carries a bob and a single")
	}
	bob := m.Call('b')
	if bob == nil || bob.Name != "bob" || bob.Change.String() != "14" {
		t.Fatalf("the bob is %+v", bob)
	}
	if m.Call('B') == nil {
		t.Fatalf("a call should be found under either case")
	}
	single := m.Call('s')
	if single == nil || single.Change.String() != "1234" {
		t.Fatalf("the single is %+v", single)
	}
	if got := m.CallSymbols(); got != "b, s" {
		t.Fatalf("the calls are written %q", got)
	}
	if got := len(m.Calls()); got != 2 {
		t.Fatalf("%d calls", got)
	}
	if !strings.Contains(bob.String(), "bob (b) 14") {
		t.Fatalf("the bob reads %q", bob.String())
	}

	// A method may carry none at all, which is the ordinary case for a principle.
	original, err := New("original4", "Original Minimus", 4, "-.14", nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if original.HasCalls() || len(original.Calls()) != 0 {
		t.Fatalf("Original Minimus should carry no call")
	}
	if got := original.CallSymbols(); got != "(none)" {
		t.Fatalf("the calls are written %q", got)
	}
	if !strings.Contains(original.Summary(), "carries no standard call") {
		t.Fatalf("the summary does not say so:\n%s", original.Summary())
	}
}

func TestRungWithACall(t *testing.T) {
	m := plainBobMinor(t)
	rounds, err := row.Rounds(6)
	if err != nil {
		t.Fatalf("Rounds: %v", err)
	}
	plain, err := m.PlainLead(rounds)
	if err != nil {
		t.Fatalf("PlainLead: %v", err)
	}
	bobbed, err := m.Rung(rounds, m.Call('b').Change)
	if err != nil {
		t.Fatalf("Rung: %v", err)
	}
	if len(plain) != len(bobbed) {
		t.Fatalf("a bob changed the length of the lead: %d against %d", len(plain), len(bobbed))
	}
	// A call changes only the last row of the lead, because it replaces only the
	// change at the end of it.
	for at := 0; at < len(plain)-1; at++ {
		if !plain[at].Equal(bobbed[at]) {
			t.Fatalf("row %d differs: %s plain against %s bobbed", at+1, plain[at], bobbed[at])
		}
	}
	if plain[len(plain)-1].Equal(bobbed[len(bobbed)-1]) {
		t.Fatalf("a bob left the lead head where the plain lead did")
	}
	if got, want := plain[len(plain)-1].String(), "135264"; got != want {
		t.Fatalf("the plain lead head is %s, want %s", got, want)
	}
	if got, want := bobbed[len(bobbed)-1].String(), "123564"; got != want {
		t.Fatalf("the bobbed lead head is %s, want %s", got, want)
	}
	// Ringing with a change on the wrong number of bells is refused.
	four, err := notation.ParseChange(4, "12")
	if err != nil {
		t.Fatalf("ParseChange: %v", err)
	}
	if _, err := m.Rung(rounds, four); err == nil {
		t.Fatalf("a change on four bells was rung on six")
	}
	fourRounds, err := row.Rounds(4)
	if err != nil {
		t.Fatalf("Rounds: %v", err)
	}
	if _, err := m.Rung(fourRounds, m.LeadEnd()); err == nil {
		t.Fatalf("a six bell method was rung from a four bell row")
	}
}

func TestNewRefusesWhatCannotBeRung(t *testing.T) {
	if _, err := New("bad", "bad", 6, "&-16-16-16,13", nil); err == nil ||
		!strings.Contains(err.Error(), "leaves 1 bells") {
		t.Fatalf("a mistyped lead end gave %v", err)
	}
	if _, err := New("bad", "bad", 6, "&-16-16-16,12", map[byte]string{'b': "13"}); err == nil ||
		!strings.Contains(err.Error(), "the call b") {
		t.Fatalf("a mistyped call gave %v", err)
	}
	if _, err := New("bad", "bad", 6, "  ", nil); err == nil {
		t.Fatalf("an empty notation was accepted")
	}
}

func TestSummary(t *testing.T) {
	m := plainBobMinor(t)
	summary := m.Summary()
	for _, want := range []string{
		"method    Plain Bob Minor",
		"stage     6 bells",
		"notation  &-16-16-16,12",
		"written   x.16.x.16.x.16.x.16.x.16.x.12",
		"lead      12 rows",
		"lead end  12",
		"call      bob (b) 14",
		"call      single (s) 1234",
	} {
		if !strings.Contains(summary, want) {
			t.Fatalf("the summary says nothing about %q:\n%s", want, summary)
		}
	}
}
