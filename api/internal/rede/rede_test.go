package rede

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"testing"
)

func TestIPPublico(t *testing.T) {
	for _, s := range []string{"127.0.0.1", "10.1.2.3", "172.16.0.1", "192.168.0.1", "169.254.169.254", "100.64.0.1",
		"0.0.0.0", "224.0.0.1", "255.255.255.255", "::1", "::", "fd00:ec2::254", "fe80::1", "::ffff:127.0.0.1",
		"::ffff:169.254.169.254", "64:ff9b::a9fe:a9fe", "2002:7f00:1::", "::7f00:1"} {
		if IPPublico(netip.MustParseAddr(s)) {
			t.Errorf("%s deveria ser bloqueado", s)
		}
	}
	for _, s := range []string{"8.8.8.8", "1.1.1.1", "2606:4700:4700::1111", "::ffff:8.8.8.8"} {
		if !IPPublico(netip.MustParseAddr(s)) {
			t.Errorf("%s deveria ser aceito", s)
		}
	}
}

func TestValidarURL(t *testing.T) {
	for _, s := range []string{"", "file:///etc/passwd", "ftp://x.com", "javascript://x", "https://u:s@x.com", "http://"} {
		if _, err := ValidarURL(s); err == nil {
			t.Errorf("%q deveria ser recusado", s)
		}
	}
	if u, err := ValidarURL("exemplo.com.br"); err != nil || u.Scheme != "https" {
		t.Errorf("endereço sem esquema: %v %v", u, err)
	}
}

func buscar(t *testing.T, p *Proxy, alvo string) (int, string) {
	t.Helper()
	pu, _ := url.Parse("http://" + p.Endereco)
	c := &http.Client{Transport: &http.Transport{Proxy: func(*http.Request) (*url.URL, error) { return pu, nil }}}
	r, err := c.Get(alvo)
	if err != nil {
		return 0, err.Error()
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(r.Body)
	return r.StatusCode, string(b)
}

func TestProxyBloqueiaRedeInterna(t *testing.T) {
	interno := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "segredo") }))
	defer interno.Close()
	porta := interno.URL[strings.LastIndex(interno.URL, ":"):]
	p, err := NovoProxy(false, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Fechar()
	// localhost passa pelo DNS, então cobre também nomes que apontam para IP interno.
	for _, a := range []string{interno.URL, "http://localhost" + porta, "http://[::ffff:127.0.0.1]" + porta, "http://2130706433" + porta, "https://127.0.0.1" + porta} {
		if _, corpo := buscar(t, p, a); strings.Contains(corpo, "segredo") {
			t.Errorf("%s vazou conteúdo interno", a)
		}
	}
	if p.Bloqueios() == 0 {
		t.Error("nenhum bloqueio registrado")
	}
}

func TestProxyLocalELimite(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, strings.Repeat("a", 1<<20)) }))
	defer s.Close()
	p, _ := NovoProxy(true, 100<<10)
	defer p.Fechar()
	st, corpo := buscar(t, p, s.URL)
	if st != 200 || len(corpo) == 0 || len(corpo) >= 1<<20 {
		t.Errorf("limite não aplicado: %d, %d bytes", st, len(corpo))
	}
}
