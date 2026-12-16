package main

import (
	"errors"
	"net/http"
	"strings"
	"sync"

	"github.com/lqqyt2423/go-mitmproxy/proxy"
)

// One instance per Android listener. Never retry a failed request ourselves.
// Subsequent CONNECTs to the same authority keep end-to-end TLS.
type androidTLSFallback struct {
	proxy.BaseAddon
	tunnels sync.Map
}

func (a *androidTLSFallback) intercept(r *http.Request) bool {
	_, tunnel := a.tunnels.Load(strings.ToLower(r.Host))
	return r.Method != http.MethodConnect || !tunnel
}

func (a *androidTLSFallback) HTTPConnectError(f *proxy.Flow, err error) {
	var client *proxy.ClientHandshakeError
	if !errors.As(err, &client) {
		return
	}
	switch client.Err.Error() {
	case "remote error: tls: unknown certificate", "remote error: tls: unknown certificate authority", "remote error: tls: bad certificate":
		a.tunnels.Store(strings.ToLower(f.Request.URL.Host), true)
	}
}
