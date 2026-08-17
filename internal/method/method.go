// Package method holds a method: the place notation of one lead, together with
// what a band needs in order to ring it.
//
// One lead is rung by striking the changes in order from a lead head; the last
// change of the lead produces the head of the next one. Ringing lead after lead
// from rounds brings the bells back to rounds eventually, and that is the plain
// course.
//
// A method may also carry calls. A call is a change substituted for the one at
// the end of a lead, which sends the bells round a different course, and the
// calls that go with a method are a convention of that method rather than
// anything derivable from its notation. Plenty of methods carry none: a principle
// has no standard call at all, and a method typed in by hand has whatever the
// person typing it says and nothing else.
package method

import (
	"fmt"
	"sort"
	"strings"

	"bellcast/internal/notation"
	"bellcast/internal/row"
)

// MaxLeads bounds the search for the end of a plain course. No method on twelve
// bells has a course anywhere near this long.
const MaxLeads = 200

// Call is a change rung in place of the one at the end of a lead.
type Call struct {
	Symbol byte
	Name   string
	Change notation.Change
}

// String names the call and its notation.
func (c *Call) String() string {
	return fmt.Sprintf("%s (%c) %s", c.Name, c.Symbol, c.Change)
}

// Method is one method.
type Method struct {
	Name  string
	Title string

	stage    int
	notation *notation.Notation
	calls    map[byte]*Call
	order    []byte
}

// Stage is how many bells the method is on.
func (m *Method) Stage() int { return m.stage }

// Notation is the place notation of one lead.
func (m *Method) Notation() *notation.Notation { return m.notation }

// LeadLength is how many rows there are in a lead.
func (m *Method) LeadLength() int { return m.notation.Len() }

// LeadEnd is the change at the end of a plain lead, the one a call replaces.
func (m *Method) LeadEnd() notation.Change { return m.notation.Last() }

// Call looks a call up by the letter it is written with, ignoring case. It answers
// with nothing when the method carries no such call, which is the ordinary case
// for a principle or for a method typed in by hand.
func (m *Method) Call(symbol byte) *Call {
	return m.calls[lower(symbol)]
}

// Calls lists the calls the method carries, in the order they were given.
func (m *Method) Calls() []*Call {
	out := make([]*Call, 0, len(m.order))
	for _, symbol := range m.order {
		out = append(out, m.calls[symbol])
	}
	return out
}

// HasCalls reports whether the method carries any calls at all.
func (m *Method) HasCalls() bool { return len(m.order) > 0 }

// CallSymbols writes the letters the calls are made with, for a complaint that
// needs to list them.
func (m *Method) CallSymbols() string {
	if len(m.order) == 0 {
		return "(none)"
	}
	parts := make([]string, 0, len(m.order))
	for _, symbol := range m.order {
		parts = append(parts, string(symbol))
	}
	return strings.Join(parts, ", ")
}

func lower(symbol byte) byte {
	if symbol >= 'A' && symbol <= 'Z' {
		return symbol + 'a' - 'A'
	}
	return symbol
}

// New builds a method from its place notation and its calls, each call given as a
// letter and the notation of the change it rings.
func New(name, title string, stage int, text string, calls map[byte]string) (*Method, error) {
	n, err := notation.Parse(stage, text)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", name, err)
	}
	m := &Method{Name: name, Title: title, stage: stage, notation: n, calls: map[byte]*Call{}}
	written := make(map[byte]string, len(calls))
	symbols := make([]byte, 0, len(calls))
	for symbol, text := range calls {
		if _, twice := written[lower(symbol)]; twice {
			return nil, fmt.Errorf("%s: the call %c is given twice", name, lower(symbol))
		}
		written[lower(symbol)] = text
		symbols = append(symbols, lower(symbol))
	}
	sort.Slice(symbols, func(i, j int) bool { return symbols[i] < symbols[j] })
	for _, symbol := range symbols {
		change, err := notation.ParseChange(stage, written[symbol])
		if err != nil {
			return nil, fmt.Errorf("%s: the call %c: %v", name, symbol, err)
		}
		m.calls[symbol] = &Call{Symbol: symbol, Name: callName(symbol), Change: change}
		m.order = append(m.order, symbol)
	}
	return m, nil
}

func callName(symbol byte) string {
	switch symbol {
	case 'b':
		return "bob"
	case 's':
		return "single"
	default:
		return fmt.Sprintf("call %c", symbol)
	}
}

// Rung strikes one lead from a head, ending with the change given, and answers
// with the rows struck. The last of them is the head of the next lead.
func (m *Method) Rung(head row.Row, end notation.Change) ([]row.Row, error) {
	if head.Stage() != m.stage {
		return nil, fmt.Errorf("%s is on %d bells and %s is on %d", m.Name, m.stage, head, head.Stage())
	}
	changes := m.notation.Changes()
	changes[len(changes)-1] = end
	rows := make([]row.Row, 0, len(changes))
	held := head
	for at, change := range changes {
		next, err := change.Apply(held)
		if err != nil {
			return nil, fmt.Errorf("%s: change %d: %v", m.Name, at+1, err)
		}
		rows = append(rows, next)
		held = next
	}
	return rows, nil
}

// PlainLead strikes one plain lead from a head.
func (m *Method) PlainLead(head row.Row) ([]row.Row, error) {
	return m.Rung(head, m.LeadEnd())
}

// PlainCourse rings plain leads from rounds until the bells come back to rounds.
func (m *Method) PlainCourse() ([]row.Row, error) {
	rounds, err := row.Rounds(m.stage)
	if err != nil {
		return nil, err
	}
	var rows []row.Row
	head := rounds
	for lead := 1; lead <= MaxLeads; lead++ {
		rung, err := m.PlainLead(head)
		if err != nil {
			return nil, err
		}
		rows = append(rows, rung...)
		head = rung[len(rung)-1]
		if head.IsRounds() {
			return rows, nil
		}
	}
	return nil, fmt.Errorf("%s does not come round in %d leads", m.Name, MaxLeads)
}

// LeadHeads lists the head of each lead of the plain course, starting at rounds.
func (m *Method) LeadHeads() ([]row.Row, error) {
	rounds, err := row.Rounds(m.stage)
	if err != nil {
		return nil, err
	}
	heads := []row.Row{rounds}
	head := rounds
	for lead := 1; lead <= MaxLeads; lead++ {
		rung, err := m.PlainLead(head)
		if err != nil {
			return nil, err
		}
		head = rung[len(rung)-1]
		if head.IsRounds() {
			return heads, nil
		}
		heads = append(heads, head)
	}
	return nil, fmt.Errorf("%s does not come round in %d leads", m.Name, MaxLeads)
}

// Path is the line a bell rings: the place it strikes in at each of the rows
// given, counted from one.
//
// It is the place of that one bell row by row, not the bell in that one place. The
// two read alike, because both come out as a list of numbers between one and the
// stage, and they are different lines: one is what a ringer follows and the other
// is what a listener standing at one position would hear.
func (m *Method) Path(bell row.Bell, rows []row.Row) []int {
	out := make([]int, 0, len(rows))
	for _, held := range rows {
		out = append(out, held.PlaceOf(bell))
	}
	return out
}

// PlainHunt is the path a bell takes when it hunts plainly all the way through:
// out to the back and home again.
func PlainHunt(stage int) []int {
	out := make([]int, 0, 2*stage)
	for place := 2; place <= stage; place++ {
		out = append(out, place)
	}
	out = append(out, stage)
	for place := stage - 1; place >= 1; place-- {
		out = append(out, place)
	}
	out = append(out, 1)
	return out
}

// HuntBells lists the bells that hunt plainly through one lead of the method,
// which is what makes a method treble-dominated or not.
func (m *Method) HuntBells() ([]row.Bell, error) {
	rounds, err := row.Rounds(m.stage)
	if err != nil {
		return nil, err
	}
	rung, err := m.PlainLead(rounds)
	if err != nil {
		return nil, err
	}
	if len(rung) != 2*m.stage {
		return nil, nil
	}
	want := PlainHunt(m.stage)
	var out []row.Bell
	for bell := row.Bell(1); int(bell) <= m.stage; bell++ {
		path := m.Path(bell, rung)
		if sameInts(path, want) {
			out = append(out, bell)
		}
	}
	return out, nil
}

func sameInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Summary prints what the method is.
func (m *Method) Summary() string {
	var b strings.Builder
	fmt.Fprintf(&b, "method    %s\n", m.Title)
	fmt.Fprintf(&b, "name      %s\n", m.Name)
	fmt.Fprintf(&b, "stage     %d bells\n", m.stage)
	fmt.Fprintf(&b, "notation  %s\n", m.notation.Source)
	fmt.Fprintf(&b, "written   %s\n", m.notation)
	fmt.Fprintf(&b, "lead      %d rows\n", m.LeadLength())
	fmt.Fprintf(&b, "lead end  %s\n", m.LeadEnd())
	if m.HasCalls() {
		for _, call := range m.Calls() {
			fmt.Fprintf(&b, "call      %s\n", call)
		}
	} else {
		fmt.Fprintf(&b, "call      none; this method carries no standard call\n")
	}
	return b.String()
}
