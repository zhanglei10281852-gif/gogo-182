# Bellcast

Bellcast reads a change ringing method written in place notation, rings its plain
course or a touch of it, and reports whether what it rings is true and what music
it holds. It is a command line tool written in Go with nothing outside the
standard library, and it does not touch the network.

A **row** is the order the bells strike in, once: `13524` is the treble first,
then the third, then the fifth. A **change** is what happens between one row and
the next. A **method** is the place notation of one lead. Ringing lead after lead
from rounds brings the bells home again, and that is the **plain course**.

## Building

```
go build ./cmd/bellcast
```

or, with Docker:

```
docker build -t bellcast .
docker run --rm bellcast check -method plainbob6
```

The build stage checks the formatting, runs `go vet` and runs the tests, so a
successful image is a green one.

## Commands

```
bellcast method  -method plainbob6
bellcast course  -method plainbob4
bellcast heads   -method plainbob6
bellcast line    -method plainbob6 -bell 2 [-calls bbb]
bellcast touch   -method plainbob6 -calls bbb
bellcast truth   -method plainbob6 [-calls ...]
bellcast music   -method plainbob8 [-runs 6]
bellcast named   -stage 8
bellcast check   -method plainbob4 [-calls ...]
bellcast methods
bellcast help
```

A method can be typed in instead of taken off the shelf:

```
bellcast check -notation '&-16-16-16,12' -stage 6
```

Exit codes are worth reading: `0` means the command succeeded, `1` means it ran
and found something wrong with the method or the touch, and `2` means the command
line itself was not understood. A notation that cannot be rung is a `1`, not a
`2`: the method is the answer, not the mistake.

## Place notation

The bells are written `1` to `9`, then `0`, `E` and `T` for the tenth, eleventh
and twelfth, because a row has to be one symbol per bell to be readable.

A change is written as the places that are made: the bells named stay where they
are and every other bell swaps with its neighbour. A cross, written `x` or `-`, is
the change where nobody makes a place. Changes are separated by `.`, and a cross
needs no separator either side of it, so `-16-16` is `x.16.x.16`.

A section beginning with `&` is palindromic: it stands for itself followed by
itself backwards, without repeating the change it turns about. Sections are
separated by commas. That is how most methods are written:

```
&-14-14,12                Plain Bob Minimus     x.14.x.14.x.14.x.12
&5.1.5.1.5,125            Plain Bob Doubles     5.1.5.1.5.1.5.1.5.125
&-16-16-16,12             Plain Bob Minor       x.16.x.16.x.16.x.16.x.16.x.12
3,&1.5.1.5.1              Grandsire Doubles     3.1.5.1.5.1.5.1.5.1
&-36-14-12-36-14-56,12    Cambridge Surprise Minor
```

**Not every set of places is a change.** The bells that are not making places
swap with each other, so they have to pair off: between one place and the next
there must be an even number of bells. `13` on six bells leaves the second all
alone with nobody to swap with, and a band cannot ring it. It is also the
commonest thing to mistype, because the difference between `12` and `13` is one
digit and both look like a lead end. Bellcast refuses such a notation rather than
turning it faithfully into a course, a touch and a truth verdict for something
nobody can ring.

## Touches and calls

A **call** is a change substituted for the one at the end of a lead. The calls a
method carries are a convention of that method rather than anything derivable from
its notation, so they are part of what is on the shelf, and plenty of methods carry
none at all: a principle has no standard call, and a method typed in by hand has
whatever the person typing it says.

A touch is called one letter per lead: `p` for a plain lead, `b` for a bob, `s`
for a single.

```
bellcast touch -method plainbob6 -calls bbb
```

A touch is worth something only if it **comes round**, which is to say the last row
of it is rounds, and only if it is **true**, which is to say no row in it is rung
twice. Bellcast reports both and does not arrange either.

## What gets counted

A **run** is a set of bells in order, up or down, striking together at the front or
the back of a row. Four bells is the usual limit and `-runs` moves it. A run as
long as the row itself is at the front and at the back at once and is counted for
both.

The **named rows** are built from rounds rather than written out, because they are
defined at every stage. Tittums pairs each bell of the lower half with its partner
in the upper half, so on eight bells the halves are `1234` and `5678` and the row is
`15263748`. On an odd stage the halves are not equal — the lower half is the larger
one — so on five bells the halves are `123` and `45` and tittums is `14253`, with
the odd bell out at the back.

## Methods on the shelf

- `plainbob4`, `plainbob5`, `plainbob6`, `plainbob8` — Plain Bob at four stages.
- `grandsire5` — Grandsire Doubles: two bells hunt, so the calls fall elsewhere.
- `cambridge6` — Cambridge Surprise Minor, with a lead twice as long as Plain Bob.
- `original4` — Original Minimus, a principle carrying no call at all.
- `plainbob6bad` — Plain Bob Minor with the lead end mistyped `13`, which has to be
  refused.

## Layout

```
cmd/bellcast         the command
internal/row         a row of bells, and what can be done to one
internal/notation    place notation, and the changes nobody can ring
internal/method      a method, its leads and its plain course
internal/touch       ringing a composition with calls in it
internal/truth       whether any row is rung twice
internal/music       runs and named rows
internal/library     the methods that ship with the tool
internal/report      laying rows out for reading
internal/cli         the command line
```

This is a study project.
