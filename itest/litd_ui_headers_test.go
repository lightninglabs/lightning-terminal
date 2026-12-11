package itest

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/stretchr/testify/require"
)

// testUISecurityHeaders tests that the web UI is served with the security
// headers that prevent it from being framed by other sites, and that the
// headers are not added to the gRPC web and REST responses.
func testUISecurityHeaders(ctx context.Context, net *NetworkHarness,
	t *harnessTest) {

	cfg := net.Alice.Cfg

	get := func(path string) *http.Response {
		req, err := http.NewRequestWithContext(
			ctx, http.MethodGet,
			fmt.Sprintf("https://%s%s", cfg.LitAddr(), path), nil,
		)
		require.NoError(t.t, err)

		resp, err := client.Do(req)
		require.NoError(t.t, err)

		_, _ = io.Copy(io.Discard, resp.Body)
		require.NoError(t.t, resp.Body.Close())

		return resp
	}

	for _, path := range []string{"/", "/loop", "/static/unknown.js"} {
		resp := get(path)

		require.Equal(
			t.t, "DENY", resp.Header.Get("X-Frame-Options"), path,
		)
		require.Equal(
			t.t, "nosniff",
			resp.Header.Get("X-Content-Type-Options"), path,
		)

		csp := resp.Header.Get("Content-Security-Policy")
		require.Contains(t.t, csp, "frame-ancestors 'none'", path)
		require.Contains(t.t, csp, "default-src 'self'", path)
		require.Contains(t.t, csp, "connect-src 'self' wss://"+
			cfg.LitAddr(), path)
		require.False(
			t.t, strings.Contains(csp, "unsafe-eval"), path,
		)
	}

	// REST calls are handled before the static files, so they don't get
	// the UI's headers.
	resp := get("/v1/getinfo")
	require.Empty(t.t, resp.Header.Get("Content-Security-Policy"))
}
