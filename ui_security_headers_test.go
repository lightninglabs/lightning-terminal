package terminal

import (
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"
)

// TestInlineScriptHashes tests that the hashes of inline scripts are
// calculated, and that scripts with a src attribute are ignored.
func TestInlineScriptHashes(t *testing.T) {
	t.Parallel()

	script := `window.foo = "bar";`
	hash := sha256.Sum256([]byte(script))
	expected := "'sha256-" + base64.StdEncoding.EncodeToString(hash[:]) +
		"'"

	html := `<html><head>
<script defer="defer" src="/static/js/main.js"></script>
<script>` + script + `</script>
<SCRIPT type="text/javascript">   </SCRIPT>
</head></html>`

	require.Equal(t, []string{expected}, inlineScriptHashes([]byte(html)))
	require.Empty(t, inlineScriptHashes([]byte("<html></html>")))
}

// TestUISecurityHeaders tests the security headers that are set on the web
// UI's responses.
func TestUISecurityHeaders(t *testing.T) {
	t.Parallel()

	script := "console.log(1)"
	hash := sha256.Sum256([]byte(script))
	scriptHash := "'sha256-" + base64.StdEncoding.EncodeToString(hash[:]) +
		"'"

	uiFiles := fstest.MapFS{
		"index.html": &fstest.MapFile{
			Data: []byte("<script>" + script + "</script>"),
		},
	}

	headers := newUISecurityHeaders(uiFiles)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Host = "localhost:8443"
	resp := httptest.NewRecorder()
	headers.set(resp, req)

	require.Equal(t, "DENY", resp.Header().Get("X-Frame-Options"))
	require.Equal(
		t, "nosniff", resp.Header().Get("X-Content-Type-Options"),
	)

	csp := resp.Header().Get("Content-Security-Policy")
	directives := make(map[string]string)
	for _, d := range strings.Split(csp, "; ") {
		name, value, _ := strings.Cut(d, " ")
		directives[name] = value
	}

	require.Equal(t, "'none'", directives["frame-ancestors"])
	require.Equal(t, "'self'", directives["default-src"])
	require.Equal(t, "'self' "+scriptHash, directives["script-src"])
	require.NotContains(t, directives["script-src"], "unsafe")
	require.Equal(
		t, "'self' wss://localhost:8443 ws://localhost:8443",
		directives["connect-src"],
	)
	require.Equal(t, "'none'", directives["object-src"])

	// An unexpected Host header is never put into the header.
	req.Host = "evil.com; script-src *"
	resp = httptest.NewRecorder()
	headers.set(resp, req)

	csp = resp.Header().Get("Content-Security-Policy")
	require.Contains(t, csp, "connect-src 'self'; ")
	require.NotContains(t, csp, "evil.com")

	// IPv6 hosts are allowed.
	req.Host = "[::1]:8443"
	resp = httptest.NewRecorder()
	headers.set(resp, req)
	require.Contains(
		t, resp.Header().Get("Content-Security-Policy"),
		"connect-src 'self' wss://[::1]:8443 ws://[::1]:8443",
	)

	// Without an index.html, only 'self' is allowed for scripts.
	headers = newUISecurityHeaders(fstest.MapFS{})
	resp = httptest.NewRecorder()
	headers.set(resp, req)
	require.Contains(
		t, resp.Header().Get("Content-Security-Policy"),
		"script-src 'self'; ",
	)
}
