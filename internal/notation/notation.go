// Package notation reads place notation, which is how a method is written down.
//
// A change is what happens between one row and the next: the bells named in the
// notation stay where they are, making places, and every other bell swaps with
// its neighbour. A cross, written x or -, is the change where nobody makes a
// place and the whole row swaps in pairs.
//
// That is why a change is not just any set of places. The bells that are not
// making places have to pair off with each other, so between one place and the
// next there has to be an even number of bells, and a notation that leaves an odd
// gap describes a change no band can ring: one bell would be left with nobody to
// swap with. It is also the commonest thing to mistype, because the difference
// between a legal notation and an impossible one is one digit.
package notation

import (
	"fmt"
	"sort"
	"strings"

	"bellcast/internal/row"
)

// Change is one change: the places made, and the stage it is on.
type Change struct {
	stage  int
	places []int
}

// Stage is how many bells the change is on.
func (c Change) Stage() int { return c.stage }

// Places lists the places made, in increasing order, in the caller's own copy.
func (c Change) Places() []int {
	out := make([]int, len(c.places))
	copy(out, c.places)
	return out
}

// Makes reports whether a place is made in this change.
func (c Change) Makes(place int) bool {
	for _, held := range c.places {
		if held == place {
			return true
		}
	}
	return false
}

// IsCross reports whether the change is a cross, with no places made at all.
func (c Change) IsCross() bool { return len(c.places) == 0 }

// String writes the change as place notation.
func (c Change) String() string {
	if c.IsCross() {
		return "x"
	}
	var b strings.Builder
	for _, place := range c.places {
		b.WriteString(row.Bell(place).String())
	}
	return b.String()
}

// Apply strikes the change and answers with the row it produces.
func (c Change) Apply(r row.Row) (row.Row, error) {
	if r.Stage() != c.stage {
		return row.Row{}, fmt.Errorf("the change %s is on %d bells and %s is on %d",
			c, c.stage, r, r.Stage())
	}
	bells := r.Bells()
	place := make([]bool, c.stage+2)
	for _, at := range c.places {
		place[at] = true
	}
	for at := 1; at <= c.stage; {
		if place[at] {
			at++
			continue
		}
		if at+1 <= c.stage && !place[at+1] {
			bells[at-1], bells[at] = bells[at], bells[at-1]
			at += 2
			continue
		}
		at++
	}
	return row.New(bells)
}

// NewChange builds a change from the places made and refuses the ones that cannot
// be rung.
func NewChange(stage int, places []int) (Change, error) {
	if stage < 3 || stage > row.MaxStage {
		return Change{}, fmt.Errorf("a stage of %d is not rung", stage)
	}
	sorted := make([]int, len(places))
	copy(sorted, places)
	sort.Ints(sorted)
	for at, place := range sorted {
		if place < 1 || place > stage {
			return Change{}, fmt.Errorf("place %s is not on %d bells", row.Bell(place), stage)
		}
		if at > 0 && sorted[at-1] == place {
			return Change{}, fmt.Errorf("place %s is named twice in the same change", row.Bell(place))
		}
	}
	c := Change{stage: stage, places: sorted}
	if len(sorted) == stage {
		return Change{}, fmt.Errorf("%s makes a place in all %d bells, so nothing moves and it is not a change",
			c, stage)
	}
	// The bells not making places swap with each other, so each run of them has to
	// be of even length. An odd run leaves one bell with nobody to swap with.
	made := make([]bool, stage+2)
	for _, at := range sorted {
		made[at] = true
	}
	run, from := 0, 1
	for at := 1; at <= stage+1; at++ {
		if at <= stage && !made[at] {
			if run == 0 {
				from = at
			}
			run++
			continue
		}
		if run%2 == 1 {
			return Change{}, fmt.Errorf("%s leaves %d bells between places %s and %s, and they cannot pair off; a change needs an even number of bells between its places",
				c, run, boundary(from-1), boundary(at))
		}
		run = 0
	}
	return c, nil
}

// boundary names a place, or the lead or the back when the run runs off the end.
func boundary(place int) string {
	if place < 1 {
		return "the front"
	}
	return row.Bell(place).String()
}

// ParseChange reads one change of place notation.
func ParseChange(stage int, text string) (Change, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return Change{}, fmt.Errorf("there is no change to read")
	}
	if trimmed == "x" || trimmed == "X" || trimmed == "-" {
		return NewChange(stage, nil)
	}
	places := make([]int, 0, len(trimmed))
	for _, symbol := range trimmed {
		bell, err := row.ParseBell(symbol)
		if err != nil {
			return Change{}, fmt.Errorf("%s: %v", trimmed, err)
		}
		places = append(places, int(bell))
	}
	return NewChange(stage, places)
}

// Notation is the place notation of a whole lead, once the shorthand has been
// written out.
type Notation struct {
	Source string

	stage   int
	changes []Change
}

// Stage is how many bells the notation is on.
func (n *Notation) Stage() int { return n.stage }

// Len is how many changes the notation holds, which is how many rows there are in
// a lead.
func (n *Notation) Len() int { return len(n.changes) }

// Changes lists the changes in order, in the caller's own copy.
func (n *Notation) Changes() []Change {
	out := make([]Change, len(n.changes))
	copy(out, n.changes)
	return out
}

// At is one change of the notation, counted from one.
func (n *Notation) At(index int) (Change, error) {
	if index < 1 || index > len(n.changes) {
		return Change{}, fmt.Errorf("there is no change %d in a notation of %d", index, len(n.changes))
	}
	return n.changes[index-1], nil
}

// Last is the change at the end of the lead, the one a call replaces.
func (n *Notation) Last() Change { return n.changes[len(n.changes)-1] }

// String writes the notation out in full, one change at a time.
func (n *Notation) String() string {
	parts := make([]string, 0, len(n.changes))
	for _, c := range n.changes {
		parts = append(parts, c.String())
	}
	return strings.Join(parts, ".")
}

// Parse reads place notation. Sections are separated by commas and a section
// beginning with an ampersand is palindromic, which is how most methods are
// written: the section stands for itself followed by itself backwards, without
// repeating the change it turns about.
func Parse(stage int, text string) (*Notation, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return nil, fmt.Errorf("there is no place notation to read")
	}
	n := &Notation{Source: trimmed, stage: stage}
	for _, section := range strings.Split(trimmed, ",") {
		section = strings.TrimSpace(section)
		palindromic := false
		if strings.HasPrefix(section, "&") {
			palindromic = true
			section = strings.TrimSpace(strings.TrimPrefix(section, "&"))
		}
		changes, err := section2changes(stage, section, trimmed)
		if err != nil {
			return nil, err
		}
		n.changes = append(n.changes, changes...)
		if palindromic {
			for at := len(changes) - 2; at >= 0; at-- {
				n.changes = append(n.changes, changes[at])
			}
		}
	}
	if len(n.changes) < 2 {
		return nil, fmt.Errorf("%s comes to %d change; a lead needs at least two",
			trimmed, len(n.changes))
	}
	return n, nil
}

// section2changes splits one section into its changes. A cross always stands on
// its own, so it needs no separator either side of it; anything else is separated
// by a full stop.
func section2changes(stage int, section, source string) ([]Change, error) {
	if section == "" {
		return nil, fmt.Errorf("%s has an empty section in it", source)
	}
	var tokens []string
	held := ""
	flush := func() {
		if held != "" {
			tokens = append(tokens, held)
			held = ""
		}
	}
	for _, symbol := range section {
		switch symbol {
		case 'x', 'X', '-':
			flush()
			tokens = append(tokens, "x")
		case '.':
			flush()
		case ' ', '\t':
			flush()
		default:
			held += string(symbol)
		}
	}
	flush()
	if len(tokens) == 0 {
		return nil, fmt.Errorf("%s has an empty section in it", source)
	}
	changes := make([]Change, 0, len(tokens))
	for at, token := range tokens {
		c, err := ParseChange(stage, token)
		if err != nil {
			return nil, fmt.Errorf("%s: change %d of %s: %v", source, at+1, section, err)
		}
		changes = append(changes, c)
	}
	return changes, nil
}
