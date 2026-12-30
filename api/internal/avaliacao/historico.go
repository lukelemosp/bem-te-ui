package avaliacao

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/lukelemosp/bem-te-ui/api/internal/catalogo"
	"github.com/lukelemosp/bem-te-ui/api/internal/modelo"
	"gopkg.in/yaml.v3"
)

const (
	maxArquivo    = 8 << 20
	maxCabecalho  = 64 << 10
	maxAnteriores = 20
)

// Anterior é o que se aproveita de um relatório antigo. O arquivo vem de fora,
// então nenhum texto livre dele é usado, só data, endereço, identificadores e situações.
type Anterior struct {
	Data      time.Time
	Alvo      string
	Situacoes map[string]string
}

var (
	idValido      = regexp.MustCompile(`^[A-Z0-9]{3,5}-[a-z0-9-]{1,60}$`)
	errAnterior   = errors.New("o arquivo não é um relatório do Bem-te-UI em .md ou .json")
	errSemDados   = errors.New("o relatório é de uma versão antiga, sem os dados para comparar")
	errMuitos     = errors.New("envie no máximo 20 relatórios anteriores")
	errGrande     = errors.New("o arquivo é grande demais para ser um relatório")
	errDataFutura = errors.New("o relatório anterior tem data posterior a esta avaliação")
)

// LerAnterior interpreta um relatório baixado antes, em Markdown ou JSON.
func LerAnterior(b []byte) (*Anterior, error) {
	if len(b) > maxArquivo {
		return nil, errGrande
	}
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	b = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
	var data, alvo string
	sit := map[string]string{}
	if bytes.HasPrefix(b, []byte("---\n")) {
		fim := bytes.Index(b[4:min(len(b), maxCabecalho)], []byte("\n---"))
		if fim < 0 {
			return nil, errAnterior
		}
		var c struct {
			Gerador, Alvo, Data string
			Verificacoes        map[string]string
		}
		if yaml.Unmarshal(b[4:4+fim], &c) != nil || c.Gerador != "Bem-te-UI" {
			return nil, errAnterior
		}
		data, alvo, sit = c.Data, c.Alvo, c.Verificacoes
	} else {
		var r modelo.Relatorio
		if json.Unmarshal(b, &r) != nil || r.Versao == "" {
			return nil, errAnterior
		}
		data, alvo = r.Data, r.Alvo
		for _, v := range r.Verificacoes {
			sit[v.ID] = v.Situacao
		}
	}
	d, err := time.Parse(time.RFC3339, data)
	if err != nil {
		return nil, errAnterior
	}
	a := &Anterior{Data: d, Alvo: SemCredencial(alvo), Situacoes: map[string]string{}}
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
	as := append([]*Anterior{}, anteriores...)
	sort.SliceStable(as, func(i, j int) bool { return as[i].Data.Before(as[j].Data) })
	h := &modelo.Historico{}
	var usados []*Anterior
	for _, a := range as {
		if a.Data.After(agora) {
			return errDataFutura
		}
		// O mesmo relatório pode ter sido enviado em .md e em .json.
		if n := len(usados); n > 0 && usados[n-1].Data.Equal(a.Data) && usados[n-1].Alvo == a.Alvo {
			continue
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
		if s := antes[v.ID]; v.Categoria == categoria && concluida(s) && concluida(v.Situacao) {
			novas = append(novas, v)
			v.Situacao = s
			velhas = append(velhas, v)
		}
	}
	return modelo.Par{Antes: modelo.Pontuar(velhas, categoria), Agora: modelo.Pontuar(novas, categoria), Comuns: len(novas)}
}
