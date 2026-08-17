// Package music counts what a band would call music in a touch.
//
// Two things get counted. A run is a set of bells in order, up or down, striking
// together at the front or the back of a row: 5678 at the back of a row of major
// is a four-bell run and is what most compositions are judged on. A named row is
// one of the handful of rows that have names because they are worth listening for
// on their own.
//
// The named rows are built from rounds rather than written out, because they are
// defined for every stage. Tittums pairs each bell of the lower half with its
// partner in the upper half, so on eight bells it is 15263748 and the halves are
// 1234 and 5678. On an odd stage the halves are not equal: the lower half is the
// larger one, so on five bells the halves are 123 and 45 and tittums is 14253,
// with the odd bell out at the back.
package music

import (
	"fmt"
	"strings"

	"bellcast/internal/row"
)

// RunLength is the shortest run this tool counts as music without being asked.
const RunLength = 4

// Run is one run of bells in a row.
type Run struct {
	At     int
	Row    row.Row
	Length int
	Front  bool
	Up     bool
}

// Where names the end of the row the run struck at.
func (r Run) Where() string {
	if r.Front {
		return "front"
	}
	return "back"
}

// Direction names which way the run went.
func (r Run) Direction() string {
	if r.Up {
		return "up"
	}
	return "down"
}

// String describes the run the way the report prints it.
func (r Run) String() string {
	return fmt.Sprintf("row %d: %s, %d bells %s at the %s", r.At, r.Row, r.Length, r.Direction(), r.Where())
}

// Runs finds the runs of at least the length given, at the front or the back of
// each row. A row with a run at both ends is reported twice, once for each.
func Runs(rows []row.Row, length int) []Run {
	var out []Run
	for at, held := range rows {
		if length < 2 || length > held.Stage() {
			continue
		}
		if size, up, ok := runAt(held, 1, length); ok {
			out = append(out, Run{At: at + 1, Row: held, Length: size, Front: true, Up: up})
		}
		if size, up, ok := runAt(held, held.Stage()-length+1, length); ok {
			out = append(out, Run{At: at + 1, Row: held, Length: size, Front: false, Up: up})
		}
	}
	return out
}

// runAt reports whether a run of at least the length given starts at a place, and
// how long it actually runs for.
func runAt(r row.Row, from, length int) (int, bool, bool) {
	if from < 1 || from+length-1 > r.Stage() {
		return 0, false, false
	}
	up := int(r.At(from+1)) == int(r.At(from))+1
	step := 1
	if !up {
		step = -1
	}
	size := 1
	for at := from; at < r.Stage(); at++ {
		if int(r.At(at+1)) != int(r.At(at))+step {
			break
		}
		size++
	}
	if size < length {
		return 0, false, false
	}
	return size, up, true
}

// NamedRow is a row worth listening for.
type NamedRow struct {
	Name string
	Row  row.Row
}

// Queens is the odd bells followed by the even ones.
func Queens(stage int) (row.Row, error) {
	rounds, err := row.Rounds(stage)
	if err != nil {
		return row.Row{}, err
	}
	all := rounds.Bells()
	bells := make([]row.Bell, 0, stage)
	for at := 0; at < stage; at += 2 {
		bells = append(bells, all[at])
	}
	for at := 1; at < stage; at += 2 {
		bells = append(bells, all[at])
	}
	return row.New(bells)
}

// Tittums pairs the bells of the lower half with the bells of the upper half, one
// from each in turn. The lower half is the larger one when the stage is odd, so
// the bell left over comes at the back.
func Tittums(stage int) (row.Row, error) {
	rounds, err := row.Rounds(stage)
	if err != nil {
		return row.Row{}, err
	}
	all := rounds.Bells()
	split := (stage + 1) / 2
	bells := make([]row.Bell, 0, stage)
	low, high := 0, split
	for len(bells) < stage {
		if low < split {
			bells = append(bells, all[low])
			low++
		}
		if high < stage && len(bells) < stage {
			bells = append(bells, all[high])
			high++
		}
		if low >= split && high >= stage {
			break
		}
	}
	return row.New(bells)
}

// Named lists the rows that have names, at one stage.
func Named(stage int) ([]NamedRow, error) {
	rounds, err := row.Rounds(stage)
	if err != nil {
		return nil, err
	}
	backrounds, err := row.Backrounds(stage)
	if err != nil {
		return nil, err
	}
	queens, err := Queens(stage)
	if err != nil {
		return nil, err
	}
	tittums, err := Tittums(stage)
	if err != nil {
		return nil, err
	}
	return []NamedRow{
		{Name: "rounds", Row: rounds},
		{Name: "backrounds", Row: backrounds},
		{Name: "queens", Row: queens},
		{Name: "tittums", Row: tittums},
	}, nil
}

// Hit is a named row struck in a touch.
type Hit struct {
	Name string
	Row  row.Row
	At   []int
}

// Find looks for the named rows in a touch.
func Find(rows []row.Row, stage int) ([]Hit, error) {
	named, err := Named(stage)
	if err != nil {
		return nil, err
	}
	var out []Hit
	for _, held := range named {
		var at []int
		for index, struck := range rows {
			if struck.Equal(held.Row) {
				at = append(at, index+1)
			}
		}
		if len(at) > 0 {
			out = append(out, Hit{Name: held.Name, Row: held.Row, At: at})
		}
	}
	return out, nil
}

// Report prints the music a touch holds.
func Report(rows []row.Row, stage, length int) (string, error) {
	runs := Runs(rows, length)
	hits, err := Find(rows, stage)
	if err != nil {
		return "", err
	}
	front, back := 0, 0
	for _, run := range runs {
		if run.Front {
			front++
		} else {
			back++
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "music     runs of %d bells or more, in %d rows\n", length, len(rows))
	fmt.Fprintf(&b, "runs      %d in all, %d at the front and %d at the back\n", len(runs), front, back)
	shown := runs
	if len(shown) > 12 {
		shown = shown[:12]
	}
	for _, run := range shown {
		fmt.Fprintf(&b, "          %s\n", run)
	}
	if len(runs) > len(shown) {
		fmt.Fprintf(&b, "          ... and %d more\n", len(runs)-len(shown))
	}
	if len(hits) == 0 {
		fmt.Fprintf(&b, "named     none of the named rows are struck\n")
		return b.String(), nil
	}
	for _, hit := range hits {
		places := make([]string, 0, len(hit.At))
		for _, at := range hit.At {
			places = append(places, fmt.Sprintf("%d", at))
		}
		fmt.Fprintf(&b, "named     %s %s at row %s\n", hit.Name, hit.Row, strings.Join(places, ", "))
	}
	return b.String(), nil
}

// RenderNamed prints the named rows of a stage.
func RenderNamed(stage int) (string, error) {
	named, err := Named(stage)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "stage     %d bells\n", stage)
	fmt.Fprintf(&b, "%-12s %s\n", "name", "row")
	for _, held := range named {
		fmt.Fprintf(&b, "%-12s %s\n", held.Name, held.Row)
	}
	return b.String(), nil
}
