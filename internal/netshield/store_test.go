package netshield

import (
	"net/http"
	"testing"
)

func TestRedirectOnlyWithinHost(t *testing.T) {
	mk := func(u string) *http.Request { r, _ := http.NewRequest("GET", u, nil); return r }
	first := mk("https://raw.githubusercontent.com/x")
	if err := httpClient.CheckRedirect(mk("https://raw.githubusercontent.com/y"), []*http.Request{first}); err != nil {
		t.Errorf("same host: %v", err)
	}
	if err := httpClient.CheckRedirect(mk("https://evil.example/list.txt"), []*http.Request{first}); err == nil {
		t.Error("a redirect to another host was followed")
	}
	if err := httpClient.CheckRedirect(mk("http://raw.githubusercontent.com/y"), []*http.Request{first}); err == nil {
		t.Error("a redirect to http was followed")
	}
}
