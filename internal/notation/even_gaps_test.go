package notation

import (
	"fmt"
	"strings"
	"testing"

	"bellcast/internal/row"
)

// TestAChangeNeedsAnEvenGapBetweenItsPlaces covers what makes a set of places a
// change rather than merely a set of places. Every bell that is not making a place
// swaps with the bell next to it, so the bells between one place and the next have
// to pair off two by two. An odd number of them leaves one bell with nobody to
// swap with: it would have to stand still without a place being made for it, which
// is not something a band can do.
//
// This is the commonest thing to mistype in a method, because a lead end of 12 and
// a lead end of 13 differ by one digit and both look like a lead end. Read as a
// change, 13 on six bells quietly turns into a permutation all the same, so the
// course, the touch, the truth verdict and the music are all worked out faithfully
// for something nobody can ring.
func TestAChangeNeedsAnEvenGapBetweenItsPlaces(t *testing.T) {
	// The gap may fall anywhere: before the first place, between two of them, or
	// after the last.
	cases := []struct {
		name     string
		stage    int
		notation string
		bells    int
	}{
		{"one bell between two places", 6, "13", 1},
		{"one bell before the first place", 6, "234", 1},
		{"one bell after the last place", 6, "1246", 1},
		{"three bells after the only place", 6, "3", 3},
		{"five bells after the only place", 6, "1", 5},
		{"one bell on four", 4, "134", 1},
		{"the whole row on five", 5, "x", 5},
		{"five bells on eight", 8, "128", 5},
		{"one bell in the middle of eight", 8, "1358", 1},
	}
	for _, c := range cases {
		_, err := ParseChange(c.stage, c.notation)
		if err == nil {
			t.Errorf("%s: %s on %d bells was accepted", c.name, c.notation, c.stage)
			continue
		}
		for _, want := range []string{
			c.notation,
			"leaves",
			"cannot pair off",
			"even number of bells between its places",
		} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: %v, want it to mention %q", c.name, err, want)
			}
		}
		want := fmt.Sprintf("leaves %d bells", c.bells)
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want it to say %q", c.name, err, want)
		}
	}

	// Everything with even gaps is a change and is accepted, at every stage, and
	// striking it really does give back a row.
	sound := []struct {
		stage    int
		notation string
	}{
		{4, "x"}, {4, "12"}, {4, "14"}, {4, "34"},
		{5, "1"}, {5, "3"}, {5, "5"}, {5, "123"}, {5, "125"}, {5, "145"}, {5, "345"},
		{6, "x"}, {6, "12"}, {6, "14"}, {6, "16"}, {6, "36"}, {6, "56"}, {6, "1234"}, {6, "1456"},
		{8, "x"}, {8, "12"}, {8, "18"}, {8, "38"}, {8, "1234"}, {8, "78"}, {8, "123456"},
	}
	for _, c := range sound {
		change, err := ParseChange(c.stage, c.notation)
		if err != nil {
			t.Errorf("%s on %d bells was refused: %v", c.notation, c.stage, err)
			continue
		}
		rounds, err := row.Rounds(c.stage)
		if err != nil {
			t.Fatalf("Rounds(%d): %v", c.stage, err)
		}
		struck, err := change.Apply(rounds)
		if err != nil {
			t.Fatalf("%s on %d bells: %v", c.notation, c.stage, err)
		}
		// The bells that made places stayed, and every other bell moved by exactly
		// one place, which is the only thing a bell not making a place can do.
		for place := 1; place <= c.stage; place++ {
			was := rounds.PlaceOf(rounds.At(place))
			now := struck.PlaceOf(rounds.At(place))
			if change.Makes(place) {
				if now != was {
					t.Fatalf("%s on %d: the bell in place %d made a place and moved to %d",
						c.notation, c.stage, place, now)
				}
				continue
			}
			if now != was-1 && now != was+1 {
				t.Fatalf("%s on %d: the bell in place %d did not swap; it went to place %d",
					c.notation, c.stage, place, now)
			}
		}
		// Striking the same change twice over comes back to where it started, because
		// every bell either stood still or swapped with one partner.
		back, err := change.Apply(struck)
		if err != nil {
			t.Fatalf("%s on %d: %v", c.notation, c.stage, err)
		}
		if !back.IsRounds() {
			t.Fatalf("%s on %d struck twice gives %s, want rounds", c.notation, c.stage, back)
		}
	}

	// A whole notation is refused for the same reason wherever the bad change is in
	// it, and the complaint names the notation it came from.
	for _, text := range []string{"&-16-16-16,13", "&-16-13-16,12", "13.16", "&5.1.3,125"} {
		_, err := Parse(6, text)
		if err == nil {
			t.Errorf("%s was accepted on six bells", text)
			continue
		}
		if !strings.Contains(err.Error(), "cannot pair off") {
			t.Errorf("%s gave %v", text, err)
		}
		if !strings.Contains(err.Error(), text) {
			t.Errorf("%s: %v, want the complaint to name the notation", text, err)
		}
	}
	// And the sound one it was mistyped from is accepted.
	n, err := Parse(6, "&-16-16-16,12")
	if err != nil {
		t.Fatalf("the sound notation was refused: %v", err)
	}
	if n.Len() != 12 || n.Last().String() != "12" {
		t.Fatalf("the sound notation came to %d changes ending on %s", n.Len(), n.Last())
	}
}
