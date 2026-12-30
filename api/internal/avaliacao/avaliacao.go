// Package avaliacao transforma as medições de cada tela em um relatório único.
package avaliacao

import (
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/lukelemosp/bem-te-ui/api/internal/catalogo"
	"github.com/lukelemosp/bem-te-ui/api/internal/modelo"
	"github.com/lukelemosp/bem-te-ui/api/internal/navegador"
)

// Versao do formato do relatório.
const Versao = "1"

const maxOcorrencias = 20

var categorias = []modelo.Categoria{
	// 55 critérios de nível A e AA vigentes na WCAG 2.2.
	{ID: "acessibilidade", Nome: "Acessibilidade", Universo: 55, Unidade: "critérios A e AA da WCAG 2.2 com alguma verificação automática"},
	{ID: "ergonomia", Nome: "Ergonomia", Unidade: "regras de ergonomia"},
	{ID: "heuristicas", Nome: "Heurísticas", Universo: 10, Unidade: "heurísticas de Nielsen com algum indício medido"},
}

// Montar reúne as telas em um relatório.
func Montar(alvo string, r *navegador.Resultado, agora time.Time) *modelo.Relatorio {
	rel := &modelo.Relatorio{Versao: Versao, Alvo: SemCredencial(alvo), Data: agora.Format(time.RFC3339), Avisos: r.Avisos}
	var inv navegador.Inventario
	for i, c := range r.Coletas {
		rel.Telas = append(rel.Telas, c.Tela)
		if i == 0 {
			inv = c.Inventario
			rel.Titulo = inv.Titulo
		}
	}
	rel.Verificacoes = append(proprias(r.Coletas), doAxe(r.Coletas)...)
	ordenar(rel.Verificacoes)
	explicar(rel.Verificacoes)
	rel.Categorias = resumir(rel.Verificacoes)
	rel.Testes = planejar(inv, rel.Verificacoes)
	return rel
}

// explicar junta a cada achado o que o catálogo diz sobre a regra.
func explicar(vs []modelo.Verificacao) {
	for i := range vs {
		v := &vs[i]
		c, ok := catalogo.Explicar(v.ID, v.Cobre)
		if v.Situacao != modelo.Reprovada || !ok {
			continue
		}
		v.Explicacao = &modelo.Explicacao{Conceito: c.Conceito, Base: c.Base, Porque: c.Porque, Medida: c.Medida, Limite: c.Limite, Ressalva: c.Ressalva}
		for _, id := range v.Referencias {
			if x, ok := catalogo.Referencias[id]; ok {
				v.Explicacao.Fontes = append(v.Explicacao.Fontes, modelo.Fonte{Texto: x.Texto, URL: x.URL})
			}
		}
	}
}

// SemCredencial remove usuário, senha e fragmento do endereço exibido no relatório.
func SemCredencial(s string) string {
	u, err := url.Parse(s)
	if err != nil {
		return ""
	}
	u.User, u.Fragment = nil, ""
	return u.String()
}

// soma acumula o resultado de uma regra em várias telas.
type soma struct {
	falhou, passou, duvida bool
	maior                  int
	ocorrencias            []modelo.Ocorrencia
}

func (s *soma) incluir(o modelo.Ocorrencia) {
	for i := range s.ocorrencias {
		e := &s.ocorrencias[i]
		if e.Seletor == o.Seletor && e.Medido == o.Medido {
			if !strings.Contains(", "+e.Tela+", ", ", "+o.Tela+", ") {
				e.Tela += ", " + o.Tela
			}
			return
		}
	}
	s.ocorrencias = append(s.ocorrencias, o)
}

// situacao é conservadora: uma dúvida em qualquer tela impede a aprovação.
func (s *soma) situacao() string {
	switch {
	case s.falhou:
		return modelo.Reprovada
	case s.duvida:
		return modelo.Inconclusiva
	case s.passou:
		return modelo.Aprovada
	}
	return modelo.NaoAplicavel
}

func (s *soma) aplicar(v *modelo.Verificacao) {
	v.Situacao = s.situacao()
	if v.Situacao != modelo.Reprovada {
		return
	}
	v.Total = max(s.maior, len(s.ocorrencias))
	v.Ocorrencias = s.ocorrencias[:min(len(s.ocorrencias), maxOcorrencias)]
}

func proprias(cs []navegador.Coleta) []modelo.Verificacao {
	var vs []modelo.Verificacao
	for _, g := range catalogo.Regras {
		var s soma
		medida := false
		for _, c := range cs {
			m, ok := c.Regras[g.ID]
			if !ok {
				continue
			}
			medida = true
			switch {
			case m.Erro != "" || m.Inconclusivo:
				s.duvida = true
			case m.Quantas > 0 || len(m.Falhas) > 0:
				s.falhou = true
				s.maior = max(s.maior, m.Quantas)
				for _, f := range m.Falhas {
					s.incluir(modelo.Ocorrencia{Seletor: f.Seletor, Trecho: f.Trecho, Medido: f.Medido, Esperado: f.Esperado, Tela: c.Tela.Nome})
				}
			case m.Aplicavel:
				s.passou = true
			}
		}
		if !medida {
			s.duvida = true
		}
		v := modelo.Verificacao{
			ID: g.ID, Categoria: g.Categoria, Titulo: g.Titulo, Positivo: g.Positivo, Severidade: g.Severidade,
			Criterio: g.Criterio, Referencias: g.Referencias, Correcao: g.Correcao, Aceite: g.Aceite,
			ObtidoPor: modelo.Medido, Cobre: g.Cobre,
		}
		s.aplicar(&v)
		vs = append(vs, v)
	}
	return vs
}

var impactos = map[string]modelo.Severidade{
	"minor": modelo.Cosmetico, "moderate": modelo.Pequeno, "serious": modelo.Grande, "critical": modelo.Catastrofico,
}

func doAxe(cs []navegador.Coleta) []modelo.Verificacao {
	somas := map[string]*soma{}
	infos := map[string]navegador.RegraAxe{}
	var ordem []string
	for _, c := range cs {
		for _, g := range c.Axe {
			s := somas[g.ID]
			if s == nil {
				s = &soma{}
				somas[g.ID], infos[g.ID] = s, g
				ordem = append(ordem, g.ID)
			}
			switch g.Tipo {
			case "passes":
				s.passou = true
			case "incomplete":
				s.duvida = true
			case "violations":
				s.falhou = true
				s.maior = max(s.maior, g.Quantos)
				for _, n := range g.Nos {
					o := modelo.Ocorrencia{Seletor: n.Alvo, Trecho: n.HTML, Medido: n.Resumo, Tela: c.Tela.Nome}
					if t, ok := catalogo.Axe[g.ID]; ok {
						o.Medido = t[3]
					}
					if p := tamanhoAlvo.FindStringSubmatch(n.Resumo); g.ID == "target-size" && p != nil {
						o.Medido, o.Esperado = p[1]+" × "+p[2]+" px", "24 × 24 px ou mais espaço ao redor"
					}
					if p := strings.Split(n.Dados, "|"); len(p) == 4 {
						o.Medido = fmt.Sprintf("contraste de %s:1 (%s sobre %s)", strings.Replace(p[0], ".", ",", 1), p[2], p[3])
						o.Esperado = "pelo menos " + strings.Replace(p[1], ".", ",", 1)
					}
					s.incluir(o)
				}
			}
		}
	}
	var vs []modelo.Verificacao
	for _, id := range ordem {
		g := infos[id]
		sev, ok := impactos[g.Impacto]
		if !ok {
			sev = modelo.Grande
		}
		crit, cobre := criterios(g.Tags)
		t, ok := catalogo.Axe[id]
		if !ok { // regra nova do axe-core, ainda sem texto nosso
			t = catalogo.TextoAxe{g.Titulo, g.Titulo, g.Descr}
		}
		v := modelo.Verificacao{
			ID: "A11Y-" + id, Categoria: "acessibilidade", Titulo: t[0], Positivo: t[1], Severidade: sev,
			Criterio: crit, Cobre: cobre, Referencias: []string{"wcag22"}, Correcao: t[2],
			Aceite:    strings.TrimSuffix(t[1], ".") + ".",
			ObtidoPor: modelo.Medido,
		}
		somas[id].aplicar(&v)
		vs = append(vs, v)
	}
	return vs
}

// O axe-core informa o tamanho do alvo só na mensagem.
var tamanhoAlvo = regexp.MustCompile(`(\d+)px by (\d+)px`)

var tagCriterio = regexp.MustCompile(`^wcag(\d)(\d)(\d+)$`)

// criterios lê as etiquetas do axe-core, como wcag143 e wcag2aa.
func criterios(tags []string) (string, []string) {
	nivel := "A"
	var cs []string
	for _, t := range tags {
		if m := tagCriterio.FindStringSubmatch(t); m != nil {
			if c := m[1] + "." + m[2] + "." + m[3]; c != "4.1.1" { // removido na WCAG 2.2
				cs = append(cs, c)
			}
		} else if strings.HasPrefix(t, "wcag") && strings.HasSuffix(t, "aa") {
			nivel = "AA"
		}
	}
	if len(cs) == 0 {
		return "WCAG 2.2", nil
	}
	return "WCAG " + strings.Join(cs, ", ") + ", nível " + nivel, cs
}

// ordenar coloca primeiro o que reprovou, do mais grave para o mais leve.
func ordenar(vs []modelo.Verificacao) {
	pos := map[string]int{modelo.Reprovada: 0, modelo.Inconclusiva: 1, modelo.Aprovada: 2, modelo.NaoAplicavel: 3}
	sort.SliceStable(vs, func(i, j int) bool {
		a, b := vs[i], vs[j]
		if pos[a.Situacao] != pos[b.Situacao] {
			return pos[a.Situacao] < pos[b.Situacao]
		}
		if a.Severidade != b.Severidade {
			return a.Severidade > b.Severidade
		}
		return a.ID < b.ID
	})
}

func resumir(vs []modelo.Verificacao) []modelo.Categoria {
	var cs []modelo.Categoria
	for _, c := range categorias {
		c.Nota = modelo.Pontuar(vs, c.ID)
		cobertos := map[string]bool{}
		regras := 0
		for _, v := range vs {
			if v.Categoria != c.ID {
				continue
			}
			regras++
			if v.Situacao == modelo.Reprovada {
				c.Achados++
			}
			if v.Situacao != modelo.Reprovada && v.Situacao != modelo.Aprovada {
				continue
			}
			if len(v.Cobre) == 0 && c.Universo == 0 {
				cobertos[v.ID] = true
			}
			for _, x := range v.Cobre {
				cobertos[x] = true
			}
		}
		c.Verificado = len(cobertos)
		if c.Universo == 0 {
			c.Universo = regras
		}
		cs = append(cs, c)
	}
	return cs
}
