// Package row holds a row: the order the bells strike in, once.
//
// A row is a permutation of the bells, written as one symbol per bell in the
// order they sound, so 13524 means the treble first, then the third, and so on.
// Bells are counted from one and go up to twelve, the tenth, eleventh and twelfth
// written 0, E and T because a row has to be one symbol per bell to be readable.
//
// Rows are values and are treated as such: nothing here changes a row in place,
// and everything that produces one produces a new one. That matters because the
// whole of ringing is a sequence of rows and any of them may be looked at again
// later.
package row

import (
	"fmt"
	"sort"
	"strings"
)

// MaxStage is the largest number of bells this tool reads. Twelve is as many as
// any tower has.
const MaxStage = 12

// symbols is how a bell is written, from the treble at index 0.
const symbols = "1234567890ET"

// Bell is one bell, counted from one.
type Bell uint8

// String writes the bell as it appears in a row.
func (b Bell) String() string {
	if b < 1 || int(b) > len(symbols) {
		return "?"
	}
	return string(symbols[b-1])
}

// ParseBell reads one bell symbol.
func ParseBell(symbol rune) (Bell, error) {
	at := strings.IndexRune(symbols, symbol)
	if at < 0 {
		return 0, fmt.Errorf("%q is not a bell; the bells are written %s", string(symbol), symbols)
	}
	return Bell(at + 1), nil
}

// Row is one row of bells.
type Row struct {
	bells []Bell
}

// Stage is how many bells the row is on.
func (r Row) Stage() int { return len(r.bells) }

// At is the bell in one place, counted from one. It answers with nought when the
// place is not in the row.
func (r Row) At(place int) Bell {
	if place < 1 || place > len(r.bells) {
		return 0
	}
	return r.bells[place-1]
}

// PlaceOf is the place a bell strikes in, counted from one, or nought when the
// bell is not in the row.
func (r Row) PlaceOf(bell Bell) int {
	for at, held := range r.bells {
		if held == bell {
			return at + 1
		}
	}
	return 0
}

// Bells lists the bells in striking order, in the caller's own copy.
func (r Row) Bells() []Bell {
	out := make([]Bell, len(r.bells))
	copy(out, r.bells)
	return out
}

// String writes the row.
func (r Row) String() string {
	var b strings.Builder
	for _, bell := range r.bells {
		b.WriteString(bell.String())
	}
	return b.String()
}

// Equal reports whether two rows are the same row.
func (r Row) Equal(other Row) bool {
	if len(r.bells) != len(other.bells) {
		return false
	}
	for i := range r.bells {
		if r.bells[i] != other.bells[i] {
			return false
		}
	}
	return true
}

// Compare orders rows the way a table of them is sorted: by the bell in the first
// place, then the second, and so on. It is only an ordering, not a musical
// judgement.
func Compare(a, b Row) int {
	if len(a.bells) != len(b.bells) {
		return len(a.bells) - len(b.bells)
	}
	for i := range a.bells {
		if a.bells[i] != b.bells[i] {
			return int(a.bells[i]) - int(b.bells[i])
		}
	}
	return 0
}

// Rounds is the row the bells start and finish on: the treble down to the tenor.
func Rounds(stage int) (Row, error) {
	if stage < 3 || stage > MaxStage {
		return Row{}, fmt.Errorf("a stage of %d is not rung; this tool reads 3 to %d bells", stage, MaxStage)
	}
	bells := make([]Bell, stage)
	for i := range bells {
		bells[i] = Bell(i + 1)
	}
	return Row{bells: bells}, nil
}

// Backrounds is rounds the other way round, the tenor first.
func Backrounds(stage int) (Row, error) {
	rounds, err := Rounds(stage)
	if err != nil {
		return Row{}, err
	}
	bells := rounds.Bells()
	for i, j := 0, len(bells)-1; i < j; i, j = i+1, j-1 {
		bells[i], bells[j] = bells[j], bells[i]
	}
	return Row{bells: bells}, nil
}

// IsRounds reports whether the row is rounds.
func (r Row) IsRounds() bool {
	for at, bell := range r.bells {
		if int(bell) != at+1 {
			return false
		}
	}
	return len(r.bells) > 0
}

// Parse reads a row and refuses anything that is not a permutation of the bells,
// because a row in which a bell rings twice or not at all is not a row.
func Parse(text string) (Row, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return Row{}, fmt.Errorf("there is no row to read")
	}
	bells := make([]Bell, 0, len(trimmed))
	for _, symbol := range trimmed {
		bell, err := ParseBell(symbol)
		if err != nil {
			return Row{}, fmt.Errorf("%s: %v", trimmed, err)
		}
		bells = append(bells, bell)
	}
	stage := len(bells)
	if stage < 3 || stage > MaxStage {
		return Row{}, fmt.Errorf("%s is %d bells; this tool reads 3 to %d", trimmed, stage, MaxStage)
	}
	seen := make([]bool, stage+1)
	for _, bell := range bells {
		if int(bell) > stage {
			return Row{}, fmt.Errorf("%s has the %s in it and is only %d bells long",
				trimmed, bell, stage)
		}
		if seen[bell] {
			return Row{}, fmt.Errorf("%s has the %s in it twice", trimmed, bell)
		}
		seen[bell] = true
	}
	return Row{bells: bells}, nil
}

// New builds a row from bells already in striking order.
func New(bells []Bell) (Row, error) {
	var b strings.Builder
	for _, bell := range bells {
		b.WriteString(bell.String())
	}
	return Parse(b.String())
}

// Transpose is the row read through another: the bell in place i of the result is
// the bell that other names in the place r names. It is how a lead head is
// carried on to the next lead.
func (r Row) Transpose(other Row) (Row, error) {
	if r.Stage() != other.Stage() {
		return Row{}, fmt.Errorf("%s is %d bells and %s is %d; they cannot be put together",
			r, r.Stage(), other, other.Stage())
	}
	bells := make([]Bell, r.Stage())
	for at, place := range other.bells {
		bells[at] = r.bells[place-1]
	}
	return Row{bells: bells}, nil
}

// Inverse is the row that undoes this one.
func (r Row) Inverse() Row {
	bells := make([]Bell, r.Stage())
	for at, bell := range r.bells {
		bells[bell-1] = Bell(at + 1)
	}
	return Row{bells: bells}
}

// MaxOrder bounds the search in Order. No row on twelve bells takes anywhere near
// this many applications to come home.
const MaxOrder = 1000

// Order is how many times a row has to be applied to itself before it comes back
// to rounds. Applied to a lead head, it is how many leads long a plain course is.
// Rounds itself is of order one.
func (r Row) Order() int {
	held := r
	for n := 1; n <= MaxOrder; n++ {
		if held.IsRounds() {
			return n
		}
		next, err := held.Transpose(r)
		if err != nil {
			return 0
		}
		held = next
	}
	return 0
}

// SortRows puts a list of rows in table order. It sorts what it is given, so the
// caller has to hand it a list it does not mind having reordered.
func SortRows(rows []Row) {
	sort.SliceStable(rows, func(i, j int) bool { return Compare(rows[i], rows[j]) < 0 })
}

// Join writes a list of rows one after another, so many to a line.
func Join(rows []Row, perLine int) string {
	if perLine < 1 {
		perLine = 1
	}
	var b strings.Builder
	for at, held := range rows {
		b.WriteString(held.String())
		if (at+1)%perLine == 0 || at == len(rows)-1 {
			b.WriteByte('\n')
		} else {
			b.WriteByte(' ')
		}
	}
	return b.String()
}
