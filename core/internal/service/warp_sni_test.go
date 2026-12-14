package service

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

// The manifest's names: host names only, each once, lower case, at most
// maxWarpSNI; a manifest without them is an empty list.
func TestParseWarpSNI(t *testing.T) {
	got, err := parseWarpSNI([]byte(`{"relays":{},"warp":{"sni":["Chat.OpenAI.com"," www.chatgpt.com ","chat.openai.com","not a name","https://x.example/","localhost"]}}`))
	if err != nil || !slices.Equal(got, []string{"chat.openai.com", "www.chatgpt.com"}) {
		t.Fatalf("%q %v", got, err)
	}
	if got, err := parseWarpSNI([]byte(`{"platforms":{}}`)); err != nil || len(got) != 0 {
		t.Fatalf("%q %v", got, err)
	}
	if _, err := parseWarpSNI([]byte(`<html>`)); err == nil {
		t.Fatal("not JSON")
	}
	many := `{"warp":{"sni":[` + strings.TrimSuffix(strings.Repeat(`"a.example","b.example","c.example","d.example","e.example","f.example",`, 1)+`"g.example","h.example","i.example","j.example","k.example","l.example",`, ",") + `]}}`
	if got, _ := parseWarpSNI([]byte(many)); len(got) != maxWarpSNI {
		t.Fatalf("%d names", len(got))
	}
}

// A source with a list wins over one without (a mirror's older copy), even
// when that one answers first; no list anywhere is an empty answer.
func TestFetchWarpSNIPrefersAList(t *testing.T) {
	serve := func(body string, wait time.Duration) string {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(wait)
			_, _ = w.Write([]byte(body))
		}))
		t.Cleanup(srv.Close)
		return srv.URL
	}
	old := serve(`{"relays":{}}`, 0)
	fresh := serve(`{"warp":{"sni":["chat.openai.com"]}}`, 100*time.Millisecond)
	if got, err := fetchWarpSNIFrom(t.Context(), []string{fresh, old}); err != nil || !slices.Equal(got, []string{"chat.openai.com"}) {
		t.Fatalf("%q %v", got, err)
	}
	if got, err := fetchWarpSNIFrom(t.Context(), []string{old, serve("nope", 0)}); err != nil || len(got) != 0 {
		t.Fatalf("%q %v", got, err)
	}
	if _, err := fetchWarpSNIFrom(t.Context(), []string{serve("nope", 0)}); err == nil {
		t.Fatal("no source answered")
	}
}
