package clim_test

import (
	"testing"

	"github.com/marco-m/clim"
	"github.com/marco-m/rosina/assert"
)

func TestVariableCanBeBoundOnlyOnce(t *testing.T) {
	var count int
	cli, err := clim.NewTop("banana", "I am tasty")
	assert.NoError(t, err, "NewTop")

	err = cli.AddFlags(
		&clim.Flag{Value: clim.Int(&count, 3), Long: "count"},
		&clim.Flag{Value: clim.Int(&count, 0), Long: "extra"},
	)
	assert.ErrorContains(t, err,
		`long flag name "extra": variable already bound to flag "count"`, "AddFlags")
}

func TestLongFlagsMustBeUnique(t *testing.T) {
	var count int
	var extra int
	cli, err := clim.NewTop("banana", "I am tasty")
	assert.NoError(t, err, "NewTop")

	err = cli.AddFlags(
		&clim.Flag{Value: clim.Int(&count, 3), Long: "count"},
		&clim.Flag{Value: clim.Int(&extra, 0), Long: "count"},
	)
	assert.ErrorContains(t, err,
		`banana: long flag name "count" already defined`, "AddFlags")
}

func TestShortFlagsMustBeUnique(t *testing.T) {
	var count int
	var extra int
	cli, err := clim.NewTop("banana", "I am tasty")
	assert.NoError(t, err, "NewTop")

	err = cli.AddFlags(
		&clim.Flag{
			Value: clim.Int(&count, 3),
			Short: "c", Long: "count",
		},
		&clim.Flag{
			Value: clim.Int(&extra, 0),
			Short: "c", Long: "extra",
		})

	assert.ErrorContains(t, err,
		`banana: short flag name "c" already defined`, "AddFlags")
}

func TestShortFlagMustBeOneChar(t *testing.T) {
	var count int
	cli, err := clim.NewTop("banana", "I am tasty")
	assert.NoError(t, err, "NewTop")

	err = cli.AddFlags(
		&clim.Flag{Value: clim.Int(&count, 0), Short: "co", Long: "help"},
	)

	assert.ErrorContains(t, err,
		`short flag name "co" must be exactly 1 character`, "AddFlags")
}

func TestLongFlagMustBeMoreThanOneChar(t *testing.T) {
	var count int
	cli, err := clim.NewTop("banana", "I am tasty")
	assert.NoError(t, err, "NewTop")

	err = cli.AddFlags(&clim.Flag{Value: clim.Int(&count, 0), Long: "c"})

	assert.ErrorContains(t, err,
		`long flag name "c" must be at least 2 characters`, "AddFlags")
}

func TestCannotOverrideLongHelpFlag(t *testing.T) {
	var count int
	cli, err := clim.NewTop("banana", "I am tasty")
	assert.NoError(t, err, "NewTop")

	// FIXME In the future I would like to allow to ovverride --help
	//       to allow the program to provide more verbose information?
	err = cli.AddFlags(&clim.Flag{Value: clim.Int(&count, 0), Long: "help"})

	assert.ErrorContains(t, err,
		`cannot override long flag name "help"`, "AddFlags")
}

func TestCannotOverrideShortHelpFlag(t *testing.T) {
	var extra int
	cli, err := clim.NewTop("banana", "I am tasty")
	assert.NoError(t, err, "NewTop")

	err = cli.AddFlags(&clim.Flag{
		Value: clim.Int(&extra, 0),
		Short: "h", Long: "extra",
	})

	assert.ErrorContains(t, err,
		`cannot override short flag name "h"`, "AddFlags")
}

func TestLongFlagIsMandatory(t *testing.T) {
	var count int
	var extra int
	cli, err := clim.NewTop("banana", "I am tasty")
	assert.NoError(t, err, "NewTop")

	err = cli.AddFlags(
		&clim.Flag{Value: clim.Int(&count, 3), Long: "count"},
		&clim.Flag{Value: clim.Int(&extra, 4), Short: "x"})

	assert.ErrorContains(t, err, `long flag name cannot be empty`, "AddFlags")
}

func TestFlagsNamingConstraints(t *testing.T) {
	type testCase struct {
		name  string
		short string
		long  string
		want  string
	}

	test := func(t *testing.T, tc testCase) {
		cli, err := clim.NewTop("banana", "I am tasty")
		assert.NoError(t, err, "NewTop")

		var count int
		err = cli.AddFlags(&clim.Flag{
			Value: clim.Int(&count, 3),
			Short: tc.short, Long: tc.long,
		})
		assert.ErrorContains(t, err, tc.want, "AddFlags")
	}

	testCases := []testCase{
		{
			name: "long begins with '-'",
			long: "-foo",
			want: `long flag name "-foo" must not begin with '-'`,
		},
		{
			name:  "short begins with '-'",
			short: "-",
			long:  "long",
			want:  `short flag name must not begin with '-'`,
		},
		{
			name: "long contains '='",
			long: "foo=bar",
			want: `long flag name "foo=bar" must not contain '='`,
		},
		{
			name:  "short contains '='",
			short: "=",
			long:  "foobar",
			want:  `short flag name must not contain '='`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) { test(t, tc) })
	}
}

func TestCliNameCannotBeEmpty(t *testing.T) {
	_, err := clim.NewTop("", "I am tasty")
	assert.ErrorContains(t, err, `cli name cannot be empty`, "NewTop")
}

func TestParseOneFlagPairSuccess(t *testing.T) {
	var count int
	cli, err := clim.NewTop("basket", "juicy fruits")
	assert.NoError(t, err, "NewTop")

	err = cli.AddFlags(&clim.Flag{Value: clim.Int(&count, 3), Long: "count"})
	assert.NoError(t, err, "AddFlags")

	command, err := cli.Parse([]string{"--count", "42"})

	assert.NoError(t, err, "Parse")
	assert.Equal(t, command, "basket", "command")
	assert.Equal(t, count, 42, "count")
}

func TestParseOneFlagPairUnrecognized(t *testing.T) {
	var count int
	cli, err := clim.NewTop("basket", "juicy fruits")
	assert.NoError(t, err, "NewTop")

	err = cli.AddFlags(&clim.Flag{Value: clim.Int(&count, 3), Long: "count"})
	assert.NoError(t, err, "AddFlags")

	_, err = cli.Parse([]string{"--fruit", "42"})
	assert.ErrorContains(t, err, `unrecognized flag "--fruit"`, "Parse")

	_, err = cli.Parse([]string{"--fruit"})
	assert.ErrorContains(t, err, `unrecognized flag "--fruit"`, "Parse")

	_, err = cli.Parse([]string{"-f", "42"})
	assert.ErrorContains(t, err, `unrecognized flag "-f"`, "Parse")

	_, err = cli.Parse([]string{"-f"})
	assert.ErrorContains(t, err, `unrecognized flag "-f"`, "Parse")
}

func TestRequiredIgnoresDefaultSuccess(t *testing.T) {
	var count int
	var level int
	cli, err := clim.NewTop("bang", "bang head")
	assert.NoError(t, err, "NewTop")

	err = cli.AddFlags(
		&clim.Flag{
			// Default value with Required, will be ignored also in the help.
			Value:    clim.Int(&count, 3),
			Long:     "count",
			Required: true,
		},
		&clim.Flag{
			// Default value without Required, normal handling.
			Value: clim.Int(&level, 5),
			Long:  "level",
		})
	assert.NoError(t, err, "AddFlags")

	command, err := cli.Parse([]string{"--count=1"})

	assert.NoError(t, err, "Parse")
	assert.Equal(t, command, "bang", "command")
	assert.Equal(t, count, 1, "count (parsed)")
	assert.Equal(t, level, 5, "level (default value)")
}

func TestRequiredFailure(t *testing.T) {
	var count int
	var level int
	var foo int
	cli, err := clim.NewTop("bang", "bang head")
	assert.NoError(t, err, "NewTop")

	err = cli.AddFlags(
		&clim.Flag{
			Value:    clim.Int(&count, 3),
			Long:     "count",
			Required: true,
		},
		&clim.Flag{
			// Default value without Required, normal handling.
			Value: clim.Int(&level, 5),
			Long:  "level",
		},
		&clim.Flag{
			Value:    clim.Int(&foo, 3),
			Long:     "foo",
			Required: true,
		})
	assert.NoError(t, err, "AddFlags")

	_, err = cli.Parse(nil)

	assert.ErrorIs(t, err, clim.ErrParse, "Parse")
	assert.ErrorContains(t, err, `missing required options: count, foo`, "Parse")
}

func TestSubCommandWithRequiredOptionFailure(t *testing.T) {
	var count int
	var foo int

	cli, err := clim.NewTop("bang", "bang head")
	assert.NoError(t, err, "NewTop")

	err = cli.AddFlags(&clim.Flag{
		Value:    clim.Int(&count, 0),
		Long:     "count",
		Required: true,
	})
	assert.NoError(t, err, "AddFlags")

	subCli, err := clim.NewSub(cli, "sub", "I am a subcommand")
	assert.NoError(t, err, "NewSub")

	err = subCli.AddFlags(&clim.Flag{
		Value:    clim.Int(&foo, 0),
		Long:     "foo",
		Required: true,
	})
	assert.NoError(t, err, "AddFlags")

	_, err = cli.Parse([]string{"--count=22", "sub"})

	assert.ErrorIs(t, err, clim.ErrParse, "Parse")
	assert.ErrorContains(t, err, `missing required options: foo`, "Parse")
}

func TestMissingSubcommandFailure(t *testing.T) {
	cli, err := clim.NewTop("bang", "bang head")
	assert.NoError(t, err, "NewTop")

	_, err = clim.NewSub(cli, "sub", "I am a subcommand")
	assert.NoError(t, err, "NewSub")

	_, err = cli.Parse([]string{})

	assert.ErrorIs(t, err, clim.ErrParse, "Parse")
	assert.ErrorContains(t, err, `expected a command`, "Parse")
}

func TestWrongSubcommandFailure(t *testing.T) {
	cli, err := clim.NewTop("bang", "bang head")
	assert.NoError(t, err, "NewTop")

	_, err = clim.NewSub(cli, "sub", "I am a subcommand")
	assert.NoError(t, err, "NewSub")

	_, err = cli.Parse([]string{"hello"})

	assert.ErrorIs(t, err, clim.ErrParse, "Parse")
	assert.ErrorContains(t, err, `unrecognized command "hello"`, "Parse")
}

func TestSubCommandNamesMustBeUnique(t *testing.T) {
	cli, err := clim.NewTop("bang", "bang head")
	assert.NoError(t, err, "NewTop")

	_, err = clim.NewSub(cli, "sub", "I am a subcommand A")
	assert.NoError(t, err, "NewSub")

	_, err = clim.NewSub(cli, "sub", "I am a subcommand B")
	assert.ErrorContains(t, err, `bang: subcommand "sub" already defined`, "NewSub")
}

func TestCannotAddSubCommandAfterPosArgs(t *testing.T) {
	cli, err := clim.NewTop("bang", "bang head")
	assert.NoError(t, err, "NewTop")

	var positionals []string
	err = cli.AddPosArgs(&positionals, clim.Pair{"NAME", "Name of the foos"})
	assert.NoError(t, err, "AddPosArgs")

	_, err = clim.NewSub(cli, "sub", "I am a subcommand A")
	assert.ErrorContains(t, err,
		`bang: already have pos args; cannot have also subcommand "sub"`, "NewSub")
}

func TestAddGroupSuccess(t *testing.T) {
	root, err := clim.NewTop("bang", "bang head")
	assert.NoError(t, err, "NewTop")

	child, err := clim.NewSub(root, "child", "I am a child")
	assert.NoError(t, err, "NewSub")

	err = root.AddGroup("ciccio", child)
	assert.NoError(t, err, "AddGroup")
}

func TestAddGroupMissingChildren(t *testing.T) {
	root, err := clim.NewTop("bang", "bang head")
	assert.NoError(t, err, "NewTop")

	err = root.AddGroup("ciccio")
	assert.ErrorContains(t, err, `AddGroup ciccio: child list is empty`, "AddGroup")
}

func TestAddGroupMissingAddCLI(t *testing.T) {
	// AddGroup ciccio: child child is missing previous AddCLI
	child, err := clim.NewTop("child", "I am a child")
	assert.NoError(t, err, "NewTop")

	root, err := clim.NewTop("bang", "bang head")
	assert.NoError(t, err, "NewTop")

	err = root.AddGroup("ciccio", child)
	assert.ErrorContains(t, err,
		"AddGroup ciccio: child child is missing previous AddCLI", "AddGroup")
}

func TestContTrue(t *testing.T) {
	type testCase struct {
		name string
		args []bool
		want int
	}

	test := func(t *testing.T, tc testCase) {
		have := clim.CountTrue(tc.args...)
		assert.Equal(t, have, tc.want, "CountTrue")
	}

	testCases := []testCase{
		{name: "empty", args: []bool{}, want: 0},
		{name: "1 true, 1 false", args: []bool{true, false}, want: 1},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) { test(t, tc) })
	}
}
