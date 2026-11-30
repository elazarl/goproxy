// Package testutil contains helpers shared by the goproxy test suites.
package testutil

import (
	"crypto/tls"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

// ConstantHandler is an http.Handler that always writes the same body.
type ConstantHandler string

func (h ConstantHandler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	_, _ = io.WriteString(w, string(h))
}

// NewProxy serves proxy on an httptest.Server and returns a client that
// routes every request through it. TLS certificate errors are ignored so
// that MITM tests work. The server is closed when the test ends.
func NewProxy(t *testing.T, proxy http.Handler) (*http.Client, *httptest.Server) {
	t.Helper()
	s := httptest.NewServer(proxy)
	t.Cleanup(s.Close)
	return NewProxyClient(t, s.URL), s
}

// NewProxyClient returns an http.Client that routes every request through
// the proxy at proxyURL and ignores TLS certificate errors.
func NewProxyClient(t *testing.T, proxyURL string) *http.Client {
	t.Helper()
	u, err := url.Parse(proxyURL)
	require.NoError(t, err)
	return &http.Client{Transport: &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		Proxy:           http.ProxyURL(u),
	}}
}

// GetOrFail performs a GET request and returns the response body. It fails
// the test on any error.
func GetOrFail(t *testing.T, client *http.Client, url string) []byte {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	require.NoError(t, err)
	resp, err := client.Do(req)
	require.NoError(t, err, "cannot fetch %s", url)
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err, "cannot read the body of %s", url)
	return body
}
