package cli

import (
	"flag"
	"fmt"
	"strconv"
	"strings"
)

// IntSliceWrap is the wrap utility for int slice
type IntSliceWrap struct {
	Value *IntSlice
}

// IntSliceFlag is a flag with type *IntSlice
type IntSliceFlag struct {
	Name        string
	Aliases     []string
	Usage       string
	EnvVars     []string
	FilePath    string
	Required    bool
	Hidden      bool
	Value       *IntSlice
	DefaultText string
	HasBeenSet  bool
	Destination *IntSlice
}

// String returns a readable representation of this value (for use in interface).
func (f *IntSliceFlag) String() string {
	return FlagStringer(f)
}

// Names returns the names of the flag
func (f *IntSliceFlag) Names() []string {
	return flagNames(f.Name, f.Aliases)
}

// IsSet returns whether or not the flag has been set through env or file
func (f *IntSliceFlag) IsSet() bool {
	return f.HasBeenSet
}

// IsRequired returns whether or not the flag is required
func (f *IntSliceFlag) IsRequired() bool {
	return f.Required
}

// IsVisible returns whether or not the flag should be visible
func (f *IntSliceFlag) IsVisible() bool {
	if f.Hidden {
		return false
	}
	return true
}

// Apply populates the flag name and meets the flag interface.
func (f *IntSliceFlag) Apply(set *flag.FlagSet) error {
	if f.Value == nil {
		f.Value = &IntSlice{}
	}

	if val, ok := flagFromEnvOrFile(f.EnvVars, f.FilePath); ok {
		if f.Destination != nil {
			f.Destination.slice = nil
			for _, s := range strings.Split(val, ",") {
				trimmed := strings.TrimSpace(s)
				if trimmed == "" {
					continue
				}
				if err := f.Destination.Set(trimmed); err != nil {
					return fmt.Errorf("failed to value %q from env or file for flag %s: %s", val, f.Name, err)
				}
			}
			f.Destination.hasBeenSet = false
		} else {
			f.Value.slice = nil
			for _, s := range strings.Split(val, ",") {
				trimmed := strings.TrimSpace(s)
				if trimmed == "" {
					continue
				}
				if err := f.Value.Set(trimmed); err != nil {
					return fmt.Errorf("failed to value %q from env or file for flag %s: %s", val, f.Name, err)
				}
			}
			f.Value.hasBeenSet = false
		}
		f.HasBeenSet = true
	} else if f.Destination != nil {
		f.Destination.slice = append(f.Destination.slice, f.Value.slice...)
	}

	for _, name := range f.Names() {
		if f.Destination != nil {
			set.Var(f.Destination, name, f.Usage)
			continue
		}
		set.Var(f.Value, name, f.Usage)
	}

	return nil
}

// GetValue returns the flags value
func (f *IntSliceFlag) GetValue() interface{} {
	return f.Value
}

// IntSlice is a registry size wrapper for int slice
type IntSlice struct {
	slice       []int
	hasBeenSet  bool
}

// NewIntSlice creates an IntSlice with default values
func NewIntSlice(defaults ...int) *IntSlice {
	return &IntSlice{slice: append([]int{}, defaults...)}
}

// Set appends the value to the slice
func (s *IntSlice) Set(value string) error {
	tmp, err := strconv.ParseInt(value, 0, 64)
	if err != nil {
		return err
	}
	if !s.hasBeenSet {
		s.slice = nil
		s.hasBeenSet = true
	}
	s.slice = append(s.slice, int(tmp))
	return nil
}

// String returns a readable representation of this value (for use in interface).
func (s *IntSlice) String() string {
	return fmt.Sprintf("%s", s.slice)
}

// Serialize returns a string representation of this value
func (s *IntSlice) Serialize() string {
	var parts []string
	for _, v := range s.slice {
		parts = append(parts, strconv.Itoa(v))
	}
	return strings.Join(parts, ",")
}

// Value returns the slice of ints
func (s *IntSlice) Value() []int {
	return s.slice
}

// Get returns the slice of ints
func (s *IntSlice) Get() interface{} {
	return s.slice
}
