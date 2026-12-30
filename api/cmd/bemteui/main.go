// Comando bemteui avalia uma página e grava os relatórios em uma pasta.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/lukelemosp/bem-te-ui/api/internal/avaliacao"
	"github.com/lukelemosp/bem-te-ui/api/internal/navegador"
	"github.com/lukelemosp/bem-te-ui/api/internal/rede"
	"github.com/lukelemosp/bem-te-ui/api/internal/saida"
)

func main() {
	if err := executar(); err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}

var foraDoNome = regexp.MustCompile(`[^a-zA-Z0-9.-]+`)

func executar() error {
	pasta := flag.String("saida", ".", "pasta em que os arquivos serão gravados")
	formatos := flag.String("formatos", "md,pdf", "formatos separados por vírgula: md, pdf, json, testes")
	local := flag.Bool("rede-local", false, "permite avaliar localhost e endereços da rede interna")
	var anteriores []*avaliacao.Anterior
	flag.Func("anterior", "relatório de uma avaliação anterior, em .md, .pdf ou .json (pode repetir)", func(c string) error {
		b, err := os.ReadFile(c)
		if err != nil {
			return err
		}
		a, err := avaliacao.LerAnterior(b)
		if err == nil {
			anteriores = append(anteriores, a)
		}
		return err
	})
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Uso: bemteui [opções] <endereço>")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		return fmt.Errorf("informe um endereço")
	}
	quer := map[string]bool{}
	for _, f := range strings.Split(*formatos, ",") {
		f = strings.TrimSpace(f)
		if f != "md" && f != "pdf" && f != "json" && f != "testes" {
			return fmt.Errorf("formato desconhecido: %q", f)
		}
		quer[f] = true
	}
	u, err := rede.ValidarURL(flag.Arg(0))
	if *local && err != nil {
		u, err = url.Parse(flag.Arg(0))
		if err == nil && (u.Host == "" || (u.Scheme != "http" && u.Scheme != "https")) {
			err = fmt.Errorf("use um endereço completo, como http://localhost:3000")
		}
	}
	if err != nil {
		return err
	}

	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt)
	defer parar()
	nav, err := navegador.Abrir(ctx, *local)
	if err != nil {
		return err
	}
	defer nav.Fechar()
	res, err := nav.Coletar(u.String(), navegador.Opcoes{PermitirRedeLocal: *local, Progresso: func(s string) { fmt.Fprintln(os.Stderr, s+"…") }})
	if err != nil {
		return err
	}
	agora := time.Now()
	rel := avaliacao.Montar(u.String(), res, agora)
	if err := avaliacao.Comparar(rel, anteriores); err != nil {
		return err
	}

	if err := os.MkdirAll(*pasta, 0o755); err != nil {
		return err
	}
	rel.Arquivo = "bem-te-ui-" + foraDoNome.ReplaceAllString(u.Hostname(), "-") + "-" + agora.Format("2006-01-02-150405")
	base := filepath.Join(*pasta, rel.Arquivo)
	gravar := func(sufixo string, b []byte) error {
		if err := os.WriteFile(base+sufixo, b, 0o644); err != nil {
			return err
		}
		fmt.Println(base + sufixo)
		return nil
	}
	if quer["md"] {
		if err := gravar(".md", []byte(saida.Markdown(rel))); err != nil {
			return err
		}
	}
	if quer["testes"] {
		if t := saida.Playwright(rel); t != "" {
			if err := gravar(".spec.ts", []byte(t)); err != nil {
				return err
			}
		}
	}
	if quer["json"] {
		b, err := json.MarshalIndent(rel, "", "  ")
		if err != nil {
			return err
		}
		if err := gravar(".json", b); err != nil {
			return err
		}
	}
	if quer["pdf"] {
		h, err := saida.HTML(rel)
		if err != nil {
			return err
		}
		b, err := nav.PDF(h)
		if err != nil {
			return fmt.Errorf("não foi possível gerar o PDF: %w", err)
		}
		if b, err = saida.IdentificarPDF(b, rel); err != nil {
			return err
		}
		return gravar(".pdf", b)
	}
	return nil
}
