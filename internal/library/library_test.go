package library

import (
	"strings"
	"testing"
)

func TestTheShelf(t *testing.T) {
	want := "cambridge6,grandsire5,original4,plainbob4,plainbob5,plainbob6,plainbob6bad,plainbob8"
	if got := strings.Join(Names(), ","); got != want {
		t.Fatalf("methods=%q, want %q", got, want)
	}
	for _, name := range Names() {
		held := Of(name)
		if held == nil {
			t.Fatalf("%s is listed but not on the shelf", name)
		}
		if held.Name != name {
			t.Fatalf("%s calls itself %s", name, held.Name)
		}
		if held.Title == "" || held.Notation == "" || held.About == "" {
			t.Fatalf("%s has something missing: %+v", name, held)
		}
		if held.Stage < 3 || held.Stage > 12 {
			t.Fatalf("%s is on %d bells", name, held.Stage)
		}
	}
	if Of("  PLAINBOB6  ") == nil {
		t.Fatalf("the name should be read without regard to case or space")
	}
	if Of("stedman7") != nil {
		t.Fatalf("a method that is not there came back as something")
	}
}

func TestEveryMethodRingsExceptTheMistypedOne(t *testing.T) {
	for _, name := range Names() {
		m, err := Load(name)
		if name == "plainbob6bad" {
			if err == nil {
				t.Fatalf("the mistyped method was accepted")
			}
			if !strings.Contains(err.Error(), "leaves 1 bells") {
				t.Fatalf("the mistyped method gave %v", err)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if m.Stage() != Of(name).Stage {
			t.Fatalf("%s is on %d bells and the shelf says %d", name, m.Stage(), Of(name).Stage)
		}
		if m.LeadLength() < 2 {
			t.Fatalf("%s has a lead of %d rows", name, m.LeadLength())
		}
		rows, err := m.PlainCourse()
		if err != nil {
			t.Fatalf("%s: PlainCourse: %v", name, err)
		}
		if !rows[len(rows)-1].IsRounds() {
			t.Fatalf("%s does not come round; it ends on %s", name, rows[len(rows)-1])
		}
		if len(rows)%m.LeadLength() != 0 {
			t.Fatalf("%s has a course of %d rows and a lead of %d", name, len(rows), m.LeadLength())
		}
	}
}

func TestTheShelfCoversWhatTheToolHasToHandle(t *testing.T) {
	// The same method at four stages, so that a stage can be varied on its own.
	for _, name := range []string{"plainbob4", "plainbob5", "plainbob6", "plainbob8"} {
		m, err := Load(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !m.HasCalls() {
			t.Fatalf("%s should carry a bob", name)
		}
		if m.Call('b') == nil {
			t.Fatalf("%s has no bob", name)
		}
	}
	// A principle with no call at all.
	original, err := Load("original4")
	if err != nil {
		t.Fatalf("load original4: %v", err)
	}
	if original.HasCalls() {
		t.Fatalf("Original Minimus should carry no call")
	}
	if got := original.CallSymbols(); got != "(none)" {
		t.Fatalf("its calls are written %q", got)
	}
	// A surprise method, whose lead is twice as long as Plain Bob at the same stage.
	surprise, err := Load("cambridge6")
	if err != nil {
		t.Fatalf("load cambridge6: %v", err)
	}
	plain, err := Load("plainbob6")
	if err != nil {
		t.Fatalf("load plainbob6: %v", err)
	}
	if surprise.LeadLength() != 2*plain.LeadLength() {
		t.Fatalf("the surprise lead is %d rows and the plain one %d",
			surprise.LeadLength(), plain.LeadLength())
	}
	// A method where two bells hunt, so the calls fall elsewhere.
	grandsire, err := Load("grandsire5")
	if err != nil {
		t.Fatalf("load grandsire5: %v", err)
	}
	if grandsire.LeadEnd().String() != "1" {
		t.Fatalf("Grandsire ends its leads on %s", grandsire.LeadEnd())
	}
	if plain.LeadEnd().String() != "12" {
		t.Fatalf("Plain Bob Minor ends its leads on %s", plain.LeadEnd())
	}
}

func TestLoadNamesTheAlternativesWhenItCannotFindOne(t *testing.T) {
	_, err := Load("stedman7")
	if err == nil {
		t.Fatalf("a method that is not there was loaded")
	}
	for _, want := range []string{"stedman7", "plainbob6", "grandsire5"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("%v, want it to mention %q", err, want)
		}
	}
}

func TestCatalogue(t *testing.T) {
	text := Catalogue()
	for _, name := range Names() {
		held := Of(name)
		if !strings.Contains(text, name) {
			t.Fatalf("the catalogue does not list %s:\n%s", name, text)
		}
		if !strings.Contains(text, held.Notation) {
			t.Fatalf("the catalogue does not give the notation of %s:\n%s", name, text)
		}
		if !strings.Contains(text, held.About) {
			t.Fatalf("the catalogue does not say what %s is:\n%s", name, text)
		}
	}
}
