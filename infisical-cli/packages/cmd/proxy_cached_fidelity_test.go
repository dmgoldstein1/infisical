package cmd

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Pins the CodeQL go/reflected-xss disposition for writeCachedResponse: the
// CLI proxy cache replays stored upstream bytes verbatim. HTML-escaping here
// would corrupt cached API/SSE/binary bodies for every cache hit; this test
// FAILS if output encoding is ever applied on the cached path.
func TestWriteCachedResponsePreservesBytesExactly(t *testing.T) {
	payload := "data: {\"secret\":\"<script>alert(1)</script>\"}\n\n" + strings.Repeat("x\x00\xff", 500)
	cached := &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
		Body:       io.NopCloser(strings.NewReader(payload)),
	}
	rec := httptest.NewRecorder()
	writeCachedResponse(rec, cached)
	if got := rec.Body.String(); got != payload {
		t.Fatalf("cached relay mutated bytes: got %q want %q", got, payload)
	}
}
