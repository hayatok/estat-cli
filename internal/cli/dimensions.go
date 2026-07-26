package cli

import (
	"fmt"
	"regexp"
	"strings"
)

var dimensionPattern = regexp.MustCompile(`^(tab|time|area|cat(?:0[1-9]|1[0-5]))$`)

type dimensionFlags []string

func (f *dimensionFlags) String() string {
	return strings.Join(*f, ",")
}

func (f *dimensionFlags) Set(value string) error {
	*f = append(*f, value)
	return nil
}

func (f *dimensionFlags) Type() string {
	return "dimension=value"
}

func parseDimensions(values []string) (map[string]string, error) {
	result := make(map[string]string, len(values))
	for _, item := range values {
		dimension, value, found := strings.Cut(item, "=")
		if !found || value == "" || !dimensionPattern.MatchString(dimension) {
			return nil, fmt.Errorf("invalid dimension %q; expected tab, time, area, or cat01..cat15 followed by =VALUE", item)
		}
		if existing := result[dimension]; existing != "" {
			result[dimension] = existing + "," + value
		} else {
			result[dimension] = value
		}
	}
	return result, nil
}
