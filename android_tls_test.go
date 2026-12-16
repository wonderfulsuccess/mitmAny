package main

import (
	"errors"
	"net/http"
	"net/url"
	"testing"

	"github.com/lqqyt2423/go-mitmproxy/proxy"
)

func TestAndroidTLSFallback(t *testing.T) {
	a := &androidTLSFallback{}
	r := &http.Request{Method: "CONNECT", Host: "API.example:443"}
	f := &proxy.Flow{Request: &proxy.Request{URL: &url.URL{Host: "api.example:443"}}}
	alert := errors.New("remote error: tls: unknown certificate")
	a.HTTPConnectError(f, alert)
	a.HTTPConnectError(f, &proxy.ClientHandshakeError{Err: errors.New("EOF")})
	if !a.intercept(r) {
		t.Fatal("upstream or EOF triggered tunnel")
	}
	a.HTTPConnectError(f, &proxy.ClientHandshakeError{Err: alert})
	if a.intercept(r) || !(&androidTLSFallback{}).intercept(r) {
		t.Fatal("expected session-local tunnel")
	}
	for _, r.Host = range []string{"api.example:8443", "cdn.example:443"} {
		if !a.intercept(r) {
			t.Fatal(r.Host)
		}
	}
}

func TestAndroidCertificateAlerts(t *testing.T) {
	for _, alert := range []string{"unknown certificate authority", "bad certificate", "unknown certificate"} {
		t.Run(alert, func(t *testing.T) {
			a := &androidTLSFallback{}
			host := "gateway.example:443"
			f := &proxy.Flow{Request: &proxy.Request{URL: &url.URL{Host: host}}}
			a.HTTPConnectError(f, &proxy.ClientHandshakeError{Err: errors.New("remote error: tls: " + alert)})
			if a.intercept(&http.Request{Method: "CONNECT", Host: host}) || !a.intercept(&http.Request{Method: "GET", Host: host}) {
				t.Fatal("only CONNECT should switch to tunneling")
			}
		})
	}
}
