// Package report lays out rows for reading.
//
// A course of rows is unreadable as a wall of figures, so it is numbered and
// broken at the lead ends, which is where a ringer looks. A bell's line is drawn
// as well as listed, because the shape of it is the thing a ringer learns and a
// column of numbers is not a shape.
package report

import (
	"fmt"
	"strings"

	"bellcast/internal/method"
	"bellcast/internal/row"
)

// Rows prints rows one to a line, numbered from one.
func Rows(rows []row.Row) string {
	var b strings.Builder
	width := len(fmt.Sprintf("%d", len(rows)))
	for at, held := range rows {
		fmt.Fprintf(&b, "%*d  %s\n", width, at+1, held)
	}
	return b.String()
}

// Course prints rows numbered and broken at each lead end, with the lead head of
// the next lead marked, which is how a course is written out on paper.
func Course(m *method.Method, rows []row.Row) string {
	var b strings.Builder
	rounds, err := row.Rounds(m.Stage())
	if err != nil {
		return Rows(rows)
	}
	length := m.LeadLength()
	width := len(fmt.Sprintf("%d", len(rows)))
	fmt.Fprintf(&b, "%*s  %s\n", width, "0", rounds)
	for at, held := range rows {
		mark := ""
		if (at+1)%length == 0 {
			mark = "   <- lead head"
		}
		fmt.Fprintf(&b, "%*d  %s%s\n", width, at+1, held, mark)
	}
	return b.String()
}

// Line prints the path of one bell: the place it strikes in at each row, and the
// same thing drawn so that the shape of it can be seen.
func Line(m *method.Method, bell row.Bell, rows []row.Row) string {
	path := m.Path(bell, rows)
	var b strings.Builder
	fmt.Fprintf(&b, "bell      %s\n", bell)
	fmt.Fprintf(&b, "rows      %d\n", len(rows))
	fmt.Fprintf(&b, "path      %s\n", places(path))
	fmt.Fprintf(&b, "line\n")
	width := len(fmt.Sprintf("%d", len(rows)))
	for at, place := range path {
		fmt.Fprintf(&b, "%*d  ", width, at+1)
		for column := 1; column <= m.Stage(); column++ {
			if column == place {
				b.WriteString(bell.String())
			} else {
				b.WriteByte('.')
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// places writes a path as the list of places it passes through.
func places(path []int) string {
	parts := make([]string, 0, len(path))
	for _, place := range path {
		parts = append(parts, row.Bell(place).String())
	}
	if len(parts) == 0 {
		return "(none)"
	}
	return strings.Join(parts, " ")
}

// LeadHeads prints the head of each lead of a plain course.
func LeadHeads(heads []row.Row) string {
	var b strings.Builder
	fmt.Fprintf(&b, "leads     %d\n", len(heads))
	for at, head := range heads {
		fmt.Fprintf(&b, "%-6d %s\n", at+1, head)
	}
	return b.String()
}
