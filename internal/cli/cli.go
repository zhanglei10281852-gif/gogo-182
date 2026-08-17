// Package cli is the command line of the tool.
//
// The commands follow the order a composition is worked out in: read the method,
// ring its plain course, follow one bell through it, ring a touch with calls in
// it, check the touch is true, and count what music it holds. check runs the lot.
//
// Three exit codes are used. Nought is success. One means the command was
// understood and carried out, and the answer is that something is wrong with the
// method or the touch. Two means the command line itself was not understood.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"bellcast/internal/library"
	"bellcast/internal/method"
	"bellcast/internal/music"
	"bellcast/internal/report"
	"bellcast/internal/row"
	"bellcast/internal/touch"
	"bellcast/internal/truth"
)

// The exit codes the tool uses.
const (
	ExitOK      = 0
	ExitProblem = 1
	ExitUsage   = 2
)

const usage = `bellcast - read a method, ring a touch of it, and check what it comes to

usage: bellcast <command> [options]

commands
  method    describe a method and write its place notation out in full
  course    ring the plain course and print the rows
  heads     print the head of each lead of the plain course
  line      follow one bell through the rows
  touch     ring a touch, one letter per lead, and say whether it comes round
  truth     say whether the rows are true, that is whether any row is rung twice
  music     count the runs and the named rows
  named     print the named rows at a stage
  check     run the lot on one method or touch
  methods   list the methods that ship with the tool
  help      print this text

where the method comes from
  -method NAME    use a method that ships with the tool
  -notation NOT   place notation typed in by hand
  -stage N        the stage the notation is on, needed with -notation

options
  -calls LETTERS  what is called at each lead end, %c for a plain lead (touch, truth, music, check)
  -bell B         which bell to follow (line)
  -runs N         the shortest run to count as music, %d by default (music, check)
  -stage N        the stage (named)

exit codes
  0 the command succeeded
  1 the command ran and found something wrong with the method or the touch
  2 the command line was not understood
`

func usageText() string { return fmt.Sprintf(usage, touch.Plain, music.RunLength) }

// Run carries out one command line and answers with the exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usageText())
		return ExitUsage
	}
	switch args[0] {
	case "method":
		return methodCmd(args[1:], stdout, stderr)
	case "course":
		return courseCmd(args[1:], stdout, stderr)
	case "heads":
		return headsCmd(args[1:], stdout, stderr)
	case "line":
		return lineCmd(args[1:], stdout, stderr)
	case "touch":
		return touchCmd(args[1:], stdout, stderr)
	case "truth":
		return truthCmd(args[1:], stdout, stderr)
	case "music":
		return musicCmd(args[1:], stdout, stderr)
	case "named":
		return namedCmd(args[1:], stdout, stderr)
	case "check":
		return checkCmd(args[1:], stdout, stderr)
	case "methods":
		if len(args) > 1 {
			fmt.Fprintf(stderr, "bellcast methods takes no arguments\n")
			return ExitUsage
		}
		fmt.Fprint(stdout, library.Catalogue())
		return ExitOK
	case "help", "-h", "-help", "--help":
		fmt.Fprint(stdout, usageText())
		return ExitOK
	default:
		fmt.Fprintf(stderr, "bellcast: %s is not a command\n\n%s", args[0], usageText())
		return ExitUsage
	}
}

// usageError marks a complaint about the command line rather than about a method.
// The two want different exit codes: a method that cannot be rung is an answer,
// not a mistyped command.
type usageError struct{ err error }

func (u usageError) Error() string { return u.err.Error() }
func (u usageError) Unwrap() error { return u.err }

func usagef(format string, a ...any) error {
	return usageError{err: fmt.Errorf(format, a...)}
}

// fail reports an error and answers with the exit code that goes with it.
func fail(stdout, stderr io.Writer, command string, err error) int {
	var u usageError
	if errors.As(err, &u) {
		fmt.Fprintf(stderr, "bellcast %s: %v\n", command, err)
		return ExitUsage
	}
	fmt.Fprintf(stdout, "bellcast %s: %v\n", command, err)
	return ExitProblem
}

// source is where a command is to read its method from.
type source struct {
	name     string
	notation string
	stage    int
}

func (s *source) register(fs *flag.FlagSet) {
	fs.StringVar(&s.name, "method", "", "a method that ships with the tool")
	fs.StringVar(&s.notation, "notation", "", "place notation typed in by hand")
	fs.IntVar(&s.stage, "stage", 0, "the stage the notation is on")
}

func (s *source) load() (*method.Method, error) {
	switch {
	case s.name != "" && s.notation != "":
		return nil, usagef("give either -method or -notation, not both")
	case s.name != "":
		if library.Of(s.name) == nil {
			return nil, usagef("there is no method called %q; the methods are %s",
				s.name, strings.Join(library.Names(), ", "))
		}
		return library.Load(s.name)
	case s.notation != "":
		if s.stage == 0 {
			return nil, usagef("-notation needs -stage to say how many bells it is on")
		}
		// A method typed in by hand carries no calls: nobody has said what a bob
		// would be on it.
		return method.New("(typed in)", fmt.Sprintf("%d bells, %s", s.stage, s.notation),
			s.stage, s.notation, nil)
	default:
		return nil, usagef("nothing to read: give -method %s, or -notation with -stage",
			strings.Join(library.Names(), "|"))
	}
}

// parse runs a flag set and turns a parse failure into the usage exit code.
func parse(fs *flag.FlagSet, args []string, stderr io.Writer) (bool, int) {
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		return false, ExitUsage
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "bellcast %s: %s is not an option\n", fs.Name(), fs.Arg(0))
		return false, ExitUsage
	}
	return true, ExitOK
}

// ring reads the method and rings either the plain course or the touch that was
// asked for.
func ring(src *source, calls string) (*method.Method, *touch.Touch, error) {
	m, err := src.load()
	if err != nil {
		return nil, nil, err
	}
	if calls == "" {
		t, err := touch.PlainCourse(m)
		return m, t, err
	}
	t, err := touch.Build(m, calls)
	return m, t, err
}

func methodCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("method", flag.ContinueOnError)
	var src source
	src.register(fs)
	if ok, code := parse(fs, args, stderr); !ok {
		return code
	}
	m, err := src.load()
	if err != nil {
		return fail(stdout, stderr, "method", err)
	}
	fmt.Fprint(stdout, m.Summary())
	hunt, err := m.HuntBells()
	if err != nil {
		return fail(stdout, stderr, "method", err)
	}
	if len(hunt) == 0 {
		fmt.Fprintf(stdout, "hunt      no bell hunts plainly through a lead\n")
	} else {
		parts := make([]string, 0, len(hunt))
		for _, bell := range hunt {
			parts = append(parts, bell.String())
		}
		fmt.Fprintf(stdout, "hunt      %s\n", strings.Join(parts, ", "))
	}
	heads, err := m.LeadHeads()
	if err != nil {
		return fail(stdout, stderr, "method", err)
	}
	fmt.Fprintf(stdout, "course    %d leads, %d rows\n", len(heads), len(heads)*m.LeadLength())
	return ExitOK
}

func courseCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("course", flag.ContinueOnError)
	var src source
	src.register(fs)
	if ok, code := parse(fs, args, stderr); !ok {
		return code
	}
	m, err := src.load()
	if err != nil {
		return fail(stdout, stderr, "course", err)
	}
	rows, err := m.PlainCourse()
	if err != nil {
		return fail(stdout, stderr, "course", err)
	}
	fmt.Fprintf(stdout, "method    %s\n", m.Title)
	fmt.Fprintf(stdout, "course    %d rows\n", len(rows))
	fmt.Fprint(stdout, report.Course(m, rows))
	return ExitOK
}

func headsCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("heads", flag.ContinueOnError)
	var src source
	src.register(fs)
	if ok, code := parse(fs, args, stderr); !ok {
		return code
	}
	m, err := src.load()
	if err != nil {
		return fail(stdout, stderr, "heads", err)
	}
	heads, err := m.LeadHeads()
	if err != nil {
		return fail(stdout, stderr, "heads", err)
	}
	fmt.Fprintf(stdout, "method    %s\n", m.Title)
	fmt.Fprint(stdout, report.LeadHeads(heads))
	return ExitOK
}

func lineCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("line", flag.ContinueOnError)
	var src source
	src.register(fs)
	bell := fs.Int("bell", 1, "which bell to follow")
	calls := fs.String("calls", "", "what is called at each lead end")
	if ok, code := parse(fs, args, stderr); !ok {
		return code
	}
	m, t, err := ring(&src, *calls)
	if err != nil {
		return fail(stdout, stderr, "line", err)
	}
	if *bell < 1 || *bell > m.Stage() {
		fmt.Fprintf(stderr, "bellcast line: there is no bell %d on %d bells\n", *bell, m.Stage())
		return ExitUsage
	}
	fmt.Fprintf(stdout, "method    %s\n", m.Title)
	fmt.Fprint(stdout, report.Line(m, row.Bell(*bell), t.Rows()))
	return ExitOK
}

func touchCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("touch", flag.ContinueOnError)
	var src source
	src.register(fs)
	calls := fs.String("calls", "", "what is called at each lead end")
	if ok, code := parse(fs, args, stderr); !ok {
		return code
	}
	_, t, err := ring(&src, *calls)
	if err != nil {
		return fail(stdout, stderr, "touch", err)
	}
	fmt.Fprint(stdout, t.Render())
	if !t.ComesRound() {
		return ExitProblem
	}
	return ExitOK
}

func truthCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("truth", flag.ContinueOnError)
	var src source
	src.register(fs)
	calls := fs.String("calls", "", "what is called at each lead end")
	if ok, code := parse(fs, args, stderr); !ok {
		return code
	}
	m, t, err := ring(&src, *calls)
	if err != nil {
		return fail(stdout, stderr, "truth", err)
	}
	rows := t.Rows()
	result := truth.Check(rows)
	fmt.Fprintf(stdout, "method    %s\n", m.Title)
	fmt.Fprintf(stdout, "called    %s\n", t.Called)
	fmt.Fprint(stdout, result.Render())
	fmt.Fprintf(stdout, "finish    the last row rung is %s\n", rows[len(rows)-1])
	if !result.True {
		return ExitProblem
	}
	return ExitOK
}

func musicCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("music", flag.ContinueOnError)
	var src source
	src.register(fs)
	calls := fs.String("calls", "", "what is called at each lead end")
	runs := fs.Int("runs", music.RunLength, "the shortest run to count")
	if ok, code := parse(fs, args, stderr); !ok {
		return code
	}
	if *runs < 2 {
		fmt.Fprintf(stderr, "bellcast music: a run of %d bells is not a run\n", *runs)
		return ExitUsage
	}
	m, t, err := ring(&src, *calls)
	if err != nil {
		return fail(stdout, stderr, "music", err)
	}
	text, err := music.Report(t.Rows(), m.Stage(), *runs)
	if err != nil {
		return fail(stdout, stderr, "music", err)
	}
	fmt.Fprintf(stdout, "method    %s\n", m.Title)
	fmt.Fprint(stdout, text)
	return ExitOK
}

func namedCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("named", flag.ContinueOnError)
	stage := fs.Int("stage", 0, "the stage")
	if ok, code := parse(fs, args, stderr); !ok {
		return code
	}
	if *stage == 0 {
		fmt.Fprintf(stderr, "bellcast named: give -stage to say how many bells\n")
		return ExitUsage
	}
	text, err := music.RenderNamed(*stage)
	if err != nil {
		fmt.Fprintf(stderr, "bellcast named: %v\n", err)
		return ExitUsage
	}
	fmt.Fprint(stdout, text)
	return ExitOK
}

func checkCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	var src source
	src.register(fs)
	calls := fs.String("calls", "", "what is called at each lead end")
	runs := fs.Int("runs", music.RunLength, "the shortest run to count")
	if ok, code := parse(fs, args, stderr); !ok {
		return code
	}
	m, t, err := ring(&src, *calls)
	if err != nil {
		return fail(stdout, stderr, "check", err)
	}
	fmt.Fprint(stdout, m.Summary())
	fmt.Fprintf(stdout, "\n")
	fmt.Fprint(stdout, t.Render())
	fmt.Fprintf(stdout, "\n")

	rows := t.Rows()
	result := truth.Check(rows)
	fmt.Fprint(stdout, result.Render())
	fmt.Fprintf(stdout, "\n")

	text, err := music.Report(rows, m.Stage(), *runs)
	if err != nil {
		return fail(stdout, stderr, "check", err)
	}
	fmt.Fprint(stdout, text)
	fmt.Fprintf(stdout, "\n")

	// The treble's line is read off the same rows, after they have been examined
	// for truth: what was rung has to still be what was rung.
	fmt.Fprint(stdout, report.Line(m, row.Bell(1), rows))
	fmt.Fprintf(stdout, "\n")

	problems := 0
	if !t.ComesRound() {
		problems++
		fmt.Fprintf(stdout, "round     the touch does not come round; it finishes on %s\n", t.Last())
	} else {
		fmt.Fprintf(stdout, "round     the touch comes round\n")
	}
	if !result.True {
		problems++
	}
	last := rows[len(rows)-1]
	if !last.Equal(t.Last()) {
		problems++
		fmt.Fprintf(stdout, "order     the rows are no longer in the order they were rung; the list ends on %s and the touch finished on %s\n",
			last, t.Last())
	} else {
		fmt.Fprintf(stdout, "order     the rows are in the order they were rung\n")
	}

	fmt.Fprintf(stdout, "\n")
	switch problems {
	case 0:
		fmt.Fprintf(stdout, "verdict   the method rings, the touch comes round and it is true\n")
		return ExitOK
	case 1:
		fmt.Fprintf(stdout, "verdict   one thing is wrong with this touch\n")
		return ExitProblem
	default:
		fmt.Fprintf(stdout, "verdict   %d things are wrong with this touch\n", problems)
		return ExitProblem
	}
}
