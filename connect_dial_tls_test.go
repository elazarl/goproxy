package goproxy_test

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/elazarl/goproxy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type closeRecordingConn struct {
	net.Conn
	closed *atomic.Bool
}

func (c *closeRecordingConn) Close() error {
	c.closed.Store(true)
	return c.Conn.Close()
}

func TestConnectDialToHTTPSProxyWithoutTLSClientConfig(t *testing.T) {
	upstream := httptest.NewTLSServer(http.NotFoundHandler())
	defer upstream.Close()

	proxy := goproxy.NewProxyHttpServer()
	proxy.Tr = &http.Transport{}
	dial := proxy.NewConnectDialToProxy("https://" + upstream.Listener.Addr().String())
	require.NotNil(t, dial)

	var err error
	require.NotPanics(t, func() {
		var c net.Conn
		c, err = dial("tcp", "example.com:443")
		if c != nil {
			_ = c.Close()
		}
	})
	// The test server's certificate is self-signed, so the default verification rejects it.
	require.Error(t, err)
}

func TestConnectDialToHTTPSProxyClosesConnOnHandshakeError(t *testing.T) {
	upstream, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer upstream.Close()
	go func() {
		for {
			c, err := upstream.Accept()
			if err != nil {
				return
			}
			// Not a TLS server: the client's handshake fails on this reply.
			_, _ = c.Write([]byte("HTTP/1.1 400 Bad Request\r\n\r\n"))
			_ = c.Close()
		}
	}()

	var closed atomic.Bool
	proxy := goproxy.NewProxyHttpServer()
	proxy.Tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		c, err := (&net.Dialer{}).DialContext(ctx, network, addr)
		if err != nil {
			return nil, err
		}
		return &closeRecordingConn{Conn: c, closed: &closed}, nil
	}
	dial := proxy.NewConnectDialToProxy("https://" + upstream.Addr().String())
	require.NotNil(t, dial)

	c, err := dial("tcp", "example.com:443")
	require.Error(t, err)
	require.Nil(t, c)
	assert.True(t, closed.Load(), "the connection to the proxy must be closed when the TLS handshake fails")
}
