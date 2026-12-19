package main

import (
	"os"
	"testing"

	"github.com/marco-m/rosina"
	"github.com/marco-m/rosina/assert"
)

func TestClone(t *testing.T) {
	want := `hello from CloneCmd Run
`
	readReset := rosina.InterceptOutput(t, &os.Stdout)

	err := mainErr([]string{"clone"})
	assert.NoError(t, err, "mainErr")

	out := readReset()
	assert.Equal(t, out, want, "stdout")
}

func TestInit(t *testing.T) {
	want := `hello from InitCmd Run
`
	readReset := rosina.InterceptOutput(t, &os.Stdout)

	err := mainErr([]string{"init"})
	assert.NoError(t, err, "mainErr")

	out := readReset()
	assert.Equal(t, out, want, "stdout")
}

func TestIncoming(t *testing.T) {
	want := `hello from IncomingCmd Run
`
	readReset := rosina.InterceptOutput(t, &os.Stdout)

	err := mainErr([]string{"incoming"})
	assert.NoError(t, err, "mainErr")

	out := readReset()
	assert.Equal(t, out, want, "stdout")
}

func TestOutgoing(t *testing.T) {
	want := `hello from OutgoingCmd Run
`
	readReset := rosina.InterceptOutput(t, &os.Stdout)

	err := mainErr([]string{"outgoing"})
	assert.NoError(t, err, "mainErr")

	out := readReset()
	assert.Equal(t, out, want, "stdout")
}
