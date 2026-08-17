package cli

import (
	"bytes"
	"strings"
	"testing"
)

func run(args ...string) (string, string, int) {
	var out, errs bytes.Buffer
	code := Run(args, &out, &errs)
	return out.String(), errs.String(), code
}

func TestMethodsCommand(t *testing.T) {
	out, _, code := run("methods")
	if code != ExitOK {
		t.Fatalf("exit %d", code)
	}
	for _, want := range []string{"plainbob4", "plainbob6", "plainbob8", "grandsire5",
		"cambridge6", "original4", "plainbob6bad"} {
		if !strings.Contains(out, want) {
			t.Fatalf("the list says nothing about %q:\n%s", want, out)
		}
	}
	if _, _, code := run("methods", "extra"); code != ExitUsage {
		t.Fatalf("an argument to methods gave exit %d", code)
	}
}

func TestMethodCommand(t *testing.T) {
	out, _, code := run("method", "-method", "plainbob6")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{
		"method    Plain Bob Minor",
		"stage     6 bells",
		"written   x.16.x.16.x.16.x.16.x.16.x.12",
		"lead      12 rows",
		"call      bob (b) 14",
		"hunt      1",
		"course    5 leads, 60 rows",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("the method report says nothing about %q:\n%s", want, out)
		}
	}
	// A principle carries no call and nothing hunts plainly through its short lead.
	out, _, code = run("method", "-method", "original4")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	if !strings.Contains(out, "carries no standard call") {
		t.Fatalf("the report does not say it has no call:\n%s", out)
	}
	if !strings.Contains(out, "hunt      no bell hunts plainly") {
		t.Fatalf("the report claims a hunt bell:\n%s", out)
	}
}

func TestCourseAndHeadsCommands(t *testing.T) {
	out, _, code := run("course", "-method", "plainbob4")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{"course    24 rows", " 0  1234", " 8  1342   <- lead head",
		"24  1234   <- lead head"} {
		if !strings.Contains(out, want) {
			t.Fatalf("the course says nothing about %q:\n%s", want, out)
		}
	}
	out, _, code = run("heads", "-method", "plainbob6")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{"leads     5", "1      123456", "5      142635"} {
		if !strings.Contains(out, want) {
			t.Fatalf("the lead heads say nothing about %q:\n%s", want, out)
		}
	}
}

func TestLineCommand(t *testing.T) {
	out, _, code := run("line", "-method", "plainbob4", "-bell", "1")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{
		"bell      1",
		"path      2 3 4 4 3 2 1 1 2 3 4 4 3 2 1 1 2 3 4 4 3 2 1 1",
		" 1  .1..",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("the line says nothing about %q:\n%s", want, out)
		}
	}
	// The line can be followed through a touch as well as a plain course.
	out, _, code = run("line", "-method", "plainbob6", "-bell", "2", "-calls", "bbb")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	if !strings.Contains(out, "rows      36") {
		t.Fatalf("the line was not followed through the touch:\n%s", out)
	}
	if _, _, code := run("line", "-method", "plainbob4", "-bell", "9"); code != ExitUsage {
		t.Fatalf("a bell that is not there gave exit %d", code)
	}
	if _, _, code := run("line", "-method", "plainbob4", "-bell", "0"); code != ExitUsage {
		t.Fatalf("bell nought gave exit %d", code)
	}
}

func TestTouchCommand(t *testing.T) {
	out, _, code := run("touch", "-method", "plainbob6", "-calls", "bbb")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{
		"touch     Plain Bob Minor",
		"called    bbb",
		"length    36 rows in 3 leads",
		"1      bob      14         123456         123564",
		"round     the touch comes round after 36 rows",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("the touch says nothing about %q:\n%s", want, out)
		}
	}
	// With no calls given, the plain course is rung.
	plain, _, code := run("touch", "-method", "plainbob6")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, plain)
	}
	if !strings.Contains(plain, "called    ppppp") || !strings.Contains(plain, "length    60 rows in 5 leads") {
		t.Fatalf("the plain course was not rung:\n%s", plain)
	}

	// A touch that does not come round is a finding, not a success.
	short, _, code := run("touch", "-method", "plainbob5", "-calls", "ppbppbppb")
	if code != ExitProblem {
		t.Fatalf("exit %d: %s", code, short)
	}
	if !strings.Contains(short, "does not come round; it finishes on 14532") {
		t.Fatalf("the touch does not say where it finished:\n%s", short)
	}
}

func TestTruthCommand(t *testing.T) {
	out, _, code := run("truth", "-method", "plainbob6")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{
		"rows      60 struck, 60 of them different",
		"verdict   the touch is true; no row is rung twice",
		"finish    the last row rung is 123456",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("the truth report says nothing about %q:\n%s", want, out)
		}
	}
	// A course rung twice over is false, and the report says where the repeats are.
	false2, _, code := run("truth", "-method", "plainbob4", "-calls", "pppppp")
	if code != ExitProblem {
		t.Fatalf("exit %d: %s", code, false2)
	}
	for _, want := range []string{
		"rows      48 struck, 24 of them different",
		"repeats   24 rows are rung more than once",
		"1234 rung 2 times, at rows 24, 48",
		"the touch is false and cannot be rung",
		"finish    the last row rung is 1234",
	} {
		if !strings.Contains(false2, want) {
			t.Fatalf("the truth report says nothing about %q:\n%s", want, false2)
		}
	}
}

func TestMusicCommand(t *testing.T) {
	out, _, code := run("music", "-method", "plainbob8")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{
		"music     runs of 4 bells or more, in 112 rows",
		"runs      18 in all, 9 at the front and 9 at the back",
		"named     rounds 12345678 at row 112",
		"named     backrounds 87654321 at row 8",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("the music report says nothing about %q:\n%s", want, out)
		}
	}
	// A longer run asked for finds fewer of them.
	longer, _, code := run("music", "-method", "plainbob8", "-runs", "6")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, longer)
	}
	if !strings.Contains(longer, "runs of 6 bells or more") {
		t.Fatalf("the limit was not used:\n%s", longer)
	}
	if _, _, code := run("music", "-method", "plainbob8", "-runs", "1"); code != ExitUsage {
		t.Fatalf("a run of one gave exit %d", code)
	}
}

func TestNamedCommand(t *testing.T) {
	cases := map[string][]string{
		"4": {"rounds       1234", "backrounds   4321", "queens       1324", "tittums      1324"},
		"6": {"rounds       123456", "backrounds   654321", "queens       135246", "tittums      142536"},
		"8": {"rounds       12345678", "backrounds   87654321", "queens       13572468", "tittums      15263748"},
	}
	for stage, wants := range cases {
		out, _, code := run("named", "-stage", stage)
		if code != ExitOK {
			t.Fatalf("stage %s: exit %d: %s", stage, code, out)
		}
		for _, want := range wants {
			if !strings.Contains(out, want) {
				t.Fatalf("stage %s says nothing about %q:\n%s", stage, want, out)
			}
		}
	}
	if _, _, code := run("named"); code != ExitUsage {
		t.Fatalf("named with no stage gave exit %d", code)
	}
	if _, _, code := run("named", "-stage", "99"); code != ExitUsage {
		t.Fatalf("named at stage 99 gave exit %d", code)
	}
}

func TestCheckCommand(t *testing.T) {
	out, _, code := run("check", "-method", "plainbob4")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{
		"method    Plain Bob Minimus",
		"touch     Plain Bob Minimus",
		"rows      24 struck, 24 of them different",
		"music     runs of 4 bells or more, in 24 rows",
		"bell      1",
		"round     the touch comes round",
		"order     the rows are in the order they were rung",
		"verdict   the method rings, the touch comes round and it is true",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("the check says nothing about %q:\n%s", want, out)
		}
	}
	// The sections come in the order the work is done in.
	summary := strings.Index(out, "method    Plain Bob Minimus")
	rung := strings.Index(out, "touch     Plain Bob Minimus")
	rows := strings.Index(out, "rows      24 struck")
	order := strings.Index(out, "order     the rows are")
	verdict := strings.Index(out, "verdict   the method rings")
	if !(summary < rung && rung < rows && rows < order && order < verdict) {
		t.Fatalf("the sections are out of order: %d %d %d %d %d",
			summary, rung, rows, order, verdict)
	}

	// A false touch is a finding, and the rows are still in the order they were rung.
	bad, _, code := run("check", "-method", "plainbob4", "-calls", "pppppp")
	if code != ExitProblem {
		t.Fatalf("exit %d: %s", code, bad)
	}
	if !strings.Contains(bad, "the touch is false and cannot be rung") {
		t.Fatalf("the check does not call it false:\n%s", bad)
	}
	if !strings.Contains(bad, "order     the rows are in the order they were rung") {
		t.Fatalf("the rows were disturbed:\n%s", bad)
	}
	if !strings.Contains(bad, "verdict   one thing is wrong with this touch") {
		t.Fatalf("the verdict reads wrong:\n%s", bad)
	}
	// A touch that is both false and does not come round is two things wrong.
	worse, _, code := run("check", "-method", "plainbob4", "-calls", "bbbb")
	if code != ExitProblem {
		t.Fatalf("exit %d: %s", code, worse)
	}
	if !strings.Contains(worse, "verdict   ") {
		t.Fatalf("no verdict:\n%s", worse)
	}
}

func TestAMistypedMethodIsRefusedAsAMethod(t *testing.T) {
	for _, command := range []string{"method", "course", "heads", "line", "touch", "truth", "music", "check"} {
		out, errs, code := run(command, "-method", "plainbob6bad")
		if code != ExitProblem {
			t.Fatalf("%s gave exit %d\nout: %s\nerr: %s", command, code, out, errs)
		}
		if !strings.Contains(out, "leaves 1 bells") {
			t.Fatalf("%s does not say what is wrong with the method:\n%s", command, out)
		}
		if errs != "" {
			t.Fatalf("%s wrote to the error stream: %s", command, errs)
		}
	}
	// A method that is not on the shelf is a different matter and is a usage error.
	out, errs, code := run("check", "-method", "stedman7")
	if code != ExitUsage {
		t.Fatalf("exit %d: %s", code, out)
	}
	if !strings.Contains(errs, "there is no method called") {
		t.Fatalf("the complaint reads %q", errs)
	}
}

func TestNotationTypedIn(t *testing.T) {
	out, _, code := run("method", "-notation", "&-16-16-16,12", "-stage", "6")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{
		"name      (typed in)",
		"written   x.16.x.16.x.16.x.16.x.16.x.12",
		"lead      12 rows",
		"carries no standard call",
		"course    5 leads, 60 rows",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("the typed-in method says nothing about %q:\n%s", want, out)
		}
	}
	// It rings, and its plain course is true.
	out, _, code = run("truth", "-notation", "&-16-16-16,12", "-stage", "6")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	if !strings.Contains(out, "rows      60 struck, 60 of them different") {
		t.Fatalf("the typed-in course did not ring:\n%s", out)
	}
	// Notation that cannot be rung is refused as a method.
	out, _, code = run("method", "-notation", "&-16-13-16,12", "-stage", "6")
	if code != ExitProblem {
		t.Fatalf("exit %d: %s", code, out)
	}
	if !strings.Contains(out, "leaves 1 bells") {
		t.Fatalf("the complaint reads %q", out)
	}
}

func TestUsageErrors(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"nothing at all", nil},
		{"an unknown command", []string{"ring"}},
		{"an unknown option", []string{"method", "-methods", "plainbob6"}},
		{"a stray argument", []string{"method", "plainbob6"}},
		{"no source", []string{"method"}},
		{"both sources", []string{"method", "-method", "plainbob6", "-notation", "&-16,12"}},
		{"notation with no stage", []string{"method", "-notation", "&-16-16-16,12"}},
		{"a method that is not on the shelf", []string{"course", "-method", "stedman7"}},
	}
	for _, c := range cases {
		out, errs, code := run(c.args...)
		if code != ExitUsage {
			t.Errorf("%s: exit %d\nout: %s\nerr: %s", c.name, code, out, errs)
		}
	}
	out, _, code := run("help")
	if code != ExitOK || !strings.Contains(out, "read a method, ring a touch") {
		t.Fatalf("help gave exit %d: %s", code, out)
	}
	if !strings.Contains(out, "p for a plain lead") {
		t.Fatalf("the help does not say what a plain lead is called:\n%s", out)
	}
	if !strings.Contains(out, "4 by default") {
		t.Fatalf("the help does not quote the default run length:\n%s", out)
	}
	for _, flag := range []string{"-h", "-help", "--help"} {
		if _, _, code := run(flag); code != ExitOK {
			t.Errorf("%s gave exit %d", flag, code)
		}
	}
}
