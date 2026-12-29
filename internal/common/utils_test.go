package common

import (
	"sync"
	"testing"
)

func TestConcurrentHTMLPolicies(t *testing.T) {
	const input = "<strong>hello</strong><script>bad()</script>"
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if got := StrictHTML(input); got != "hello" {
				t.Errorf("StrictHTML returned %q", got)
			}
			if got := SanitizeHTML(input); got != "<strong>hello</strong>" {
				t.Errorf("SanitizeHTML returned %q", got)
			}
		}()
	}
	wg.Wait()
}
