package cli

import (
	"flag"
	"fmt"
	"strconv"
	"strings"
)

// Int64SliceWrap is the wrap utility for int64 slice
type Int64SliceWrap struct {
	Value *Int64Slice
}

// Int64SliceFlag is a flag with type *Int64Slice
type Int64SliceFlag struct {
	Name        string
	Aliases     []string
	Usage       string
	EnvVars     []string
	FilePath    string
	Required    bool
	Hidden      bool
	Value       *Int64Slice
	DefaultText string
	HasBeenSet  bool
	Destination *Int64Slice
}

// String returns a readable representation of this value (for use in interface).
func (f *Int64SliceFlag) String() string {
	return FlagStringer(f)
}

// Names returns the names of the flag
func (f *Int64SliceFlag) Names() []string {
	return flagNames(f.Name, f.Aliases)
}

// IsSet returns whether or not the flag has been set through env or file
func (f *Int64SliceFlag) IsSet() bool {
	return f.HasBeenSet
}

// IsRequired returns whether or not the flag is required
func (f *Int64SliceFlag) IsRequired() bool {
	return f.Required
}

// IsVisible returns whether or not the flag should be visible
func (f *Int64SliceFlag) IsVisible() bool {
	if f.Hidden {
		return false
	}
	return true
}

// Apply populates the flag name and meets the flag interface.
func (f *Int64SliceFlag) Apply(set *flag.FlagSet) error {
	if f.Value == nil {
		f.Value = &Int64Slice{}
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
func (f *Int64SliceFlag) GetValue() interface{} {
	return f.Value
}

// Int64Slice is a registry size wrapper for int64 slice
type Int64Slice struct {
	slice       []int64
	hasBeenSet  bool
}

// NewInt64Slice creates an Int64Slice with default values
func NewInt64Slice(defaults ...int64) *Int64Slice {
	return &Int64Slice{slice: append([]int64{}, defaults...)}
}

// Set appends the value to the slice
func (s *Int64Slice) Set(value string) error {
	tmp, err := strconv.ParseInt(value, 0, 64)
	if err != nil {
		return err
	}
	if !s.hasBeenSet {
		s.slice = nil
		s.hasBeenSet = true
	}
	s.slice = append(s.slice, tmp)
	return nil
}

// String returns a readable representation of this value (for use in interface).
func (s *Int64Slice) String() string {
	return fmt.Sprintf("%s", s.slice)
}

// Serialize returns a string representation of this value
func (s *Int64Slice) Serialize() string {
	var parts []string
	for _, v := range s.slice {
		parts = append(parts, strconv.FormatInt(v, 10))
	}
	return strings.Join(parts, ",")
}

// Value returns the slice of int64s
func (s *Int64Slice) Value() []int64 {
	return s.slice
}

// Get returns the slice of int64s
func (s *Int64Slice) Get() interface{} {
	return s.slice
}
