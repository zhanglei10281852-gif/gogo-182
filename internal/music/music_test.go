package music

import (
	"strings"
	"testing"

	"bellcast/internal/row"
)

func parse(t *testing.T, texts ...string) []row.Row {
	t.Helper()
	rows := make([]row.Row, 0, len(texts))
	for _, text := range texts {
		r, err := row.Parse(text)
		if err != nil {
			t.Fatalf("Parse %q: %v", text, err)
		}
		rows = append(rows, r)
	}
	return rows
}

func TestRunsAtTheFrontAndTheBack(t *testing.T) {
	rows := parse(t,
		"12345678", // eight up, front and back
		"87654321", // eight down, front and back
		"32145678", // four up at the back
		"12346587", // four up at the front
		"21436587", // nothing
		"56781234", // four up at the front and four up at the back
	)
	runs := Runs(rows, 4)
	got := make([]string, 0, len(runs))
	for _, run := range runs {
		got = append(got, run.String())
	}
	want := []string{
		"row 1: 12345678, 8 bells up at the front",
		"row 1: 12345678, 4 bells up at the back",
		"row 2: 87654321, 8 bells down at the front",
		"row 2: 87654321, 4 bells down at the back",
		"row 3: 32145678, 4 bells up at the back",
		"row 4: 12346587, 4 bells up at the front",
		"row 6: 56781234, 4 bells up at the front",
		"row 6: 56781234, 4 bells up at the back",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("the runs are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for _, run := range runs {
		if run.Length < 4 {
			t.Fatalf("a run of %d was counted with a limit of four", run.Length)
		}
		if run.Front != (run.Where() == "front") || run.Up != (run.Direction() == "up") {
			t.Fatalf("%+v describes itself as %s %s", run, run.Direction(), run.Where())
		}
	}
	// A longer run asked for finds fewer of them: only the two eight-bell rows are
	// left, each with a run at the front and one at the back.
	if got := len(Runs(rows, 6)); got != 4 {
		t.Fatalf("%d runs of six or more, want 4", got)
	}
	// A run as long as the row itself is at the front and at the back at once, so
	// each of those two rows is counted twice over.
	if got := len(Runs(rows, 8)); got != 4 {
		t.Fatalf("%d runs of eight, want 4", got)
	}
	if got := len(Runs(rows, 9)); got != 0 {
		t.Fatalf("%d runs of nine on eight bells", got)
	}
	if got := len(Runs(rows, 1)); got != 0 {
		t.Fatalf("%d runs of one", got)
	}
}

func TestQueens(t *testing.T) {
	cases := map[int]string{
		4: "1324",
		5: "13524",
		6: "135246",
		7: "1357246",
		8: "13572468",
	}
	for stage, want := range cases {
		got, err := Queens(stage)
		if err != nil {
			t.Fatalf("Queens(%d): %v", stage, err)
		}
		if got.String() != want {
			t.Errorf("Queens(%d)=%s, want %s", stage, got, want)
		}
	}
	if _, err := Queens(2); err == nil {
		t.Errorf("Queens(2) was accepted")
	}
}

// TestTittumsOnAnEvenStage covers the named row that has to be built rather than
// written out. Tittums pairs each bell of the lower half with its partner in the
// upper half, one from each in turn, so on eight bells the halves are 1234 and
// 5678 and the row is 15263748.
func TestTittumsOnAnEvenStage(t *testing.T) {
	cases := map[int]string{
		4:  "1324",
		6:  "142536",
		8:  "15263748",
		10: "1627384950",
		12: "172839405E6T",
	}
	for stage, want := range cases {
		got, err := Tittums(stage)
		if err != nil {
			t.Fatalf("Tittums(%d): %v", stage, err)
		}
		if got.String() != want {
			t.Errorf("Tittums(%d)=%s, want %s", stage, got, want)
		}
		// Reading it off, the bells come alternately from the lower half and the
		// upper half, and each half is used once through.
		half := (stage + 1) / 2
		for place := 1; place <= stage; place++ {
			low := int(got.At(place)) <= half
			if low != (place%2 == 1) {
				t.Fatalf("Tittums(%d)=%s: place %d holds the %s, which is in the %s half",
					stage, got, place, got.At(place), sideOf(low))
			}
		}
	}
	if _, err := Tittums(13); err == nil {
		t.Errorf("Tittums(13) was accepted")
	}
}

func sideOf(low bool) string {
	if low {
		return "lower"
	}
	return "upper"
}

func TestNamedOnEvenStages(t *testing.T) {
	cases := map[int][]string{
		4: {"rounds 1234", "backrounds 4321", "queens 1324", "tittums 1324"},
		6: {"rounds 123456", "backrounds 654321", "queens 135246", "tittums 142536"},
		8: {"rounds 12345678", "backrounds 87654321", "queens 13572468", "tittums 15263748"},
	}
	for stage, want := range cases {
		named, err := Named(stage)
		if err != nil {
			t.Fatalf("Named(%d): %v", stage, err)
		}
		if len(named) != 4 {
			t.Fatalf("Named(%d) gave %d rows, want 4", stage, len(named))
		}
		got := make([]string, 0, 4)
		for _, held := range named {
			got = append(got, held.Name+" "+held.Row.String())
			if held.Row.Stage() != stage {
				t.Fatalf("%s at stage %d is %s", held.Name, stage, held.Row)
			}
		}
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("Named(%d) gave %q, want %q", stage, strings.Join(got, ","), strings.Join(want, ","))
		}
		text, err := RenderNamed(stage)
		if err != nil {
			t.Fatalf("RenderNamed(%d): %v", stage, err)
		}
		for _, held := range named {
			if !strings.Contains(text, held.Name) || !strings.Contains(text, held.Row.String()) {
				t.Fatalf("RenderNamed(%d) says nothing about %s:\n%s", stage, held.Name, text)
			}
		}
	}
	if _, err := Named(2); err == nil {
		t.Errorf("Named(2) was accepted")
	}
	if _, err := RenderNamed(99); err == nil {
		t.Errorf("RenderNamed(99) was accepted")
	}
}

func TestFindAndReport(t *testing.T) {
	rows := parse(t,
		"87654321", // backrounds
		"21436587",
		"15263748", // tittums
		"13572468", // queens
		"21436587",
		"12345678", // rounds
	)
	hits, err := Find(rows, 8)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	if len(hits) != 4 {
		t.Fatalf("%d named rows found, want 4: %+v", len(hits), hits)
	}
	want := map[string]int{"rounds": 6, "backrounds": 1, "queens": 4, "tittums": 3}
	for _, hit := range hits {
		at, ok := want[hit.Name]
		if !ok {
			t.Fatalf("%s was not looked for", hit.Name)
		}
		if len(hit.At) != 1 || hit.At[0] != at {
			t.Fatalf("%s was found at %v, want row %d", hit.Name, hit.At, at)
		}
	}
	text, err := Report(rows, 8, 4)
	if err != nil {
		t.Fatalf("Report: %v", err)
	}
	for _, want := range []string{
		"music     runs of 4 bells or more, in 6 rows",
		"named     rounds 12345678 at row 6",
		"named     backrounds 87654321 at row 1",
		"named     queens 13572468 at row 4",
		"named     tittums 15263748 at row 3",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("the report says nothing about %q:\n%s", want, text)
		}
	}

	// A stretch of rows with no named row in it says so.
	plain := parse(t, "21436587", "24163857", "42618375")
	text, err = Report(plain, 8, 4)
	if err != nil {
		t.Fatalf("Report: %v", err)
	}
	if !strings.Contains(text, "named     none of the named rows are struck") {
		t.Fatalf("the report claims a named row:\n%s", text)
	}
	if _, err := Report(plain, 99, 4); err == nil {
		t.Fatalf("a report at stage 99 was accepted")
	}
}
