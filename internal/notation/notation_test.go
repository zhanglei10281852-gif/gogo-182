package notation

import (
	"strings"
	"testing"

	"bellcast/internal/row"
)

func TestParseChange(t *testing.T) {
	for _, text := range []string{"x", "X", "-"} {
		c, err := ParseChange(6, text)
		if err != nil {
			t.Fatalf("%q: %v", text, err)
		}
		if !c.IsCross() || len(c.Places()) != 0 || c.String() != "x" {
			t.Fatalf("%q gave %+v", text, c)
		}
	}
	c, err := ParseChange(6, "16")
	if err != nil {
		t.Fatalf("ParseChange: %v", err)
	}
	if c.String() != "16" || c.Stage() != 6 {
		t.Fatalf("16 on six gave %s on %d", c, c.Stage())
	}
	if !c.Makes(1) || !c.Makes(6) || c.Makes(3) {
		t.Fatalf("Makes is wrong for %s", c)
	}
	// The places come back in order however they were written.
	c, err = ParseChange(6, "61")
	if err != nil {
		t.Fatalf("ParseChange: %v", err)
	}
	if c.String() != "16" {
		t.Fatalf("61 came back as %s, want 16", c)
	}
	mine := c.Places()
	mine[0] = 9
	if c.Places()[0] != 1 {
		t.Fatalf("writing into the places changed the change")
	}
	// The extra symbols name the higher places.
	c, err = ParseChange(12, "1T")
	if err != nil {
		t.Fatalf("ParseChange: %v", err)
	}
	if c.String() != "1T" || !c.Makes(12) {
		t.Fatalf("1T on twelve gave %s", c)
	}
}

func TestChangeApply(t *testing.T) {
	rounds, err := row.Rounds(6)
	if err != nil {
		t.Fatalf("Rounds: %v", err)
	}
	cases := []struct {
		notation string
		from     string
		want     string
	}{
		{"x", "123456", "214365"},
		{"16", "123456", "132546"},
		{"12", "123456", "124365"},
		{"14", "123456", "132465"},
		{"1234", "123456", "123465"},
		{"56", "123456", "214356"},
	}
	for _, c := range cases {
		change, err := ParseChange(6, c.notation)
		if err != nil {
			t.Fatalf("%s: %v", c.notation, err)
		}
		from, err := row.Parse(c.from)
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		got, err := change.Apply(from)
		if err != nil {
			t.Fatalf("%s applied to %s: %v", c.notation, c.from, err)
		}
		if got.String() != c.want {
			t.Errorf("%s applied to %s gives %s, want %s", c.notation, c.from, got, c.want)
		}
	}
	// A cross twice over comes home.
	cross, err := ParseChange(6, "x")
	if err != nil {
		t.Fatalf("ParseChange: %v", err)
	}
	once, err := cross.Apply(rounds)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	twice, err := cross.Apply(once)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if !twice.IsRounds() {
		t.Fatalf("a cross twice over gives %s", twice)
	}
	// A change cannot be struck on the wrong number of bells.
	four, err := row.Rounds(4)
	if err != nil {
		t.Fatalf("Rounds: %v", err)
	}
	if _, err := cross.Apply(four); err == nil {
		t.Fatalf("a change on six was struck on four bells")
	}
}

// TestNewChangeRefusesChangesNobodyCanRing covers what makes a set of places a
// change. The bells not making places swap with each other, so they have to pair
// off: an odd number of them between one place and the next leaves one bell with
// nobody to swap with, and a set of places covering the whole row moves nothing at
// all.
func TestNewChangeRefusesChangesNobodyCanRing(t *testing.T) {
	cases := []struct {
		name     string
		stage    int
		notation string
		want     string
	}{
		{"one place on six", 6, "1", "leaves 5 bells"},
		{"a gap of one", 6, "13", "leaves 1 bells"},
		{"a gap of one at the back", 6, "1246", "leaves 1 bells"},
		{"a cross on five", 5, "x", "leaves 5 bells"},
		{"three places on four", 4, "134", "leaves 1 bells"},
		{"every place", 4, "1234", "so nothing moves"},
		{"a place off the end", 6, "17", "place 7 is not on 6 bells"},
		{"a place twice", 6, "116", "named twice"},
	}
	for _, c := range cases {
		_, err := ParseChange(c.stage, c.notation)
		if err == nil {
			t.Errorf("%s: %s on %d was accepted", c.name, c.notation, c.stage)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want it to mention %q", c.name, err, c.want)
		}
	}
	// The ones that can be rung are accepted.
	sound := []struct {
		stage    int
		notation string
	}{
		{6, "x"}, {6, "12"}, {6, "16"}, {6, "14"}, {6, "36"}, {6, "56"}, {6, "1234"},
		{5, "1"}, {5, "5"}, {5, "125"}, {5, "145"}, {5, "123"}, {5, "3"},
		{4, "x"}, {4, "12"}, {4, "14"}, {4, "34"},
		{8, "x"}, {8, "18"}, {8, "12"}, {8, "1234"}, {8, "78"},
	}
	for _, c := range sound {
		if _, err := ParseChange(c.stage, c.notation); err != nil {
			t.Errorf("%s on %d was refused: %v", c.notation, c.stage, err)
		}
	}
}

func TestParseNotationWritesTheShorthandOut(t *testing.T) {
	cases := []struct {
		name    string
		stage   int
		text    string
		want    string
		length  int
		leadEnd string
	}{
		{
			"Plain Bob Minimus", 4, "&-14-14,12",
			"x.14.x.14.x.14.x.12", 8, "12",
		},
		{
			"Plain Bob Doubles", 5, "&5.1.5.1.5,125",
			"5.1.5.1.5.1.5.1.5.125", 10, "125",
		},
		{
			"Plain Bob Minor", 6, "&-16-16-16,12",
			"x.16.x.16.x.16.x.16.x.16.x.12", 12, "12",
		},
		{
			"Grandsire Doubles", 5, "3,&1.5.1.5.1",
			"3.1.5.1.5.1.5.1.5.1", 10, "1",
		},
		{
			"written out in full", 4, "x.14.x.12",
			"x.14.x.12", 4, "12",
		},
		{
			"a palindrome of one change", 6, "&12,16",
			"12.16", 2, "16",
		},
	}
	for _, c := range cases {
		n, err := Parse(c.stage, c.text)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got := n.String(); got != c.want {
			t.Errorf("%s wrote out as %q, want %q", c.name, got, c.want)
		}
		if n.Len() != c.length {
			t.Errorf("%s has %d changes, want %d", c.name, n.Len(), c.length)
		}
		if got := n.Last().String(); got != c.leadEnd {
			t.Errorf("%s ends on %s, want %s", c.name, got, c.leadEnd)
		}
		if n.Stage() != c.stage || n.Source != c.text {
			t.Errorf("%s: stage=%d source=%q", c.name, n.Stage(), n.Source)
		}
		changes := n.Changes()
		if len(changes) != c.length {
			t.Errorf("%s handed out %d changes", c.name, len(changes))
		}
		first, err := n.At(1)
		if err != nil {
			t.Fatalf("%s: At: %v", c.name, err)
		}
		if first.String() != changes[0].String() {
			t.Errorf("%s: At(1) gives %s and the first change is %s", c.name, first, changes[0])
		}
		if _, err := n.At(0); err == nil {
			t.Errorf("%s: change 0 was accepted", c.name)
		}
		if _, err := n.At(c.length + 1); err == nil {
			t.Errorf("%s: change past the end was accepted", c.name)
		}
	}
}

func TestChangesHandedOutBelongToTheCaller(t *testing.T) {
	n, err := Parse(6, "&-16-16-16,12")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	changes := n.Changes()
	changes[0] = changes[len(changes)-1]
	if got := n.String(); !strings.HasPrefix(got, "x.16") {
		t.Fatalf("writing into the changes changed the notation: %s", got)
	}
}

func TestParseNotationRefusesWhatCannotBeRung(t *testing.T) {
	cases := []struct {
		name  string
		stage int
		text  string
		want  string
	}{
		{"nothing", 6, "  ", "no place notation"},
		{"an empty section", 6, "12,,16", "empty section"},
		{"a mistyped lead end", 6, "&-16-16-16,13", "leaves 1 bells"},
		{"a mistyped change in the body", 6, "&-16-13-16,12", "leaves 1 bells"},
		{"a cross on an odd stage", 5, "&5.x.5,125", "leaves 5 bells"},
		{"not a bell", 6, "&-16-1z,12", "is not a bell"},
		{"one change only", 6, "12", "comes to 1 change"},
	}
	for _, c := range cases {
		_, err := Parse(c.stage, c.text)
		if err == nil {
			t.Errorf("%s: %s on %d was accepted", c.name, c.text, c.stage)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want it to mention %q", c.name, err, c.want)
		}
	}
}
