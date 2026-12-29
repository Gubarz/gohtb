package common

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/gubarz/gohtb/internal/errutil"
	"github.com/gubarz/gohtb/internal/extract"
)

func responseMeta(resp *http.Response, raw []byte) ResponseMeta {
	meta := ResponseMeta{Raw: raw, StatusCode: SafeStatus(resp)}
	if resp != nil {
		meta.Headers = resp.Header
		meta.CFRay = resp.Header.Get("CF-Ray")
	}
	return meta
}

func Parse[T any](
	resp *http.Response,
	parse func(*http.Response) (*T, error),
) (parsed *T, meta ResponseMeta, err error) {
	raw := extract.Raw(resp)

	meta = responseMeta(resp, raw)

	if resp == nil {
		parsed, err = errutil.UnwrapFailure(errors.New("nil HTTP response"), raw, meta.StatusCode, func([]byte) *T { return nil })
		return parsed, meta, err
	}

	parsed, err = parse(resp)
	if err != nil {
		parsed, err = errutil.UnwrapFailure(err, raw, meta.StatusCode, func([]byte) *T { return nil })
		return parsed, meta, err
	}

	if parsed == nil {
		parsed, err = errutil.UnwrapFailure(errors.New("parsed response is nil"), raw, meta.StatusCode, func([]byte) *T { return nil })
		return parsed, meta, err
	}

	val := reflect.ValueOf(parsed)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	if val.Kind() == reflect.Struct {
		var jsonFound bool
		for i := 0; i < val.NumField(); i++ {
			field := val.Type().Field(i)
			if strings.HasPrefix(field.Name, "JSON") {
				jsonField := val.Field(i)
				if jsonField.IsValid() && jsonField.Kind() == reflect.Ptr && !jsonField.IsNil() {
					jsonFound = true

					if !isSuccessField(field.Name, meta.StatusCode) {
						parsed, err = errutil.UnwrapFailure(
							fmt.Errorf("%+v", jsonField.Interface()),
							raw,
							meta.StatusCode,
							func([]byte) *T { return nil },
						)
						return parsed, meta, err
					}
					break
				}
			}
		}

		if !jsonFound {
			parsed, err = errutil.UnwrapFailure(errors.New("no populated JSON* field"), raw, meta.StatusCode, func([]byte) *T { return nil })
			return parsed, meta, err
		}
	}

	return parsed, meta, nil
}

// Generated clients use either an exact response code (JSON201) or a range (JSON2XX).
func isSuccessField(name string, status int) bool {
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return false
	}
	if name == "JSON2XX" {
		return true
	}
	code, err := strconv.Atoi(strings.TrimPrefix(name, "JSON"))
	return err == nil && code == status
}
