package cli

import (
	"flag"
	"fmt"
	"strings"
)

// StringSliceWrap is the wrap utility for string slice
type StringSliceWrap struct {
	Value *StringSlice
}

// StringSliceFlag is a flag with type *StringSlice
type StringSliceFlag struct {
	Name        string
	Aliases     []string
	Usage       string
	EnvVars     []string
	FilePath    string
	Required    bool
	Hidden      bool
	TakesFile   bool
	Value       *StringSlice
	DefaultText string
	HasBeenSet  bool
	Destination *StringSlice
}

// String returns a readable representation of this value (for use in interface).
func (f *StringSliceFlag) String() string {
	return FlagStringer(f)
}

// Names returns the names of the flag
func (f *StringSliceFlag) Names() []string {
	return flagNames(f.Name, f.Aliases)
}

// IsSet returns whether or not the flag has been set through env or file
func (f *StringSliceFlag) IsSet() bool {
	return f.HasBeenSet
}

// IsRequired returns whether or not the flag is required
func (f *StringSliceFlag) IsRequired() bool {
	return f.Required
}

// IsVisible returns whether or not the flag should be visible
func (f *StringSliceFlag) IsVisible() bool {
	if f.Hidden {
		return false
	}
	return true
}

// Apply populates the flag name and meets the flag interface.
func (f *StringSliceFlag) Apply(set *flag.FlagSet) error {
	if f.Value == nil {
		f.Value = &StringSlice{}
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
func (f *StringSliceFlag) GetValue() interface{} {
	return f.Value
}

// StringSlice is a registry size wrapper for string slice
type StringSlice struct {
	slice       []string
	hasBeenSet  bool
}

// NewStringSlice creates a StringSlice with default values
func NewStringSlice(defaults ...string) *StringSlice {
	return &StringSlice{slice: append([]string{}, defaults...)}
}

// Set appends the value to the slice
func (s *StringSlice) Set(value string) error {
	if !s.hasBeenSet {
		s.slice = nil
		s.hasBeenSet = true
	}
	s.slice = append(s.slice, value)
	return nil
}

// String returns a readable representation of this value (for use in interface).
func (s *StringSlice) String() string {
	return fmt.Sprintf("%s", s.slice)
}

// Serialize returns a string representation of this value
func (s *StringSlice) Serialize() string {
	return strings.Join(s.slice, ",")
}

// Value returns the slice of strings
func (s *StringSlice) Value() []string {
	return s.slice
}

// Get returns the slice of strings
func (s *StringSlice) Get() interface{} {
	return s.slice
}
