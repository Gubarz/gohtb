package common

import (
	"net/http"
	"reflect"
	"sync"

	"github.com/microcosm-cc/bluemonday"
)

func SafeStatus(resp any) int {
	switch r := resp.(type) {
	case *http.Response:
		if r == nil {
			return -1
		}
		return r.StatusCode
	case interface{ StatusCode() int }:
		if v := reflect.ValueOf(r); v.Kind() == reflect.Ptr && v.IsNil() {
			return -1
		}
		return r.StatusCode()
	default:
		return -1
	}
}

var (
	strictPolicy   = sync.OnceValue(bluemonday.StrictPolicy)
	sanitizePolicy = sync.OnceValue(bluemonday.UGCPolicy)
)

func StrictHTML(input string) string {
	if input == "" {
		return ""
	}
	return strictPolicy().Sanitize(input)
}

func SanitizeHTML(input string) string {
	if input == "" {
		return ""
	}
	return sanitizePolicy().Sanitize(input)
}
