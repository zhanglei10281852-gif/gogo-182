package report

import (
	"strings"
	"testing"

	"bellcast/internal/library"
	"bellcast/internal/method"
	"bellcast/internal/row"
)

func load(t *testing.T, name string) *method.Method {
	t.Helper()
	m, err := library.Load(name)
	if err != nil {
		t.Fatalf("load %s: %v", name, err)
	}
	return m
}

func course(t *testing.T, name string) (*method.Method, []row.Row) {
	t.Helper()
	m := load(t, name)
	rows, err := m.PlainCourse()
	if err != nil {
		t.Fatalf("PlainCourse %s: %v", name, err)
	}
	return m, rows
}

func TestRows(t *testing.T) {
	_, rows := course(t, "plainbob4")
	text := Rows(rows)
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	if len(lines) != 24 {
		t.Fatalf("%d lines for 24 rows", len(lines))
	}
	if lines[0] != " 1  2143" {
		t.Fatalf("the first line is %q", lines[0])
	}
	if lines[23] != "24  1234" {
		t.Fatalf("the last line is %q", lines[23])
	}
}

func TestCourseBreaksAtTheLeadEnds(t *testing.T) {
	m, rows := course(t, "plainbob4")
	text := Course(m, rows)
	for _, want := range []string{
		" 0  1234",
		" 1  2143",
		" 8  1342   <- lead head",
		"16  1423   <- lead head",
		"24  1234   <- lead head",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("the course says nothing about %q:\n%s", want, text)
		}
	}
	if got := strings.Count(text, "<- lead head"); got != 3 {
		t.Fatalf("%d lead heads marked, want 3", got)
	}
	// The rows that are not lead heads are not marked.
	if strings.Contains(text, " 7  1324   <- lead head") {
		t.Fatalf("row 7 was marked as a lead head:\n%s", text)
	}
}

func TestLineDrawsThePathOfOneBell(t *testing.T) {
	m, rows := course(t, "plainbob4")
	text := Line(m, 1, rows)
	for _, want := range []string{
		"bell      1",
		"rows      24",
		"path      2 3 4 4 3 2 1 1 2 3 4 4 3 2 1 1 2 3 4 4 3 2 1 1",
		" 1  .1..",
		" 3  ...1",
		" 7  1...",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("the line says nothing about %q:\n%s", want, text)
		}
	}
	// Every drawn line has exactly one mark on it, in the place the bell struck.
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	drawn := 0
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) != 2 || len(fields[1]) != m.Stage() {
			continue
		}
		if strings.Count(fields[1], "1") != 1 {
			t.Fatalf("the drawn line %q does not have one mark on it", fields[1])
		}
		drawn++
	}
	if drawn != 24 {
		t.Fatalf("%d lines drawn for 24 rows", drawn)
	}
	// A bell that is not the treble is drawn with its own figure.
	text = Line(m, 3, rows)
	if !strings.Contains(text, "bell      3") {
		t.Fatalf("the third's line does not name it:\n%s", text)
	}
	if strings.Contains(text, ".1..") {
		t.Fatalf("the third's line is drawn with the treble's figure:\n%s", text)
	}
}

func TestLeadHeads(t *testing.T) {
	m := load(t, "plainbob6")
	heads, err := m.LeadHeads()
	if err != nil {
		t.Fatalf("LeadHeads: %v", err)
	}
	text := LeadHeads(heads)
	for _, want := range []string{
		"leads     5",
		"1      123456",
		"5      142635",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("the lead heads say nothing about %q:\n%s", want, text)
		}
	}
}
