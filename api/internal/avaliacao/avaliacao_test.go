package avaliacao_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/lukelemosp/bem-te-ui/api/internal/avaliacao"
	"github.com/lukelemosp/bem-te-ui/api/internal/catalogo"
	"github.com/lukelemosp/bem-te-ui/api/internal/modelo"
	"github.com/lukelemosp/bem-te-ui/api/internal/navegador"
	"github.com/lukelemosp/bem-te-ui/api/internal/saida"
)

func TestPaginas(t *testing.T) {
	if testing.Short() {
		t.Skip("abre um navegador")
	}
	srv := httptest.NewServer(http.FileServer(http.Dir("testdata")))
	defer srv.Close()
	nav, err := navegador.Abrir(context.Background(), true)
	if err != nil {
		t.Fatal(err)
	}
	defer nav.Fechar()
	avaliar := func(t *testing.T, nome string) *modelo.Relatorio {
		t.Helper()
		r, err := nav.Coletar(srv.URL+"/"+nome, navegador.Opcoes{Progresso: func(s string) { t.Log(s) }})
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Coletas) != 3 {
			t.Fatalf("esperava 3 telas, obteve %d: %v", len(r.Coletas), r.Avisos)
		}
		rel := avaliacao.Montar(srv.URL+"/"+nome, r, time.Now())
		for _, v := range rel.Verificacoes {
			if v.Situacao == modelo.Reprovada && (v.Explicacao == nil || len(v.Explicacao.Fontes) == 0) {
				t.Errorf("%s reprovou sem explicação ou sem fonte", v.ID)
			}
			if _, ok := catalogo.Explicar(v.ID, v.Cobre); !ok {
				t.Errorf("%s (%s) não tem explicação", v.ID, v.Criterio)
			}
		}
		return rel
	}

	t.Run("boa", func(t *testing.T) {
		r := avaliar(t, "boa.html")
		for _, v := range r.Achados() {
			t.Errorf("falso positivo: %s %+v", v.ID, v.Ocorrencias)
		}
		for _, c := range r.Categorias {
			if c.Nota == nil || *c.Nota != 100 {
				t.Errorf("%s deveria ter nota 100: %+v", c.ID, c)
			}
		}
	})

	t.Run("vaga", func(t *testing.T) {
		achados := map[string][]modelo.Ocorrencia{}
		for _, v := range avaliar(t, "vaga.html").Achados() {
			achados[v.ID] = v.Ocorrencias
		}
		// Cada regra aponta só o elemento errado e poupa o vizinho correto.
		for id, seletor := range map[string]string{
			"A11Y-titulo": "title", "ERG-10": "#vago", "ERG-11": "#centro", "ERG-12": "#falso", "HEU-09": "#a",
		} {
			if len(achados[id]) == 0 {
				t.Errorf("%s não apontou %s", id, seletor)
			}
			for _, o := range achados[id] {
				if o.Seletor != seletor {
					t.Errorf("%s deveria apontar só %s: %+v", id, seletor, o)
				}
			}
		}
	})

	t.Run("ruim", func(t *testing.T) {
		r := avaliar(t, "ruim.html")
		achou := map[string]bool{}
		for _, v := range r.Achados() {
			achou[v.ID] = true
			if v.Titulo == "" || v.Correcao == "" || v.Aceite == "" || len(v.Ocorrencias) == 0 {
				t.Errorf("achado incompleto: %+v", v)
			}
		}
		for _, id := range []string{
			"A11Y-html-has-lang", "A11Y-image-alt", "A11Y-color-contrast", "A11Y-teclado", "A11Y-foco-visivel", "A11Y-reflow",
			"ERG-01", "ERG-02", "ERG-03", "ERG-04", "ERG-05", "ERG-06", "HEU-01", "HEU-02", "HEU-05", "HEU-06", "HEU-07", "HEU-08",
		} {
			if !achou[id] {
				t.Errorf("não detectou %s", id)
			}
		}

		md := saida.Markdown(r)
		// O único bloco de código permitido é o do identificador, no fim.
		corpo, _, _ := strings.Cut(md, "\n## Identificador\n")
		if strings.Contains(corpo, "\n```") || strings.Count(md, "\n```") != 2 || !strings.Contains(md, "```` <script>") {
			t.Error("o título da página escapou da cerca no Markdown")
		}
		h, err := saida.HTML(r)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(h, "<script>alert") {
			t.Error("o título da página não foi escapado no HTML")
		}
		pdf, err := nav.PDF(h)
		if err != nil || !bytes.HasPrefix(pdf, []byte("%PDF")) {
			t.Errorf("PDF inválido: %v", err)
		}
		// A Nunito é variável e entra como Type3, sem nome. Qualquer outra fonte com nome veio do sistema.
		if !bytes.Contains(pdf, []byte("/Type3")) || !bytes.Contains(pdf, []byte("+JetBrainsMono")) {
			t.Error("o PDF saiu sem as fontes embarcadas")
		}
	})

	t.Run("credencial fora do relatório", func(t *testing.T) {
		if s := avaliacao.SemCredencial("https://ana:segredo@exemplo.com/a#x"); s != "https://exemplo.com/a" {
			t.Error(s)
		}
	})
}
