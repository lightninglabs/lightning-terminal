package terminal

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io/fs"
	"net/http"
	"regexp"
	"strings"
)

var (
	// inlineScriptRegex matches the content of inline <script> tags, i.e.
	// script tags without a src attribute.
	inlineScriptRegex = regexp.MustCompile(
		`(?is)<script(?:\s+[^>]*)?>(.*?)</script>`,
	)

	// scriptSrcAttrRegex matches a src attribute in a <script> tag.
	scriptSrcAttrRegex = regexp.MustCompile(`(?i)<script[^>]*\ssrc\s*=`)

	// validHostRegex matches the HTTP Host values that we're willing to put
	// into the Content-Security-Policy header.
	validHostRegex = regexp.MustCompile(`^[A-Za-z0-9.\-]+(:[0-9]+)?$|` +
		`^\[[0-9A-Fa-f:.]+\](:[0-9]+)?$`)
)

// uiSecurityHeaders sets the security related HTTP headers on the responses
// that serve the web UI's static files.
type uiSecurityHeaders struct {
	// scriptSrc is the script-src directive of the Content-Security-Policy.
	scriptSrc string
}

// newUISecurityHeaders creates the security headers for the web UI. The given
// file system holds the UI's build output. If it has an index.html with
// inline scripts, the hashes of those scripts are allowed in the
// Content-Security-Policy, so that no 'unsafe-inline' is needed for scripts.
func newUISecurityHeaders(uiFiles fs.FS) *uiSecurityHeaders {
	scriptSrc := []string{"'self'"}

	indexHTML, err := fs.ReadFile(uiFiles, "index.html")
	if err == nil {
		scriptSrc = append(scriptSrc, inlineScriptHashes(indexHTML)...)
	}

	return &uiSecurityHeaders{
		scriptSrc: strings.Join(scriptSrc, " "),
	}
}

// inlineScriptHashes returns the CSP hash sources of all inline scripts in the
// given HTML document.
func inlineScriptHashes(html []byte) []string {
	var hashes []string
	for _, match := range inlineScriptRegex.FindAllSubmatchIndex(html, -1) {
		tag := html[match[0]:match[1]]
		if scriptSrcAttrRegex.Match(tag) {
			continue
		}

		content := html[match[2]:match[3]]
		if len(strings.TrimSpace(string(content))) == 0 {
			continue
		}

		hash := sha256.Sum256(content)
		hashes = append(hashes, fmt.Sprintf(
			"'sha256-%s'", base64.StdEncoding.EncodeToString(
				hash[:],
			),
		))
	}

	return hashes
}

// contentSecurityPolicy returns the Content-Security-Policy for the given
// request.
func (h *uiSecurityHeaders) contentSecurityPolicy(req *http.Request) string {
	// The UI uses gRPC web over a WebSocket for streaming calls. Not all
	// browsers match WebSocket URLs with 'self', so we explicitly allow
	// WebSockets to the host that serves the UI.
	connectSrc := "'self'"
	if validHostRegex.MatchString(req.Host) {
		connectSrc = fmt.Sprintf("'self' wss://%s ws://%s", req.Host,
			req.Host)
	}

	directives := []string{
		"default-src 'self'",
		"script-src " + h.scriptSrc,
		// The UI's styled-components and emotion styles are injected
		// at runtime as inline <style> elements.
		"style-src 'self' 'unsafe-inline'",
		"img-src 'self' data: blob:",
		"font-src 'self' data:",
		"connect-src " + connectSrc,
		// The UI embeds YouTube videos in its tour.
		"frame-src https://www.youtube.com " +
			"https://www.youtube-nocookie.com",
		"worker-src 'self' blob:",
		"object-src 'none'",
		"base-uri 'self'",
		"form-action 'self'",
		// Don't allow the UI to be framed by any other site.
		"frame-ancestors 'none'",
	}

	return strings.Join(directives, "; ")
}

// set sets the security headers on the given response.
func (h *uiSecurityHeaders) set(resp http.ResponseWriter,
	req *http.Request) {

	header := resp.Header()
	header.Set("Content-Security-Policy", h.contentSecurityPolicy(req))

	// X-Frame-Options is the legacy equivalent of frame-ancestors for
	// browsers that don't support CSP level 2.
	header.Set("X-Frame-Options", "DENY")
	header.Set("X-Content-Type-Options", "nosniff")
}
