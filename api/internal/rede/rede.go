// Package rede impede que a página avaliada alcance endereços internos (SSRF).
//
// Todo o tráfego do navegador passa por este proxy. O endereço IP é validado no
// momento da conexão, depois da resolução de DNS, o que cobre redirecionamentos
// e DNS rebinding.
package rede

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

// ErrBloqueado indica um destino que não pode ser avaliado pelo serviço público.
var ErrBloqueado = errors.New("endereço de rede interna ou reservada")

var reservados = func() []netip.Prefix {
	var ps []netip.Prefix
	for _, s := range []string{
		"0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24", "192.88.99.0/24",
		"198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4",
		"::/96", "64:ff9b::/96", "64:ff9b:1::/48", "100::/64", "2001::/23", "2001:db8::/32", "2002::/16", "fec0::/10",
	} {
		ps = append(ps, netip.MustParsePrefix(s))
	}
	return ps
}()

// IPPublico informa se o endereço é roteável na internet.
func IPPublico(ip netip.Addr) bool {
	ip = ip.Unmap().WithZone("")
	if !ip.IsValid() || !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return false
	}
	for _, p := range reservados {
		if p.Contains(ip) {
			return false
		}
	}
	return true
}

// ValidarURL aceita apenas http e https, sem credenciais embutidas.
func ValidarURL(s string) (*url.URL, error) {
	s = strings.TrimSpace(s)
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Hostname() == "" {
		return nil, errors.New("endereço inválido")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, errors.New("use um endereço http ou https")
	}
	if u.User != nil {
		return nil, errors.New("não inclua usuário e senha no endereço")
	}
	return u, nil
}

// Proxy é um proxy HTTP local com limite de dados.
type Proxy struct {
	Endereco  string
	bloqueios atomic.Int64
	bytes     atomic.Int64
	limite    int64
	servidor  *http.Server
	discador  *net.Dialer
	cliente   *http.Transport
	local     bool
}

// NovoProxy inicia o proxy. Com permitirLocal, que só a CLI usa, redes internas são aceitas.
func NovoProxy(permitirLocal bool, limiteBytes int64) (*Proxy, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	p := &Proxy{Endereco: ln.Addr().String(), limite: limiteBytes, local: permitirLocal}
	p.discador = &net.Dialer{Timeout: 10 * time.Second, Control: p.controlar}
	p.cliente = &http.Transport{DialContext: p.discar, ResponseHeaderTimeout: 20 * time.Second}
	p.servidor = &http.Server{Handler: p, ReadHeaderTimeout: 10 * time.Second}
	go p.servidor.Serve(ln) //nolint:errcheck // encerra em Fechar
	return p, nil
}

// Fechar encerra o proxy.
func (p *Proxy) Fechar() { p.servidor.Close(); p.cliente.CloseIdleConnections() }

// Bloqueios informa quantas conexões foram recusadas.
func (p *Proxy) Bloqueios() int64 { return p.bloqueios.Load() }

// controlar é chamado com o IP já resolvido, logo antes de conectar.
func (p *Proxy) controlar(_, endereco string, _ syscall.RawConn) error {
	if p.local {
		return nil
	}
	ap, err := netip.ParseAddrPort(endereco)
	if err != nil || !IPPublico(ap.Addr()) {
		p.bloqueios.Add(1)
		return ErrBloqueado
	}
	if ap.Port() != 80 && ap.Port() != 443 {
		p.bloqueios.Add(1)
		return fmt.Errorf("porta %d não permitida", ap.Port())
	}
	return nil
}

func (p *Proxy) discar(ctx context.Context, rede, end string) (net.Conn, error) {
	c, err := p.discador.DialContext(ctx, rede, end)
	if err != nil {
		return nil, err
	}
	return &contada{Conn: c, p: p}, nil
}

// contada interrompe a leitura quando a avaliação excede o limite de dados.
type contada struct {
	net.Conn
	p *Proxy
}

func (c *contada) Read(b []byte) (int, error) {
	if c.p.bytes.Load() > c.p.limite {
		return 0, errors.New("limite de dados excedido")
	}
	n, err := c.Conn.Read(b)
	c.p.bytes.Add(int64(n))
	return n, err
}

func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodConnect {
		p.tunel(w, r)
		return
	}
	if !r.URL.IsAbs() || r.URL.Scheme != "http" {
		http.Error(w, "requisição inválida", http.StatusBadRequest)
		return
	}
	req := r.Clone(r.Context())
	req.RequestURI = ""
	for _, h := range []string{"Proxy-Connection", "Proxy-Authorization", "Connection", "Upgrade"} {
		req.Header.Del(h)
	}
	resp, err := p.cliente.RoundTrip(req)
	if err != nil {
		http.Error(w, "destino indisponível", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	for k, vs := range resp.Header {
		for _, v := range vs {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body) //nolint:errcheck // o navegador percebe a interrupção
}

func (p *Proxy) tunel(w http.ResponseWriter, r *http.Request) {
	destino, err := p.discar(r.Context(), "tcp", r.Host)
	if err != nil {
		http.Error(w, "destino indisponível", http.StatusBadGateway)
		return
	}
	defer destino.Close()
	hj, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "não suportado", http.StatusInternalServerError)
		return
	}
	cliente, buf, err := hj.Hijack()
	if err != nil {
		return
	}
	defer cliente.Close()
	if _, err := io.WriteString(cliente, "HTTP/1.1 200 OK\r\n\r\n"); err != nil {
		return
	}
	fim := make(chan struct{}, 2)
	go func() { io.Copy(destino, buf); fim <- struct{}{} }()     //nolint:errcheck
	go func() { io.Copy(cliente, destino); fim <- struct{}{} }() //nolint:errcheck
	<-fim
}
