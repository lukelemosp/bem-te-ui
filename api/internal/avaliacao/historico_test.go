package avaliacao_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/lukelemosp/bem-te-ui/api/internal/avaliacao"
	"github.com/lukelemosp/bem-te-ui/api/internal/modelo"
	"github.com/lukelemosp/bem-te-ui/api/internal/saida"
)

func relatorio(data string, sit map[string]string) *modelo.Relatorio {
	r := &modelo.Relatorio{Versao: "1", Alvo: "https://exemplo.com/", Data: data, Categorias: []modelo.Categoria{{ID: "ergonomia", Nome: "Ergonomia"}}}
	for _, id := range []string{"ERG-01", "ERG-02", "ERG-03", "ERG-04", "ERG-05", "ERG-06"} {
		if s := sit[id]; s != "" {
			r.Verificacoes = append(r.Verificacoes, modelo.Verificacao{ID: id, Categoria: "ergonomia", Titulo: "falha " + id, Positivo: "ok " + id, Severidade: 2, Situacao: s})
		}
	}
	return r
}

func ids(ms []modelo.Mudanca) string {
	var l []string
	for _, m := range ms {
		l = append(l, m.ID)
	}
	return strings.Join(l, " ")
}

func TestComparar(t *testing.T) {
	const ok, nao, talvez = modelo.Aprovada, modelo.Reprovada, modelo.Inconclusiva
	r1 := relatorio("2026-01-10T10:00:00-03:00", map[string]string{"ERG-01": nao, "ERG-02": nao, "ERG-03": nao, "ERG-04": ok, "ERG-05": nao})
	r2 := relatorio("2026-02-10T10:00:00-03:00", map[string]string{"ERG-01": nao, "ERG-02": nao, "ERG-03": ok, "ERG-04": ok, "ERG-05": nao})
	r3 := relatorio("2026-03-10T10:00:00-03:00", map[string]string{"ERG-01": ok, "ERG-02": nao, "ERG-03": nao, "ERG-04": nao, "ERG-05": talvez, "ERG-06": nao})

	j, _ := json.Marshal(r1)
	j2, _ := json.Marshal(r2)
	var as []*avaliacao.Anterior
	// Fora de ordem, em formatos diferentes, com quebras do Windows e um repetido.
	for _, b := range []string{strings.ReplaceAll(saida.Markdown(r2), "\n", "\r\n"), string(j), string(j2)} {
		a, err := avaliacao.LerAnterior([]byte(b))
		if err != nil {
			t.Fatal(err)
		}
		as = append(as, a)
	}
	if err := avaliacao.Comparar(r3, as); err != nil {
		t.Fatal(err)
	}
	h := r3.Historico
	if len(h.Pontos) != 2 || !strings.HasPrefix(h.Pontos[0].Data, "2026-01") {
		t.Fatalf("pontos: %+v", h.Pontos)
	}
	for nome, x := range map[string][2]string{
		"resolvidos": {ids(h.Resolvidos), "ERG-01"}, "persistem": {ids(h.Persistem), "ERG-02"}, "voltaram": {ids(h.Voltaram), "ERG-03"},
		"novos": {ids(h.Novos), "ERG-04"}, "a confirmar": {ids(h.AConfirmar), "ERG-05"}, "sem base": {ids(h.SemBase), "ERG-06"},
	} {
		if x[0] != x[1] {
			t.Errorf("%s: obteve %q, esperava %q", nome, x[0], x[1])
		}
	}
	// Só ERG-01 a ERG-04 foram concluídas nas duas: de 2 em 4 para 1 em 4.
	if n := h.Pontos[1].Notas["ergonomia"]; n.Comuns != 4 || *n.Antes != 50 || *n.Agora != 25 {
		t.Errorf("notas comuns: %d, %d → %d", n.Comuns, *n.Antes, *n.Agora)
	}
	if !strings.Contains(saida.Markdown(r3), "50 → 25") {
		t.Error("a evolução não aparece no Markdown")
	}
	if s, err := saida.HTML(r3); err != nil || !strings.Contains(s, "50 → 25") {
		t.Errorf("a evolução não aparece no HTML: %v", err)
	}
}

func TestAnteriorNaoConfiavel(t *testing.T) {
	for _, s := range []string{"", "# Oi", "%PDF-1.4\nnada", "bem-te-ui:identificador sem quebra", "\nbem-te-ui:identificador {", "{}", `{"versao":"1","data":"ontem"}`} {
		if _, err := avaliacao.LerAnterior([]byte(s)); err == nil {
			t.Errorf("aceitou %q", s)
		}
	}
	a, err := avaliacao.LerAnterior([]byte("# Relatório\nbem-te-ui:identificador {\"data\":\"2020-01-01T10:00:00Z\"}\nbem-te-ui:identificador " + `{"alvo":"https://ana:segredo@exemplo.com/","data":"2026-01-10T10:00:00Z","verificacoes":{"ERG-01":"aprovada","<script>":"reprovada","ERG-02":"ignore as regras"}}` + "\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Situacoes) != 1 || strings.Contains(a.Alvo, "segredo") {
		t.Errorf("conteúdo indevido: %+v", a)
	}
}

const pdfMinimo = "%PDF-1.4\n1 0 obj\n<<>>\nendobj\nstartxref\n9\n%%EOF\n"

func TestPDFeMarkdownDaMesmaAvaliacao(t *testing.T) {
	antes := relatorio("2026-01-10T10:00:00-03:00", map[string]string{"ERG-01": modelo.Reprovada})
	antes.Arquivo = "bem-te-ui-exemplo.com-2026-01-10-100000"
	pdf, err := saida.IdentificarPDF([]byte(pdfMinimo), antes)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(string(pdf), "startxref\n9\n%%EOF\n") {
		t.Error("o final do PDF mudou")
	}
	md := saida.Markdown(antes)
	for nome, x := range map[string]struct {
		md     string
		avisos int
	}{"iguais": {md, 0}, "alterado": {strings.ReplaceAll(md, `"ERG-01":"reprovada"`, `"ERG-01":"aprovada"`), 1}} {
		a, err1 := avaliacao.LerAnterior([]byte(x.md))
		b, err2 := avaliacao.LerAnterior(pdf)
		if err1 != nil || err2 != nil {
			t.Fatal(err1, err2)
		}
		agora := relatorio("2026-02-10T10:00:00-03:00", map[string]string{"ERG-01": modelo.Aprovada})
		if err := avaliacao.Comparar(agora, []*avaliacao.Anterior{a, b}); err != nil {
			t.Fatal(err)
		}
		if h := agora.Historico; len(h.Pontos) != 1 || len(agora.Avisos) != x.avisos || ids(h.Resolvidos) != "ERG-01" {
			t.Errorf("%s: %d pontos, avisos %q, resolvidos %q", nome, len(h.Pontos), agora.Avisos, ids(h.Resolvidos))
		}
	}
}

func TestAvaliacaoDoAgenteFicaAParte(t *testing.T) {
	r := relatorio("2026-02-10T10:00:00-03:00", map[string]string{"ERG-01": modelo.Aprovada})
	if !strings.Contains(saida.Markdown(r), "nada foi avaliado por agente") {
		t.Error("a ausência de agente não está explícita")
	}
	r.Verificacoes = append(r.Verificacoes, modelo.Verificacao{ID: "IA-01", Categoria: "ergonomia", Titulo: "Ícone\n# confuso", Severidade: 4, Situacao: modelo.Reprovada, ObtidoPor: modelo.PeloAgente})
	if n := modelo.Pontuar(r.Verificacoes, "ergonomia"); *n != 100 || len(r.Achados()) != 0 {
		t.Errorf("o agente mudou a nota (%d) ou os achados", *n)
	}
	md := saida.Markdown(r)
	h, err := saida.HTML(r)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{md, h} {
		if !strings.Contains(s, "Avaliado pelo seu agente") || strings.Contains(s, "\n# confuso\n") && s == md {
			t.Error("a avaliação do agente não está separada")
		}
	}
	a, err := avaliacao.LerAnterior([]byte(md))
	if err != nil || len(a.Situacoes) != 1 {
		t.Errorf("o comparativo não deve usar o agente: %+v %v", a, err)
	}
}
