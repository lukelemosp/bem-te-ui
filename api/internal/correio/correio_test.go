package correio

import (
	"bytes"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

const link = "https://bemteui.com.br/r/7Kq2mVx9#pR4tYw8Z"

var validade = time.Date(2026, 12, 31, 17, 32, 0, 0, time.UTC)

func exemplo(t *testing.T) Mensagem {
	t.Helper()
	m, err := RelatorioPronto(link, validade)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestRelatorioPronto(t *testing.T) {
	m := exemplo(t)
	html, err := m.HTML()
	if err != nil {
		t.Fatal(err)
	}
	texto, err := m.Texto()
	if err != nil {
		t.Fatal(err)
	}
	for nome, s := range map[string]string{"html": html, "texto": texto} {
		for _, quer := range []string{link, "31/12/2026, 14h32", m.Titulo} {
			if !strings.Contains(s, quer) {
				t.Errorf("%s sem %q", nome, quer)
			}
		}
	}
	// Nada pode ser carregado de fora: nem imagem, nem fonte, nem script.
	if x := regexp.MustCompile(`(?i)src="(?:[^c]|c[^i])|url\(|@import|<link|<script`).FindString(html); x != "" {
		t.Errorf("recurso externo: %q", x)
	}
	if len(html) > 100_000 {
		t.Errorf("o Gmail corta mensagens perto de 102 KB; esta tem %d", len(html))
	}
	// BEMTEUI_PREVIA=pasta grava a prévia para conferir no navegador.
	if pasta := os.Getenv("BEMTEUI_PREVIA"); pasta != "" {
		bruto, err := m.Montar("Pombo-correio do Bem-te-UI <pombo@bemteui.com.br>", "voce@exemplo.com.br")
		if err != nil {
			t.Fatal(err)
		}
		for nome, b := range map[string][]byte{"previa.html": []byte(html), "previa.txt": []byte(texto), "previa.eml": bruto} {
			if err := os.WriteFile(pasta+"/"+nome, b, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestLinkDeForaRecusado(t *testing.T) {
	for _, l := range []string{"http://bemteui.com.br/r/a", "https://exemplo.com/r/a", "https://bemteui.com.br.exemplo.com/r/a",
		"https://bemteui.com.br@exemplo.com/r/a", "https://x@bemteui.com.br/r/a", "https://bemteui.com.br/sair", "javascript:alert(1)", ""} {
		if _, err := RelatorioPronto(l, validade); err == nil {
			t.Errorf("aceitou %q", l)
		}
	}
}

func TestMontar(t *testing.T) {
	b, err := exemplo(t).Montar("Pombo-correio do Bem-te-UI <pombo@bemteui.com.br>", "voce@exemplo.com.br")
	if err != nil {
		t.Fatal(err)
	}
	msg, err := mail.ReadMessage(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if s, _ := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject")); s != exemplo(t).Assunto {
		t.Errorf("assunto %q", s)
	}
	_, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	if err != nil {
		t.Fatal(err)
	}
	var tipos []string
	r := multipart.NewReader(msg.Body, params["boundary"])
	for {
		p, err := r.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		tipo, ps, _ := mime.ParseMediaType(p.Header.Get("Content-Type"))
		tipos = append(tipos, tipo+p.Header.Get("Content-ID"))
		if tipo != "multipart/alternative" {
			continue
		}
		dentro := multipart.NewReader(p, ps["boundary"])
		for {
			q, err := dentro.NextPart()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			corpo, _ := io.ReadAll(q)
			if !strings.Contains(string(corpo), "O pombo-correio chegou!") {
				t.Error("versão sem o título")
			}
			tipos = append(tipos, q.Header.Get("Content-Type"))
		}
	}
	quer := "multipart/alternative|text/plain; charset=utf-8|text/html; charset=utf-8|image/png<logo>|image/png<pombo>"
	if s := strings.Join(tipos, "|"); s != quer {
		t.Errorf("partes %s", s)
	}
}

func TestEnderecoNaoInjetaCabecalho(t *testing.T) {
	for _, para := range []string{"a@b.com\r\nBcc: x@y.com", "a@b.com, x@y.com", "sem-arroba", ""} {
		_, err := exemplo(t).Montar("pombo@bemteui.com.br", para)
		if err == nil {
			t.Errorf("aceitou %q", para)
		} else if para != "" && strings.Contains(err.Error(), para) {
			t.Error("o erro repete o endereço")
		}
	}
}
