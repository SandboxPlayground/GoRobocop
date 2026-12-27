package cop

import (
	"fmt"
	"slices"
)

// RejectUnknownOptions returns an error if options contains any key not in allowed.
func RejectUnknownOptions(options map[string]any, allowed ...string) error {
	for key := range options {
		if !slices.Contains(allowed, key) {
			return fmt.Errorf("unknown option %q", key)
		}
	}
	return nil
}

// ParseIntOption reads an integer option from options and validates it is at least minVal.
func ParseIntOption(options map[string]any, key string, minVal int) (int, bool, error) {
	raw, ok := options[key]
	if !ok {
		return 0, false, nil
	}
	val, ok := raw.(int)
	if !ok {
		return 0, false, fmt.Errorf("option %q must be an integer, got %T", key, raw)
	}
	if val < minVal {
		return 0, false, fmt.Errorf("option %q must be >= %d, got %d", key, minVal, val)
	}
	return val, true, nil
}

// ParseBoolOption reads a boolean option from options.
func ParseBoolOption(options map[string]any, key string) (bool, bool, error) {
	raw, ok := options[key]
	if !ok {
		return false, false, nil
	}
	val, ok := raw.(bool)
	if !ok {
		return false, false, fmt.Errorf("option %q must be a boolean, got %T", key, raw)
	}
	return val, true, nil
}
