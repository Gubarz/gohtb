package common

import (
	"errors"
	"io"
	"net/http"

	"github.com/gubarz/gohtb/internal/errutil"
)

// ReadDownload keeps error bodies in the metadata and never returns them as files.
func ReadDownload(resp *http.Response, err error) ([]byte, ResponseMeta, error) {
	var raw []byte
	if resp != nil && resp.Body != nil {
		defer resp.Body.Close()
		if err == nil {
			raw, err = io.ReadAll(resp.Body)
		}
	}
	meta := responseMeta(resp, raw)
	if err == nil && meta.StatusCode >= http.StatusOK && meta.StatusCode < http.StatusMultipleChoices {
		if len(raw) > 0 {
			return raw, meta, nil
		}
		err = errors.New("empty download")
	}

	_, apiErr := errutil.UnwrapFailure(err, raw, meta.StatusCode, func([]byte) []byte { return nil })
	return nil, meta, apiErr
}
