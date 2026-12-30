// Comando exemplo avalia uma página fictícia e grava o relatório de exemplo do site.
// Uso, dentro de api: go run ./cmd/exemplo ../web/exemplo
package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"time"

	"github.com/lukelemosp/bem-te-ui/api/internal/avaliacao"
	"github.com/lukelemosp/bem-te-ui/api/internal/navegador"
	"github.com/lukelemosp/bem-te-ui/api/internal/saida"
)

//go:embed pagina.html
var pagina []byte

func main() {
	if err := executar(); err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}

func executar() error {
	if len(os.Args) != 2 {
		return fmt.Errorf("informe a pasta de destino")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(pagina)
	}))
	defer srv.Close()
	nav, err := navegador.Abrir(context.Background(), true)
	if err != nil {
		return err
	}
	defer nav.Fechar()
	res, err := nav.Coletar(srv.URL+"/conta", navegador.Opcoes{PermitirRedeLocal: true})
	if err != nil {
		return err
	}
	data := time.Date(2026, 12, 30, 14, 32, 0, 0, time.FixedZone("BRT", -3*3600))
	rel := avaliacao.Montar("https://exemplo.com.br/conta", res, data)
	rel.Arquivo = "bem-te-ui-exemplo.com.br-2026-12-30-143200"
	h, err := saida.HTML(rel)
	if err != nil {
		return err
	}
	pdf, err := nav.PDF(h)
	if err != nil {
		return err
	}
	if pdf, err = saida.IdentificarPDF(pdf, rel); err != nil {
		return err
	}
	arquivos := map[string]string{"md": saida.Markdown(rel), "testes.md": saida.PlanoDeTestes(rel), "spec.ts": saida.Playwright(rel)}
	for i := range rel.Telas {
		rel.Telas[i].Captura = "" // só o PDF usa as capturas
	}
	b, err := json.MarshalIndent(map[string]any{"relatorio": rel, "arquivos": arquivos}, "", " ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(os.Args[1], 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(os.Args[1], "exemplo.json"), append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(os.Args[1], "exemplo.pdf"), pdf, 0o644)
}
