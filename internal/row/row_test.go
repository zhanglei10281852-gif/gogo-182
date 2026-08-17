package row

import (
	"strings"
	"testing"
)

func TestBellSymbols(t *testing.T) {
	for bell, want := range map[Bell]string{1: "1", 9: "9", 10: "0", 11: "E", 12: "T"} {
		if got := bell.String(); got != want {
			t.Errorf("bell %d writes as %q, want %q", bell, got, want)
		}
		read, err := ParseBell(rune(want[0]))
		if err != nil || read != bell {
			t.Errorf("%q reads as %d err=%v, want %d", want, read, err, bell)
		}
	}
	if got := Bell(0).String(); got != "?" {
		t.Errorf("a bell of nought writes as %q", got)
	}
	if _, err := ParseBell('z'); err == nil {
		t.Errorf("z was read as a bell")
	}
}

func TestParseARow(t *testing.T) {
	r, err := Parse("13524")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if r.Stage() != 5 || r.String() != "13524" {
		t.Fatalf("stage=%d row=%s", r.Stage(), r)
	}
	for place, want := range map[int]Bell{1: 1, 2: 3, 3: 5, 4: 2, 5: 4} {
		if got := r.At(place); got != want {
			t.Errorf("place %d holds the %s, want the %s", place, got, want)
		}
	}
	for bell, want := range map[Bell]int{1: 1, 2: 4, 3: 2, 4: 5, 5: 3} {
		if got := r.PlaceOf(bell); got != want {
			t.Errorf("the %s strikes in place %d, want %d", bell, got, want)
		}
	}
	if r.At(0) != 0 || r.At(6) != 0 || r.PlaceOf(9) != 0 {
		t.Fatalf("a place or bell that is not there came back as something")
	}
	// A twelve bell row uses the extra symbols.
	long, err := Parse("1234567890ET")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if long.Stage() != 12 || !long.IsRounds() {
		t.Fatalf("stage=%d rounds=%v", long.Stage(), long.IsRounds())
	}
	if got := long.At(12); got != 12 {
		t.Fatalf("the last place holds the %s", got)
	}
	spaced, err := Parse("  12345  ")
	if err != nil || spaced.String() != "12345" {
		t.Fatalf("surrounding space was not trimmed: %s err=%v", spaced, err)
	}
}

func TestParseRefusesWhatIsNotARow(t *testing.T) {
	cases := []struct {
		name string
		text string
		want string
	}{
		{"nothing", "  ", "no row to read"},
		{"a bell twice", "12234", "has the 2 in it twice"},
		{"a bell too high", "12346", "has the 6 in it and is only 5 bells long"},
		{"too few bells", "12", "is 2 bells"},
		{"too many bells", "1234567890ETA", "is not a bell"},
		{"not a bell at all", "123z", "is not a bell"},
	}
	for _, c := range cases {
		_, err := Parse(c.text)
		if err == nil {
			t.Errorf("%s: no error", c.name)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want it to mention %q", c.name, err, c.want)
		}
	}
}

func TestRoundsAndBackrounds(t *testing.T) {
	for stage, want := range map[int]string{4: "1234", 6: "123456", 12: "1234567890ET"} {
		rounds, err := Rounds(stage)
		if err != nil {
			t.Fatalf("Rounds(%d): %v", stage, err)
		}
		if rounds.String() != want || !rounds.IsRounds() {
			t.Fatalf("Rounds(%d)=%s", stage, rounds)
		}
	}
	for stage, want := range map[int]string{4: "4321", 5: "54321", 8: "87654321"} {
		back, err := Backrounds(stage)
		if err != nil {
			t.Fatalf("Backrounds(%d): %v", stage, err)
		}
		if back.String() != want || back.IsRounds() {
			t.Fatalf("Backrounds(%d)=%s", stage, back)
		}
	}
	for _, stage := range []int{0, 2, 13, -1} {
		if _, err := Rounds(stage); err == nil {
			t.Errorf("a stage of %d was accepted", stage)
		}
	}
}

func TestBellsBelongToTheCaller(t *testing.T) {
	r, err := Parse("13524")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	mine := r.Bells()
	mine[0] = 9
	if r.String() != "13524" {
		t.Fatalf("writing into the bells changed the row: %s", r)
	}
	one, two := r.Bells(), r.Bells()
	one[1] = 9
	if two[1] == 9 {
		t.Fatalf("two readers share one slice")
	}
}

func TestTransposeAndInverse(t *testing.T) {
	rounds, err := Rounds(4)
	if err != nil {
		t.Fatalf("Rounds: %v", err)
	}
	head, err := Parse("1342")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	// Rounds carries anything on to itself.
	got, err := rounds.Transpose(head)
	if err != nil {
		t.Fatalf("Transpose: %v", err)
	}
	if !got.Equal(head) {
		t.Fatalf("rounds through %s gives %s", head, got)
	}
	got, err = head.Transpose(rounds)
	if err != nil {
		t.Fatalf("Transpose: %v", err)
	}
	if !got.Equal(head) {
		t.Fatalf("%s through rounds gives %s", head, got)
	}
	// A row through its own inverse comes home.
	got, err = head.Transpose(head.Inverse())
	if err != nil {
		t.Fatalf("Transpose: %v", err)
	}
	if !got.IsRounds() {
		t.Fatalf("%s through its inverse gives %s, want rounds", head, got)
	}
	if got := head.Inverse().String(); got != "1423" {
		t.Fatalf("the inverse of 1342 is %s, want 1423", got)
	}
	if got := head.Inverse().Inverse(); !got.Equal(head) {
		t.Fatalf("inverting twice gives %s", got)
	}
	// Two rows of different stages cannot be put together.
	six, err := Rounds(6)
	if err != nil {
		t.Fatalf("Rounds: %v", err)
	}
	if _, err := head.Transpose(six); err == nil {
		t.Fatalf("four bells and six bells were put together")
	}
}

func TestOrder(t *testing.T) {
	cases := map[string]int{
		"1234":         1,
		"1342":         3,
		"1423":         3,
		"2143":         2,
		"135264":       5,
		"123456":       1,
		"12345678":     1,
		"13527486":     7,
		"1234567890ET": 1,
	}
	for text, want := range cases {
		r, err := Parse(text)
		if err != nil {
			t.Fatalf("Parse %q: %v", text, err)
		}
		if got := r.Order(); got != want {
			t.Errorf("the order of %s is %d, want %d", text, got, want)
		}
	}
	// Applying a row its own order many times comes home and no sooner.
	r, err := Parse("135264")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	held := r
	for n := 1; n < r.Order(); n++ {
		if held.IsRounds() {
			t.Fatalf("%s came home after %d, before its order of %d", r, n, r.Order())
		}
		held, err = held.Transpose(r)
		if err != nil {
			t.Fatalf("Transpose: %v", err)
		}
	}
	if !held.IsRounds() {
		t.Fatalf("%s did not come home after %d applications", r, r.Order())
	}
}

func TestCompareAndSort(t *testing.T) {
	texts := []string{"1342", "1234", "4321", "2143", "1324"}
	rows := make([]Row, 0, len(texts))
	for _, text := range texts {
		r, err := Parse(text)
		if err != nil {
			t.Fatalf("Parse %q: %v", text, err)
		}
		rows = append(rows, r)
	}
	SortRows(rows)
	var got []string
	for _, r := range rows {
		got = append(got, r.String())
	}
	if want := "1234,1324,1342,2143,4321"; strings.Join(got, ",") != want {
		t.Fatalf("sorted to %q, want %q", strings.Join(got, ","), want)
	}
	if Compare(rows[0], rows[0]) != 0 {
		t.Fatalf("a row does not compare equal to itself")
	}
	four, _ := Parse("1234")
	six, _ := Parse("123456")
	if Compare(four, six) >= 0 {
		t.Fatalf("four bells does not sort before six")
	}
	if four.Equal(six) {
		t.Fatalf("rows of different stages compared equal")
	}
}

func TestJoin(t *testing.T) {
	rows := make([]Row, 0, 3)
	for _, text := range []string{"1234", "2143", "2413"} {
		r, err := Parse(text)
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		rows = append(rows, r)
	}
	if got, want := Join(rows, 2), "1234 2143\n2413\n"; got != want {
		t.Fatalf("Join gave %q, want %q", got, want)
	}
	if got, want := Join(rows, 0), "1234\n2143\n2413\n"; got != want {
		t.Fatalf("Join with no width gave %q, want %q", got, want)
	}
}

func TestNew(t *testing.T) {
	r, err := New([]Bell{2, 1, 4, 3})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if r.String() != "2143" {
		t.Fatalf("New gave %s", r)
	}
	if _, err := New([]Bell{1, 1, 2, 3}); err == nil {
		t.Fatalf("a repeated bell was accepted")
	}
}
