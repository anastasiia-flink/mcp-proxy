package upstream

import (
	"crypto/tls"
	"net/http"
	"time"
)

// NewClient returns the single *http.Client shared by every upstream call.
// It deliberately does not set Client.Timeout — the only per-call timeout
// mechanism is context.WithTimeout in the tool handler, so there is exactly
// one timeout source to reason about.
//
// tlsSkipVerify disables upstream certificate verification for ALL
// upstreams (needed for upstreams serving self-signed certs, e.g. an
// in-cluster argocd-server).
// ponytail: global toggle on the shared client; make it per-upstream config
// if one config ever mixes trusted and self-signed upstreams.
func NewClient(tlsSkipVerify bool) *http.Client {
	transport := &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
		IdleConnTimeout:     90 * time.Second,
	}
	if tlsSkipVerify {
		transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	}
	return &http.Client{Transport: transport}
}
