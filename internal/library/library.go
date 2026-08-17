// Package library holds the methods that ship with the tool.
//
// They are chosen to cover the shapes the rest of the tool has to deal with: a
// plain method at four stages so that a stage can be varied without anything else
// changing, a method whose calls are made at a different place, a surprise method
// with a long lead, a principle that carries no call at all, and one method whose
// notation was mistyped and has to be refused.
package library

import (
	"fmt"
	"sort"
	"strings"

	"bellcast/internal/method"
)

// Entry is one method on the shelf.
type Entry struct {
	Name     string
	Title    string
	Stage    int
	Notation string
	Calls    map[byte]string
	About    string
}

// Of looks a method up by name, ignoring case and surrounding space. It answers
// with nothing when there is no such method.
func Of(name string) *Entry {
	return shelf[strings.ToLower(strings.TrimSpace(name))]
}

// Names lists the methods in alphabetical order.
func Names() []string {
	out := make([]string, 0, len(shelf))
	for name := range shelf {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// Load reads a method off the shelf.
func Load(name string) (*method.Method, error) {
	held := Of(name)
	if held == nil {
		return nil, fmt.Errorf("there is no method called %q; the methods are %s",
			name, strings.Join(Names(), ", "))
	}
	return method.New(held.Name, held.Title, held.Stage, held.Notation, held.Calls)
}

// Catalogue prints what the methods are.
func Catalogue() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%-14s %-6s %-22s %s\n", "method", "stage", "notation", "about")
	for _, name := range Names() {
		held := shelf[name]
		fmt.Fprintf(&b, "%-14s %-6d %-22s %s\n", name, held.Stage, held.Notation, held.About)
	}
	return b.String()
}

var shelf = map[string]*Entry{
	"plainbob4": {
		Name:     "plainbob4",
		Title:    "Plain Bob Minimus",
		Stage:    4,
		Notation: "&-14-14,12",
		Calls:    map[byte]string{'b': "14"},
		About:    "the first method anyone learns, on four bells",
	},
	"plainbob5": {
		Name:     "plainbob5",
		Title:    "Plain Bob Doubles",
		Stage:    5,
		Notation: "&5.1.5.1.5,125",
		Calls:    map[byte]string{'b': "145", 's': "123"},
		About:    "Plain Bob on five bells, with a bob and a single",
	},
	"plainbob6": {
		Name:     "plainbob6",
		Title:    "Plain Bob Minor",
		Stage:    6,
		Notation: "&-16-16-16,12",
		Calls:    map[byte]string{'b': "14", 's': "1234"},
		About:    "Plain Bob on six bells",
	},
	"plainbob8": {
		Name:     "plainbob8",
		Title:    "Plain Bob Major",
		Stage:    8,
		Notation: "&-18-18-18-18,12",
		Calls:    map[byte]string{'b': "14", 's': "1234"},
		About:    "Plain Bob on eight bells",
	},
	"grandsire5": {
		Name:     "grandsire5",
		Title:    "Grandsire Doubles",
		Stage:    5,
		Notation: "3,&1.5.1.5.1",
		Calls:    map[byte]string{'b': "3"},
		About:    "two bells hunt instead of one, so the calls come out elsewhere",
	},
	"cambridge6": {
		Name:     "cambridge6",
		Title:    "Cambridge Surprise Minor",
		Stage:    6,
		Notation: "&-36-14-12-36-14-56,12",
		Calls:    map[byte]string{'b': "14", 's': "1234"},
		About:    "a surprise method, with a lead twice as long as Plain Bob",
	},
	"original4": {
		Name:     "original4",
		Title:    "Original Minimus",
		Stage:    4,
		Notation: "-.14",
		Calls:    nil,
		About:    "plain hunt on all four bells, a principle with no standard call",
	},
	"plainbob6bad": {
		Name:     "plainbob6bad",
		Title:    "Plain Bob Minor with a mistyped lead end",
		Stage:    6,
		Notation: "&-16-16-16,13",
		Calls:    map[byte]string{'b': "14"},
		About:    "the lead end was written 13 instead of 12, which cannot be rung",
	},
}
