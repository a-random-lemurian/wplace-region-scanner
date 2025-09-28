package main

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"net/http/cookiejar"
	"time"

	utls "github.com/refraction-networking/utls"
	"github.com/rs/zerolog"
	"golang.org/x/net/http2"
)

func newUTLSClient(helloID utls.ClientHelloID, baseLog *zerolog.Logger) (*http.Client, error) {
	log := baseLog.With().Str("subsystem", "utls").Logger()

	log.Trace().Msg("Creating UTLS client")

	jar, _ := cookiejar.New(nil)

	baseDialer := &net.Dialer{
		Timeout:   10 * time.Second,
		KeepAlive: 30 * time.Second,
	}

	// http2.Transport allows a custom DialTLS hook.
	h2tr := &http2.Transport{
		// DialTLS is called for TLS connections; return a net.Conn that has already completed
		// a uTLS handshake and negotiated ALPN "h2".
		DialTLS: func(network, addr string, cfg *tls.Config /* type is *tls.Config in stdlib; utls.Config is compatible */) (net.Conn, error) {
			// Establish raw TCP
			rawConn, err := baseDialer.DialContext(context.Background(), network, addr)
			if err != nil {
				return nil, err
			}

			log.Debug().Msgf("opened TCP connection to %s (%s)", addr, rawConn.RemoteAddr())

			// prepare utls config - advertise HTTP/2
			host := addr
			if i := lastIndex(addr, ':'); i != -1 {
				host = addr[:i]
			}
			utcfg := &utls.Config{
				ServerName: host,
				NextProtos: []string{"h2", "http/1.1"},
			}

			uconn := utls.UClient(rawConn, utcfg, helloID)
			if err := uconn.Handshake(); err != nil {
				rawConn.Close()
				log.Error().Err(err).Msg("handshake failure")
				return nil, err
			}

			cs := uconn.ConnectionState()
			log.Debug().Msgf("uTLS negotiated proto: %q, cipher: %v", cs.NegotiatedProtocol, cs.CipherSuite)
			return uconn, nil
		},
	}

	// build http.Client that uses the http2.Transport as its RoundTripper
	client := &http.Client{
		Transport: h2tr,
		Jar:       jar,
		Timeout:   30 * time.Second,
	}

	return client, nil
}

func lastIndex(s string, b byte) int {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == b {
			return i
		}
	}
	return -1
}
