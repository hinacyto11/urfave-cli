package cli

import (
	"flag"
	"fmt"
	"os"
	"reflect"
	"testing"
)

func TestStringSliceFlagApply(t *testing.T) {
	fl := &StringSliceFlag{Name: "f", Value: NewStringSlice("1", "2")}
	set := flag.NewFlagSet("test", flag.ContinueOnError)
	fl.Apply(set)

	err := set.Parse([]string{"-f", "3", "-f", "4"})
	expect(t, err, nil)
	expect(t, fl.Value.slice, []string{"3", "4"})
}

func TestStringSliceFlagApply_SetsAllNames(t *testing.T) {
	fl := &StringSliceFlag{Name: "f", Aliases: []string{"F", "fl"}, Value: NewStringSlice("1", "2")}
	set := flag.NewFlagSet("test", flag.ContinueOnError)
	fl.Apply(set)

	err := set.Parse([]string{"-f", "3", "-F", "4", "-fl", "5"})
	expect(t, err, nil)
	expect(t, fl.Value.slice, []string{"3", "4", "5"})
}

func TestStringSliceFlagApply_WithDestination(t *testing.T) {
	dest := NewStringSlice("1", "2")
	fl := &StringSliceFlag{Name: "f", Destination: dest}
	set := flag.NewFlagSet("test", flag.ContinueOnError)
	fl.Apply(set)

	err := set.Parse([]string{"-f", "3", "-f", "4"})
	expect(t, err, nil)
	expect(t, dest.slice, []string{"1", "2", "3", "4"})
}

func TestStringSliceFlag_EnvVarPrecedence(t *testing.T) {
	os.Setenv("TEST_SLICE", "env1,env2")
	defer os.Unsetenv("TEST_SLICE")

	app := &App{
		Flags: []Flag{
			&StringSliceFlag{
				Name:    "test-slice",
				EnvVars: []string{"TEST_SLICE"},
				Value:   NewStringSlice("default1", "default2"),
			},
		},
		Action: func(c *Context) error {
			expected := []string{"env1", "env2"}
			actual := c.StringSlice("test-slice")
			if !reflect.DeepEqual(actual, expected) {
				t.Errorf("expected %v, got %v", expected, actual)
			}
			return nil
		},
	}

	err := app.Run([]string{"app"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestStringSliceFlag_CLIOverridesEnvVar(t *testing.T) {
	os.Setenv("TEST_SLICE", "env1,env2")
	defer os.Unsetenv("TEST_SLICE")

	app := &App{
		Flags: []Flag{
			&StringSliceFlag{
				Name:    "test-slice",
				EnvVars: []string{"TEST_SLICE"},
				Value:   NewStringSlice("default1", "default2"),
			},
		},
		Action: func(c *Context) error {
			expected := []string{"cli1", "cli2"}
			actual := c.StringSlice("test-slice")
			if !reflect.DeepEqual(actual, expected) {
				t.Errorf("expected %v, got %v", expected, actual)
			}
			return nil
		},
	}

	err := app.Run([]string{"app", "--test-slice", "cli1", "--test-slice", "cli2"})
	if err != nil {
		t.Fatal(err)
	}
}
