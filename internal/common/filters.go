package common

import (
	"maps"
	"slices"
	"strconv"
	"strings"
)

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

// AppendTags adds tag IDs under the full query key for a content category.
// Copy the map and the changed slice so earlier queries stay independent.
func AppendTags(existing map[string][]int, categoryID int, tagIDs []int) map[string][]int {
	if len(tagIDs) == 0 {
		return existing
	}
	tags := maps.Clone(existing)
	if tags == nil {
		tags = make(map[string][]int)
	}
	key := "tags[" + strconv.Itoa(categoryID) + "][]"
	tags[key] = slices.Concat(tags[key], tagIDs)
	return tags
}
