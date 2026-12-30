// Package correio monta os e-mails do Bem-te-UI, levados pelo pombo-correio.
// Todos usam o mesmo modelo: cabeçalho, corpo, botão, aviso e rodapé.
package correio

import (
	"bytes"
	"embed"
	"encoding/base64"
	"errors"
	htmltemplate "html/template"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"net/textproto"
	"net/url"
	"strings"
	texttemplate "text/template"
	"time"
)

//go:embed modelo.html modelo.txt imagens/*.png
var arquivos embed.FS

var (
	modeloHTML  = htmltemplate.Must(htmltemplate.ParseFS(arquivos, "modelo.html"))
	modeloTexto = texttemplate.Must(texttemplate.ParseFS(arquivos, "modelo.txt"))
	brasilia    = time.FixedZone("horário de Brasília", -3*60*60)
)

// Botao leva a pessoa a um endereço.
type Botao struct{ Texto, Endereco string }

// Mensagem é o conteúdo de um e-mail. Botao e Aviso são opcionais.
type Mensagem struct {
	Assunto    string
	Previa     string // Aparece ao lado do assunto na caixa de entrada.
	Titulo     string
	Paragrafos []string
	Botao      *Botao
	Aviso      string
	Motivo     string // Por que a pessoa recebeu, no rodapé.
}

// RelatorioPronto avisa que o link do relatório foi criado. O texto é fixo e não cita o site
// avaliado: como qualquer pessoa pode pedir o envio, um nome ali serviria para golpes.
func RelatorioPronto(link string, validade time.Time) (Mensagem, error) {
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "https" || u.Host != "bemteui.com.br" || u.User != nil || !strings.HasPrefix(u.Path, "/r/") {
		return Mensagem{}, errors.New("o link do relatório precisa ser do próprio site")
	}
	return Mensagem{
		Assunto:    "Seu relatório do Bem-te-UI chegou",
		Previa:     "O link vale por 48 horas.",
		Titulo:     "O pombo-correio chegou!",
		Paragrafos: []string{"Ele trouxe o link do relatório que você pediu. É só abrir para ver o que já funciona bem e o que pode melhorar."},
		Botao:      &Botao{"Abrir o relatório", u.String()},
		Aviso: "O link vale até " + validade.In(brasilia).Format("02/01/2006, 15h04") +
			" (horário de Brasília). Depois, o relatório é apagado. Quem tiver o link pode abri-lo, então compartilhe com cuidado.",
		Motivo: "Você recebeu esta mensagem porque alguém pediu este link em bemteui.com.br. Não foi você? Pode ignorar: não guardamos o seu endereço.",
	}, nil
}

// HTML gera a versão visual. As imagens são citadas por cid e vão dentro do e-mail.
func (m Mensagem) HTML() (string, error) {
	var b bytes.Buffer
	err := modeloHTML.ExecuteTemplate(&b, "modelo.html", m)
	return b.String(), err
}

// Texto gera a versão sem formatação.
func (m Mensagem) Texto() (string, error) {
	var b bytes.Buffer
	err := modeloTexto.Execute(&b, m)
	return b.String(), err
}

// Montar gera o e-mail completo, pronto para um serviço de envio. As imagens vão embutidas:
// nada é carregado de fora, então não há como saber se a pessoa abriu a mensagem.
func (m Mensagem) Montar(de, para string) ([]byte, error) {
	remetente, err := mail.ParseAddress(de)
	if err != nil {
		return nil, errors.New("remetente inválido")
	}
	destino, err := mail.ParseAddress(para)
	if err != nil {
		return nil, errors.New("e-mail inválido") // Sem repetir o endereço, que não pode ir para o log.
	}
	texto, err := m.Texto()
	if err != nil {
		return nil, err
	}
	html, err := m.HTML()
	if err != nil {
		return nil, err
	}

	var versoes bytes.Buffer
	alternativas := multipart.NewWriter(&versoes)
	for _, v := range []struct{ tipo, corpo string }{{"text/plain", texto}, {"text/html", html}} {
		p, err := alternativas.CreatePart(textproto.MIMEHeader{
			"Content-Type": {v.tipo + "; charset=utf-8"}, "Content-Transfer-Encoding": {"quoted-printable"}})
		if err != nil {
			return nil, err
		}
		q := quotedprintable.NewWriter(p)
		if _, err = io.WriteString(q, v.corpo); err == nil {
			err = q.Close()
		}
		if err != nil {
			return nil, err
		}
	}
	if err := alternativas.Close(); err != nil {
		return nil, err
	}

	var corpo bytes.Buffer
	partes := multipart.NewWriter(&corpo)
	p, err := partes.CreatePart(textproto.MIMEHeader{
		"Content-Type": {"multipart/alternative; boundary=" + alternativas.Boundary()}})
	if err != nil {
		return nil, err
	}
	if _, err := p.Write(versoes.Bytes()); err != nil {
		return nil, err
	}
	for _, nome := range []string{"logo", "pombo"} {
		imagem, err := arquivos.ReadFile("imagens/" + nome + ".png")
		if err != nil {
			return nil, err
		}
		p, err := partes.CreatePart(textproto.MIMEHeader{
			"Content-Type": {"image/png; name=" + nome + ".png"}, "Content-Transfer-Encoding": {"base64"},
			"Content-ID": {"<" + nome + ">"}, "Content-Disposition": {"inline; filename=" + nome + ".png"}})
		if err != nil {
			return nil, err
		}
		b := base64.StdEncoding.EncodeToString(imagem)
		for len(b) > 0 {
			n := min(76, len(b))
			if _, err := io.WriteString(p, b[:n]+"\r\n"); err != nil {
				return nil, err
			}
			b = b[n:]
		}
	}
	if err := partes.Close(); err != nil {
		return nil, err
	}

	var saida bytes.Buffer
	for _, c := range [][2]string{
		{"From", remetente.String()}, {"To", destino.String()},
		{"Subject", mime.QEncoding.Encode("utf-8", m.Assunto)},
		{"MIME-Version", "1.0"}, {"Auto-Submitted", "auto-generated"},
		{"Content-Type", `multipart/related; type="multipart/alternative"; boundary=` + partes.Boundary()},
	} {
		saida.WriteString(c[0] + ": " + c[1] + "\r\n")
	}
	saida.WriteString("\r\n")
	saida.Write(corpo.Bytes())
	return saida.Bytes(), nil
}
