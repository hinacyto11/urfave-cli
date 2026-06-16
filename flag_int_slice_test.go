package cli

import (
	"flag"
	"fmt"
	"os"
	"reflect"
	"testing"
)

func TestIntSliceFlagApply(t *testing.T) {
	fl := &IntSliceFlag{Name: "f", Value: NewIntSlice(1, 2)}
	set := flag.NewFlagSet("test", flag.ContinueOnError)
	fl.Apply(set)

	err := set.Parse([]string{"-f", "3", "-f", "4"})
	expect(t, err, nil)
	expect(t, fl.Value.slice, []int{3, 4})
}

func TestIntSliceFlagApply_SetsAllNames(t *testing.T) {
	fl := &IntSliceFlag{Name: "f", Aliases: []string{"F", "fl"}, Value: NewIntSlice(1, 2)}
	set := flag.NewFlagSet("test", flag.ContinueOnError)
	fl.Apply(set)

	err := set.Parse([]string{"-f", "3", "-F", "4", "-fl", "5"})
	expect(t, err, nil)
	expect(t, fl.Value.slice, []int{3, 4, 5})
}

func TestIntSliceFlagApply_WithDestination(t *testing.T) {
	dest := NewIntSlice(1, 2)
	fl := &IntSliceFlag{Name: "f", Destination: dest}
	set := flag.NewFlagSet("test", flag.ContinueOnError)
	fl.Apply(set)

	err := set.Parse([]string{"-f", "3", "-f", "4"})
	expect(t, err, nil)
	expect(t, dest.slice, []int{1, 2, 3, 4})
}

func TestIntSliceFlag_EnvVarPrecedence(t *testing.T) {
	os.Setenv("TEST_SLICE", "1,2")
	defer os.Unsetenv("TEST_SLICE")

	app := &App{
		Flags: []Flag{
			&IntSliceFlag{
				Name:    "test-slice",
				EnvVars: []string{"TEST_SLICE"},
				Value:   NewIntSlice(3, 4),
			},
		},
		Action: func(c *Context) error {
			expected := []int{1, 2}
			actual := c.IntSlice("test-slice")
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

func TestIntSliceFlag_CLIOverridesEnvVar(t *testing.T) {
	os.Setenv("TEST_SLICE", "1,2")
	defer os.Unsetenv("TEST_SLICE")

	app := &App{
		Flags: []Flag{
			&IntSliceFlag{
				Name:    "test-slice",
				EnvVars: []string{"TEST_SLICE"},
				Value:   NewIntSlice(3, 4),
			},
		},
		Action: func(c *Context) error {
			expected := []int{5, 6}
			actual := c.IntSlice("test-slice")
			if !reflect.DeepEqual(actual, expected) {
				t.Errorf("expected %v, got %v", expected, actual)
			}
			return nil
		},
	}

	err := app.Run([]string{"app", "--test-slice", "5", "--test-slice", "6"})
	if err != nil {
		t.Fatal(err)
	}
}
