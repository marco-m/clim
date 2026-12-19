package main

import (
	"os"
	"testing"

	"github.com/marco-m/clim"
	"github.com/marco-m/rosina"
	"github.com/marco-m/rosina/assert"
)

func TestFoo(t *testing.T) {
	want := `hello from FooCmd Run
&main.fooCmd{soft:false, positionals:[]string{}}
`
	readReset := rosina.InterceptOutput(t, &os.Stdout)

	err := mainErr([]string{"foo"})
	assert.NoError(t, err, "mainErr")

	out := readReset()
	assert.Equal(t, out, want, "stdout")
}

func TestBar(t *testing.T) {
	err := mainErr([]string{"bar"})
	assert.ErrorContains(t, err, "expected a command", "mainErr")
}

func TestBarList(t *testing.T) {
	want := `hello from bar list Run
&main.barListCmd{foo:"A"}
`
	readReset := rosina.InterceptOutput(t, &os.Stdout)

	err := mainErr([]string{"bar", "list", "--foo=A"})
	assert.NoError(t, err, "mainErr")

	out := readReset()
	assert.Equal(t, out, want, "stdout")
}

func TestBarMove(t *testing.T) {
	want := `hello from bar move Run
&main.barMoveCmd{id:3, dst:"A"}
`
	readReset := rosina.InterceptOutput(t, &os.Stdout)

	err := mainErr([]string{"bar", "move", "--foo=A", "--id=3"})
	assert.NoError(t, err, "mainErr")

	out := readReset()
	assert.Equal(t, out, want, "stdout")
}

func TestCliParseError(t *testing.T) {
	err := mainErr([]string{"hello"})
	assert.ErrorIs(t, err, clim.ErrParse, "mainErr")
	assert.ErrorContains(t, err, `unrecognized command "hello"`, "mainErr")
}
