// Package touch rings a composition.
//
// A touch is a method plus a list of what is called at the end of each lead: a
// plain lead, a bob, a single, or whatever else the method carries. Ringing it is
// a matter of striking lead after lead, substituting the called change for the one
// at the end of the lead each time, and seeing where the bells end up.
//
// A touch is worth anything only if it comes round, which is to say the last row
// of it is rounds. Nothing here arranges for that; it rings what it was told to
// ring and reports whether it came round.
package touch

import (
	"fmt"
	"strings"

	"bellcast/internal/method"
	"bellcast/internal/notation"
	"bellcast/internal/row"
)

// MaxLeads bounds how long a touch may be asked for.
const MaxLeads = 500

// Plain is the letter for a lead with nothing called at the end of it.
const Plain = 'p'

// Lead is one lead of a touch: what was called and the rows it produced.
type Lead struct {
	Number int
	Symbol byte
	Name   string
	Head   row.Row
	Change notation.Change
	Rows   []row.Row
}

// Touch is a composition rung.
type Touch struct {
	Method *method.Method
	Called string

	leads []Lead
	rows  []row.Row
}

// Leads is how many leads the touch is.
func (t *Touch) Leads() int { return len(t.leads) }

// Length is how many rows were struck, not counting the rounds it started from.
func (t *Touch) Length() int { return len(t.rows) }

// Rows lists the rows struck, in the caller's own copy. The last of them is where
// the touch finished.
func (t *Touch) Rows() []row.Row {
	out := make([]row.Row, len(t.rows))
	copy(out, t.rows)
	return out
}

// LeadAt is one lead of the touch, counted from one.
func (t *Touch) LeadAt(number int) (Lead, error) {
	if number < 1 || number > len(t.leads) {
		return Lead{}, fmt.Errorf("there is no lead %d in a touch of %d", number, len(t.leads))
	}
	return t.leads[number-1], nil
}

// Last is the row the touch finished on.
func (t *Touch) Last() row.Row { return t.rows[len(t.rows)-1] }

// ComesRound reports whether the touch finished on rounds, which is the only way
// it can be rung.
func (t *Touch) ComesRound() bool { return t.Last().IsRounds() }

// Build rings a touch. The calls are given one letter per lead: p for a plain
// lead, and whatever letters the method carries for the rest.
func Build(m *method.Method, called string) (*Touch, error) {
	trimmed := strings.Join(strings.Fields(called), "")
	if trimmed == "" {
		return nil, fmt.Errorf("there is nothing to ring; give one letter per lead, %c for a plain lead", Plain)
	}
	if len(trimmed) > MaxLeads {
		return nil, fmt.Errorf("a touch of %d leads is longer than the %d this tool rings",
			len(trimmed), MaxLeads)
	}
	rounds, err := row.Rounds(m.Stage())
	if err != nil {
		return nil, err
	}
	t := &Touch{Method: m, Called: trimmed}
	head := rounds
	for at := 0; at < len(trimmed); at++ {
		symbol := trimmed[at]
		change := m.LeadEnd()
		name := "plain"
		if symbol != Plain && symbol != 'P' {
			call := m.Call(symbol)
			if call == nil {
				return nil, fmt.Errorf("%s has no call %c; the calls it carries are %s",
					m.Name, symbol, m.CallSymbols())
			}
			change = call.Change
			name = call.Name
		}
		rung, err := m.Rung(head, change)
		if err != nil {
			return nil, err
		}
		t.leads = append(t.leads, Lead{
			Number: at + 1,
			Symbol: symbol,
			Name:   name,
			Head:   head,
			Change: change,
			Rows:   rung,
		})
		t.rows = append(t.rows, rung...)
		head = rung[len(rung)-1]
	}
	return t, nil
}

// PlainCourse rings the plain course of a method as a touch, which is the touch
// with a plain lead called every time.
func PlainCourse(m *method.Method) (*Touch, error) {
	heads, err := m.LeadHeads()
	if err != nil {
		return nil, err
	}
	return Build(m, strings.Repeat(string(Plain), len(heads)))
}

// Render prints how the touch went, lead by lead.
func (t *Touch) Render() string {
	var b strings.Builder
	fmt.Fprintf(&b, "touch     %s\n", t.Method.Title)
	fmt.Fprintf(&b, "called    %s\n", t.Called)
	fmt.Fprintf(&b, "length    %d rows in %d leads\n", t.Length(), t.Leads())
	fmt.Fprintf(&b, "%-6s %-8s %-10s %-14s %s\n", "lead", "called", "change", "head", "finished on")
	for _, lead := range t.leads {
		fmt.Fprintf(&b, "%-6d %-8s %-10s %-14s %s\n",
			lead.Number, lead.Name, lead.Change, lead.Head, lead.Rows[len(lead.Rows)-1])
	}
	if t.ComesRound() {
		fmt.Fprintf(&b, "round     the touch comes round after %d rows\n", t.Length())
	} else {
		fmt.Fprintf(&b, "round     the touch does not come round; it finishes on %s\n", t.Last())
	}
	return b.String()
}
