package securetransport

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func makePeer(t *testing.T) (string, tls.Certificate, Store) {
	t.Helper()
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := Certificate(key)
	if err != nil {
		t.Fatal(err)
	}
	return ID(pub), cert, Store{Dir: t.TempDir()}
}
func allow(t *testing.T, s Store, id string) {
	t.Helper()
	if err := s.Allow(id); err != nil {
		t.Fatal(err)
	}
}
func TestMutualTLSAndRevocation(t *testing.T) {
	a, ac, as := makePeer(t)
	b, bc, bs := makePeer(t)
	c, cc, cs := makePeer(t)
	allow(t, as, b)
	allow(t, bs, a)
	allow(t, cs, a)
	srv := httptest.NewUnstartedServer(Authorize(as, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "echo") })))
	srv.TLS = ServerConfig(ac, as)
	srv.StartTLS()
	defer srv.Close()
	client := func(cert tls.Certificate, s Store, id string) *http.Client {
		t.Helper()
		cfg, err := ClientConfig(cert, s, id)
		if err != nil {
			t.Fatal(err)
		}
		tr := &http.Transport{TLSClientConfig: cfg}
		t.Cleanup(tr.CloseIdleConnections)
		return &http.Client{Transport: tr}
	}
	cb := client(bc, bs, a)
	resp, err := cb.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || string(body) != "echo" {
		t.Fatal(resp.StatusCode, string(body))
	}
	if _, err = client(cc, cs, a).Get(srv.URL); err == nil {
		t.Fatal("unknown client accepted", c)
	}
	allow(t, bs, c)
	if _, err = client(bc, bs, c).Get(srv.URL); err == nil {
		t.Fatal("wrong server accepted")
	}
	if _, err = ClientConfig(bc, bs, b); err == nil {
		t.Fatal("untrusted target accepted")
	}
	if err = as.Revoke(b); err != nil {
		t.Fatal(err)
	}
	resp, err = cb.Get(srv.URL)
	if err == nil {
		resp.Body.Close()
		if resp.StatusCode != 403 {
			t.Fatal("revoked peer accepted", resp.StatusCode)
		}
	}
	cb.CloseIdleConnections()
	if _, err = cb.Get(srv.URL); err == nil {
		t.Fatal("revoked peer handshake accepted")
	}
	allow(t, as, b)
	if _, err = cb.Get(srv.URL); err != nil {
		t.Fatal("repair failed", err)
	}
}
func TestStoreAndEndpoints(t *testing.T) {
	id, _, s := makePeer(t)
	allow(t, s, id)
	allow(t, s, id)
	ids, err := s.List()
	if err != nil || len(ids) != 1 || ids[0] != id {
		t.Fatal(ids, err)
	}
	if s.Allowed("../../x") || s.Allow("../../x") == nil {
		t.Fatal("invalid ID accepted")
	}
	if err = s.Revoke(id); err != nil || s.Allowed(id) {
		t.Fatal("revocation failed", err)
	}
	for _, addr := range []string{"0.0.0.0:80", "8.8.8.8:443", "localhost:443", "192.168.1.1:0", "[::1]:443"} {
		if Address(addr, false) == nil {
			t.Fatal("accepted", addr)
		}
	}
	for _, addr := range []string{"127.0.0.1:8787", "192.168.1.2:443", "10.0.0.2:1"} {
		if err = Address(addr, false); err != nil {
			t.Fatal(addr, err)
		}
	}
	for _, u := range []string{"http://127.0.0.1:9", "https://u@127.0.0.1:9", "https://127.0.0.1:9?x=1"} {
		if _, err = URL(u); err == nil {
			t.Fatal("accepted", u)
		}
	}
}
