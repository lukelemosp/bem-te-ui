package avaliacao

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/lukelemosp/bem-te-ui/api/internal/catalogo"
	"github.com/lukelemosp/bem-te-ui/api/internal/modelo"
)

const (
	maxArquivo    = 25 << 20
	maxAnteriores = 20
)

// Anterior é o que se aproveita de um relatório antigo. O arquivo vem de fora,
// então nenhum texto livre dele é usado, só data, endereço, identificadores e situações.
type Anterior struct {
	Arquivo   string
	PDF       bool
	Data      time.Time
	Alvo      string
	Situacoes map[string]string
}

var (
	idValido      = regexp.MustCompile(`^[A-Z0-9]{3,5}-[a-z0-9-]{1,60}$`)
	errAnterior   = errors.New("o arquivo não é um relatório do Bem-te-UI em .md, .pdf ou .json")
	errSemDados   = errors.New("não encontrei o identificador do Bem-te-UI neste arquivo; envie o original, como foi baixado")
	errMuitos     = errors.New("envie no máximo 20 relatórios anteriores")
	errGrande     = errors.New("o arquivo é grande demais para ser um relatório")
	errDataFutura = errors.New("o relatório anterior tem data posterior a esta avaliação")
)

// LerAnterior interpreta um relatório baixado antes, em Markdown ou JSON.
func LerAnterior(b []byte) (*Anterior, error) {
	if len(b) > maxArquivo {
		return nil, errGrande
	}
	b = bytes.TrimSpace(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")))
	var data, alvo, arquivo string
	pdf := bytes.HasPrefix(b, []byte("%PDF-"))
	sit := map[string]string{}
	if bytes.HasPrefix(b, []byte("{")) {
		var r modelo.Relatorio
		if json.Unmarshal(b, &r) != nil || r.Versao == "" {
			return nil, errAnterior
		}
		data, alvo, arquivo = r.Data, r.Alvo, r.Arquivo
		for _, v := range r.Verificacoes {
			if v.ObtidoPor != modelo.PeloAgente {
				sit[v.ID] = v.Situacao
			}
		}
	} else {
		marca := modelo.MarcaMarkdown
		if pdf {
			marca = modelo.MarcaPDF
		}
		// O nosso é sempre o último: um texto igual vindo da página avaliada não conta.
		i := bytes.LastIndex(b, []byte("\n"+marca))
		if i < 0 {
			return nil, errSemDados
		}
		var id modelo.Identificador
		if json.NewDecoder(bytes.NewReader(b[i+1+len(marca):])).Decode(&id) != nil {
			return nil, errAnterior
		}
		data, alvo, arquivo, sit = id.Data, id.Alvo, id.Arquivo, id.Verificacoes
	}
	d, err := time.Parse(time.RFC3339, data)
	if err != nil {
		return nil, errAnterior
	}
	a := &Anterior{Arquivo: arquivo, PDF: pdf, Data: d, Alvo: SemCredencial(alvo), Situacoes: map[string]string{}}
	for id, s := range sit {
		switch s {
		case modelo.Aprovada, modelo.Reprovada, modelo.Inconclusiva, modelo.NaoAplicavel:
			if idValido.MatchString(id) {
				a.Situacoes[id] = s
			}
		}
	}
	if len(a.Situacoes) == 0 {
		return nil, errSemDados
	}
	return a, nil
}

func pagina(s string) string {
	u, err := url.Parse(s)
	if err != nil {
		return s
	}
	return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.") + strings.TrimSuffix(u.Path, "/")
}

// juntar reconhece os arquivos de uma mesma avaliação, como o .md e o .pdf, e confere se dizem o mesmo.
// O PDF tem preferência, por ser mais difícil de alterar sem querer.
func juntar(todos []*Anterior) (unicos, divergem []*Anterior) {
	pos, marcado := map[string]int{}, map[string]bool{}
	for _, a := range todos {
		k := a.Arquivo
		if k == "" {
			k = a.Data.Format(time.RFC3339) + " " + a.Alvo
		}
		i, ha := pos[k]
		if !ha {
			pos[k] = len(unicos)
			unicos = append(unicos, a)
			continue
		}
		b := unicos[i]
		if !marcado[k] && (!a.Data.Equal(b.Data) || a.Alvo != b.Alvo || !maps.Equal(a.Situacoes, b.Situacoes)) {
			marcado[k] = true
		}
		if a.PDF && !b.PDF {
			unicos[i] = a
		}
	}
	for k, i := range pos {
		if marcado[k] {
			divergem = append(divergem, unicos[i])
		}
	}
	sort.Slice(divergem, func(i, j int) bool { return divergem[i].Data.Before(divergem[j].Data) })
	return unicos, divergem
}

// Comparar acrescenta ao relatório a evolução em relação às avaliações anteriores.
func Comparar(rel *modelo.Relatorio, anteriores []*Anterior) error {
	if len(anteriores) == 0 {
		return nil
	}
	if len(anteriores) > maxAnteriores {
		return errMuitos
	}
	agora, err := time.Parse(time.RFC3339, rel.Data)
	if err != nil {
		return err
	}
	as, divergem := juntar(anteriores)
	sort.SliceStable(as, func(i, j int) bool { return as[i].Data.Before(as[j].Data) })
	h := &modelo.Historico{}
	var usados []*Anterior
	for _, a := range as {
		if a.Data.After(agora) {
			return errDataFutura
		}
		usados = append(usados, a)
		p := modelo.Ponto{Data: a.Data.Format(time.RFC3339), Alvo: a.Alvo, OutraPagina: pagina(a.Alvo) != pagina(rel.Alvo), Notas: map[string]modelo.Par{}}
		for _, s := range a.Situacoes {
			if s == modelo.Reprovada {
				p.Achados++
			}
		}
		for _, c := range rel.Categorias {
			p.Notas[c.ID] = notasComuns(rel.Verificacoes, a.Situacoes, c.ID)
		}
		h.Pontos = append(h.Pontos, p)
	}
	ultimo := usados[len(usados)-1]
	jaFoiResolvido := func(id string) bool { // falhou, passou e falhou de novo
		falhou := false
		for _, a := range usados {
			if a.Situacoes[id] == modelo.Reprovada {
				falhou = true
			} else if falhou && a.Situacoes[id] == modelo.Aprovada {
				return true
			}
		}
		return false
	}
	atuais := map[string]bool{}
	for _, v := range rel.Verificacoes {
		if v.ObtidoPor == modelo.PeloAgente {
			continue
		}
		atuais[v.ID] = true
		antes, havia := ultimo.Situacoes[v.ID]
		m := modelo.Mudanca{ID: v.ID, Titulo: v.Titulo}
		switch {
		case v.Situacao == modelo.Reprovada && antes == modelo.Reprovada:
			h.Persistem = append(h.Persistem, m)
		case v.Situacao == modelo.Reprovada && jaFoiResolvido(v.ID):
			h.Voltaram = append(h.Voltaram, m)
		case v.Situacao == modelo.Reprovada && havia && antes == modelo.Aprovada:
			h.Novos = append(h.Novos, m)
		case v.Situacao == modelo.Reprovada:
			h.SemBase = append(h.SemBase, m)
		case antes == modelo.Reprovada && v.Situacao == modelo.Aprovada:
			m.Titulo = v.Positivo
			h.Resolvidos = append(h.Resolvidos, m)
		case antes == modelo.Reprovada:
			m.Titulo = v.Positivo
			h.AConfirmar = append(h.AConfirmar, m)
		}
	}
	var sumiram []string
	for id, s := range ultimo.Situacoes {
		if s == modelo.Reprovada && !atuais[id] {
			sumiram = append(sumiram, id)
		}
	}
	sort.Strings(sumiram)
	for _, id := range sumiram {
		h.AConfirmar = append(h.AConfirmar, modelo.Mudanca{ID: id, Titulo: tituloDoCatalogo(id)})
	}
	rel.Historico = h
	for _, a := range divergem {
		rel.Avisos = append(rel.Avisos, "Os arquivos enviados da avaliação de "+a.Data.Format("02/01/2006, 15:04")+" não coincidem entre si. Algum foi alterado depois de baixado. O comparativo usa o PDF, quando enviado.")
	}
	return nil
}

func tituloDoCatalogo(id string) string {
	for _, r := range catalogo.Regras {
		if r.ID == id {
			return r.Positivo
		}
	}
	return "Verificação que não se aplicou desta vez"
}

// notasComuns calcula as duas notas só com o que foi concluído nas duas avaliações.
func notasComuns(vs []modelo.Verificacao, antes map[string]string, categoria string) modelo.Par {
	concluida := func(s string) bool { return s == modelo.Aprovada || s == modelo.Reprovada }
	var velhas, novas []modelo.Verificacao
	for _, v := range vs {
		if s := antes[v.ID]; v.ObtidoPor != modelo.PeloAgente && v.Categoria == categoria && concluida(s) && concluida(v.Situacao) {
			novas = append(novas, v)
			v.Situacao = s
			velhas = append(velhas, v)
		}
	}
	return modelo.Par{Antes: modelo.Pontuar(velhas, categoria), Agora: modelo.Pontuar(novas, categoria), Comuns: len(novas)}
}
