package common

import "strings"

// AppendLower adds case-insensitive filter values without sharing the original
// query's backing array with another query.
func AppendLower(existing, values []string) []string {
	out := make([]string, len(existing), len(existing)+len(values))
	copy(out, existing)
	for _, value := range values {
		out = append(out, strings.ToLower(value))
	}
	return out
}
