package touch

import (
	"strings"
	"testing"

	"bellcast/internal/library"
	"bellcast/internal/method"
)

func load(t *testing.T, name string) *method.Method {
	t.Helper()
	m, err := library.Load(name)
	if err != nil {
		t.Fatalf("load %s: %v", name, err)
	}
	return m
}

func TestPlainCourseAsATouch(t *testing.T) {
	cases := map[string]struct {
		length int
		leads  int
	}{
		"plainbob4":  {24, 3},
		"plainbob5":  {40, 4},
		"plainbob6":  {60, 5},
		"plainbob8":  {112, 7},
		"grandsire5": {30, 3},
		"cambridge6": {120, 5},
		"original4":  {8, 4},
	}
	for name, want := range cases {
		m := load(t, name)
		held, err := PlainCourse(m)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if held.Length() != want.length || held.Leads() != want.leads {
			t.Errorf("%s is %d rows in %d leads, want %d in %d",
				name, held.Length(), held.Leads(), want.length, want.leads)
		}
		if !held.ComesRound() {
			t.Errorf("%s does not come round; it finishes on %s", name, held.Last())
		}
		if held.Called != strings.Repeat("p", want.leads) {
			t.Errorf("%s was called %q", name, held.Called)
		}
		for at := 1; at <= held.Leads(); at++ {
			lead, err := held.LeadAt(at)
			if err != nil {
				t.Fatalf("%s: LeadAt(%d): %v", name, at, err)
			}
			if lead.Name != "plain" || lead.Number != at {
				t.Errorf("%s lead %d is %+v", name, at, lead)
			}
			if len(lead.Rows) != m.LeadLength() {
				t.Errorf("%s lead %d has %d rows", name, at, len(lead.Rows))
			}
		}
		if _, err := held.LeadAt(0); err == nil {
			t.Errorf("%s: lead 0 was accepted", name)
		}
		if _, err := held.LeadAt(want.leads + 1); err == nil {
			t.Errorf("%s: a lead past the end was accepted", name)
		}
	}
}

func TestRowsBelongToTheCaller(t *testing.T) {
	held, err := PlainCourse(load(t, "plainbob4"))
	if err != nil {
		t.Fatalf("PlainCourse: %v", err)
	}
	rows := held.Rows()
	if len(rows) != 24 {
		t.Fatalf("%d rows", len(rows))
	}
	rows[0] = rows[23]
	again := held.Rows()
	if again[0].Equal(again[23]) {
		t.Fatalf("writing into the rows changed the touch")
	}
	if got, want := again[0].String(), "2143"; got != want {
		t.Fatalf("the first row is %s, want %s", got, want)
	}
}

func TestATouchWithBobsInIt(t *testing.T) {
	m := load(t, "plainbob6")
	held, err := Build(m, "bbb")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if held.Length() != 36 || held.Leads() != 3 {
		t.Fatalf("%d rows in %d leads, want 36 in 3", held.Length(), held.Leads())
	}
	if !held.ComesRound() {
		t.Fatalf("three bobs of Plain Bob Minor come round; this finished on %s", held.Last())
	}
	var heads []string
	for at := 1; at <= 3; at++ {
		lead, err := held.LeadAt(at)
		if err != nil {
			t.Fatalf("LeadAt: %v", err)
		}
		if lead.Name != "bob" || lead.Change.String() != "14" {
			t.Fatalf("lead %d is %s on %s", at, lead.Name, lead.Change)
		}
		heads = append(heads, lead.Head.String())
	}
	if got, want := strings.Join(heads, ","), "123456,123564,123645"; got != want {
		t.Fatalf("the lead heads are %q, want %q", got, want)
	}
	rendered := held.Render()
	for _, want := range []string{
		"touch     Plain Bob Minor",
		"called    bbb",
		"length    36 rows in 3 leads",
		"round     the touch comes round after 36 rows",
	} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("the rendering says nothing about %q:\n%s", want, rendered)
		}
	}
}

func TestPlainAndCalledLeadsMix(t *testing.T) {
	m := load(t, "plainbob5")
	held, err := Build(m, "ppbppbppb")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if held.Length() != 90 || held.Leads() != 9 {
		t.Fatalf("%d rows in %d leads", held.Length(), held.Leads())
	}
	names := make([]string, 0, 9)
	for at := 1; at <= 9; at++ {
		lead, err := held.LeadAt(at)
		if err != nil {
			t.Fatalf("LeadAt: %v", err)
		}
		names = append(names, lead.Name)
	}
	if got, want := strings.Join(names, ","),
		"plain,plain,bob,plain,plain,bob,plain,plain,bob"; got != want {
		t.Fatalf("the leads are %q, want %q", got, want)
	}
	// Called under either case, and with spaces in it for readability.
	spaced, err := Build(m, "pp B pp B pp B")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if spaced.Called != "ppBppBppB" {
		t.Fatalf("the calls came out as %q", spaced.Called)
	}
	if spaced.Length() != held.Length() {
		t.Fatalf("%d rows against %d", spaced.Length(), held.Length())
	}
	for at := range spaced.Rows() {
		if !spaced.Rows()[at].Equal(held.Rows()[at]) {
			t.Fatalf("row %d differs", at+1)
		}
	}
	// This one does not come round, and the touch says so rather than pretending.
	if spaced.ComesRound() {
		t.Fatalf("this touch of Plain Bob Doubles does come round after all")
	}
	if !strings.Contains(spaced.Render(), "does not come round; it finishes on") {
		t.Fatalf("the rendering hides it:\n%s", spaced.Render())
	}
}

func TestASingleIsADifferentCall(t *testing.T) {
	m := load(t, "plainbob5")
	bobbed, err := Build(m, "b")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	singled, err := Build(m, "s")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if bobbed.Last().Equal(singled.Last()) {
		t.Fatalf("a bob and a single left the bells in the same place: %s", bobbed.Last())
	}
	lead, err := singled.LeadAt(1)
	if err != nil {
		t.Fatalf("LeadAt: %v", err)
	}
	if lead.Name != "single" || lead.Change.String() != "123" {
		t.Fatalf("the single is %s on %s", lead.Name, lead.Change)
	}
}

func TestBuildRefusesWhatItCannotRing(t *testing.T) {
	m := load(t, "plainbob6")
	if _, err := Build(m, "   "); err == nil ||
		!strings.Contains(err.Error(), "nothing to ring") {
		t.Fatalf("an empty touch gave %v", err)
	}
	if _, err := Build(m, strings.Repeat("p", MaxLeads+1)); err == nil ||
		!strings.Contains(err.Error(), "longer than the") {
		t.Fatalf("an absurdly long touch gave %v", err)
	}
}
