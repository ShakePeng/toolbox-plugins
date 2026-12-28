package main

import (
	"github.com/egoist/mygo/netproxy"
	"net/http"
)

func newHTTPClient(useSystemProxy bool) *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = nil
	if useSystemProxy {
		tr.Proxy = netproxy.Proxy
	}
	return &http.Client{Transport: tr}
}
