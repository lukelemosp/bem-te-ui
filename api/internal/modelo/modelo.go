// Package modelo define a estrutura única da qual saem o JSON, o Markdown, o PDF e o site.
package modelo

import "math"

// Severidade vai de 1 (cosmético) a 4 (catastrófico) e também é o peso na pontuação.
type Severidade int

const (
	Cosmetico Severidade = iota + 1
	Pequeno
	Grande
	Catastrofico
)

// Termo devolve o nome técnico da escala de severidade.
func (s Severidade) Termo() string {
	return [...]string{"", "cosmético", "pequeno", "grande", "catastrófico"}[s]
}

// Rotulo devolve o nome amigável exibido na interface.
func (s Severidade) Rotulo() string {
	return [...]string{"", "Detalhe", "Vale ajustar", "Importante", "Impede o uso"}[s]
}

// Situação de uma verificação.
const (
	Aprovada     = "aprovada"
	Reprovada    = "reprovada"
	NaoAplicavel = "nao_aplicavel"
	Inconclusiva = "inconclusiva"
)

// Ocorrencia é um elemento em que a verificação falhou.
type Ocorrencia struct {
	Seletor  string `json:"seletor"`
	Trecho   string `json:"trecho,omitempty"`
	Medido   string `json:"medido,omitempty"`
	Esperado string `json:"esperado,omitempty"`
	Tela     string `json:"tela"`
}

// Fonte é uma referência com endereço.
type Fonte struct {
	Texto string `json:"texto"`
	URL   string `json:"url"`
}

// Explicacao diz por que um achado importa e de onde vem o limite usado.
type Explicacao struct {
	Conceito string  `json:"conceito"`
	Base     string  `json:"base"` // norma, estudo ou projeto
	Porque   string  `json:"porque"`
	Medida   string  `json:"medida"`
	Limite   string  `json:"limite"`
	Ressalva string  `json:"ressalva"`
	Fontes   []Fonte `json:"fontes"`
}

// Verificacao é o resultado de uma regra, somando todas as telas avaliadas.
type Verificacao struct {
	ID          string       `json:"id"`
	Categoria   string       `json:"categoria"`
	Titulo      string       `json:"titulo"`
	Positivo    string       `json:"positivo,omitempty"`
	Severidade  Severidade   `json:"severidade"`
	Situacao    string       `json:"situacao"`
	Criterio    string       `json:"criterio"`
	Referencias []string     `json:"referencias,omitempty"`
	Correcao    string       `json:"correcao,omitempty"`
	Aceite      string       `json:"aceite,omitempty"`
	ObtidoPor   string       `json:"obtidoPor"`
	Total       int          `json:"total"`
	Ocorrencias []Ocorrencia `json:"ocorrencias,omitempty"`
	Explicacao  *Explicacao  `json:"explicacao,omitempty"` // só nos achados
	Cobre       []string     `json:"-"`
}

// Categoria reúne a pontuação e a cobertura de um método.
type Categoria struct {
	ID         string `json:"id"`
	Nome       string `json:"nome"`
	Nota       *int   `json:"nota"` // nil quando nada foi verificado
	Verificado int    `json:"verificado"`
	Universo   int    `json:"universo"`
	Unidade    string `json:"unidade"`
	Achados    int    `json:"achados"`
}

// Teste é um item do plano de testes: algo que a ferramenta não consegue concluir.
type Teste struct {
	ID         string   `json:"id"`
	Titulo     string   `json:"titulo"`
	Motivo     string   `json:"motivo"`
	Como       string   `json:"como"` // playwright, pessoa ou usuarios
	Criterio   string   `json:"criterio"`
	Passos     []string `json:"passos"`
	Esperado   string   `json:"esperado"`
	Codigo     string   `json:"codigo,omitempty"`
	Desativado bool     `json:"desativado,omitempty"`
}

// Tela descreve uma condição em que a página foi aberta.
type Tela struct {
	Nome    string `json:"nome"`
	Largura int    `json:"largura"`
	Altura  int    `json:"altura"`
	Escuro  bool   `json:"escuro,omitempty"`
	Captura string `json:"captura,omitempty"` // data URI JPEG
}

// Como cada verificação foi obtida.
const (
	Medido     = "medido"
	PeloAgente = "avaliado pelo seu agente"
)

// Marcas que antecedem o identificador: no fim do Markdown, à vista, e em um comentário do PDF.
const (
	MarcaMarkdown = "bem-te-ui:identificador "
	MarcaPDF      = "%bem-te-ui:identificador "
)

// Identificador resume a avaliação nos arquivos baixados, para comparar depois.
type Identificador struct {
	Arquivo      string            `json:"arquivo"`
	Data         string            `json:"data"`
	Alvo         string            `json:"alvo"`
	Verificacoes map[string]string `json:"verificacoes"`
	Agente       []string          `json:"agente,omitempty"`
}

// Mudanca é uma verificação cuja situação importa na comparação.
type Mudanca struct {
	ID     string `json:"id"`
	Titulo string `json:"titulo"`
}

// Par guarda a nota antes e agora, só com as verificações concluídas nas duas vezes.
type Par struct {
	Antes  *int `json:"antes"`
	Agora  *int `json:"agora"`
	Comuns int  `json:"comuns"`
}

// Ponto é uma avaliação anterior.
type Ponto struct {
	Data        string         `json:"data"`
	Alvo        string         `json:"alvo"`
	OutraPagina bool           `json:"outraPagina,omitempty"`
	Achados     int            `json:"achados"`
	Notas       map[string]Par `json:"notas"`
}

// Historico compara esta avaliação com as anteriores. As listas usam a mais recente delas.
type Historico struct {
	Pontos     []Ponto   `json:"pontos"`
	Resolvidos []Mudanca `json:"resolvidos,omitempty"`
	Persistem  []Mudanca `json:"persistem,omitempty"`
	Novos      []Mudanca `json:"novos,omitempty"`
	Voltaram   []Mudanca `json:"voltaram,omitempty"`
	AConfirmar []Mudanca `json:"aConfirmar,omitempty"`
	SemBase    []Mudanca `json:"semBase,omitempty"`
}

// Relatorio é a saída completa de uma avaliação.
type Relatorio struct {
	Arquivo      string        `json:"arquivo,omitempty"` // nome do arquivo, sem extensão
	Versao       string        `json:"versao"`
	Alvo         string        `json:"alvo"`
	Titulo       string        `json:"titulo"`
	Data         string        `json:"data"`
	Telas        []Tela        `json:"telas"`
	Categorias   []Categoria   `json:"categorias"`
	Verificacoes []Verificacao `json:"verificacoes"`
	Testes       []Teste       `json:"testes"`
	Avisos       []string      `json:"avisos,omitempty"`
	Historico    *Historico    `json:"historico,omitempty"`
}

// Achados devolve só as verificações reprovadas, na ordem em que estão no relatório.
func (r *Relatorio) Achados() []Verificacao {
	var a []Verificacao
	for _, v := range r.Verificacoes {
		if v.Situacao == Reprovada && v.ObtidoPor != PeloAgente {
			a = append(a, v)
		}
	}
	return a
}

// DoAgente devolve o que o agente da pessoa avaliou. Fica à parte e não entra nas notas.
func (r *Relatorio) DoAgente() []Verificacao {
	var a []Verificacao
	for _, v := range r.Verificacoes {
		if v.ObtidoPor == PeloAgente {
			a = append(a, v)
		}
	}
	return a
}

// Pontuar calcula 100 × peso das aprovadas ÷ peso das executadas.
// Só verificações aprovadas ou reprovadas contam; sem nenhuma, não há nota.
// Uma categoria com falha nunca arredonda para 100.
// Os identificadores em corrigidas são tratados como aprovados, para simular correções.
func Pontuar(vs []Verificacao, categoria string, corrigidas ...string) *int {
	simulada := map[string]bool{}
	for _, id := range corrigidas {
		simulada[id] = true
	}
	var ok, total int
	for _, v := range vs {
		if v.ObtidoPor == PeloAgente || v.Categoria != categoria || (v.Situacao != Aprovada && v.Situacao != Reprovada) {
			continue
		}
		total += int(v.Severidade)
		if v.Situacao == Aprovada || simulada[v.ID] {
			ok += int(v.Severidade)
		}
	}
	if total == 0 {
		return nil
	}
	n := int(math.Round(100 * float64(ok) / float64(total)))
	if n == 100 && ok < total {
		n = 99
	}
	return &n
}
