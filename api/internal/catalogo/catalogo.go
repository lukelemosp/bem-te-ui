// Package catalogo reúne as regras do projeto e as referências que as fundamentam.
package catalogo

import (
	_ "embed"
	"fmt"

	"github.com/lukelemosp/bem-te-ui/api/internal/modelo"
	"gopkg.in/yaml.v3"
)

//go:embed regras.yaml
var regrasYAML []byte

//go:embed referencias.yaml
var referenciasYAML []byte

// Regra é uma verificação medida pelo coletor.
type Regra struct {
	ID          string            `yaml:"id"`
	Categoria   string            `yaml:"categoria"`
	Severidade  modelo.Severidade `yaml:"severidade"`
	Titulo      string            `yaml:"titulo"`
	Positivo    string            `yaml:"positivo"`
	Criterio    string            `yaml:"criterio"`
	Cobre       []string          `yaml:"cobre"`
	Referencias []string          `yaml:"referencias"`
	Correcao    string            `yaml:"correcao"`
	Aceite      string            `yaml:"aceite"`
}

//go:embed conceitos.yaml
var conceitosYAML []byte

//go:embed criterios.yaml
var criteriosYAML []byte

//go:embed axe.yaml
var axeYAML []byte

// TextoAxe traz, em ordem, o problema, o que já funciona, a correção e o que foi medido.
type TextoAxe [4]string

// Conceito explica por que uma regra existe, como é medida e de onde vem o seu limite.
type Conceito struct {
	Conceito string `yaml:"conceito" json:"conceito"`
	Base     string `yaml:"base" json:"base"` // norma, estudo ou projeto
	Porque   string `yaml:"porque" json:"porque"`
	Medida   string `yaml:"medida" json:"medida"`
	Limite   string `yaml:"limite" json:"limite"`
	Ressalva string `yaml:"ressalva" json:"ressalva"`
}

// Referencia é uma fonte conferida.
type Referencia struct {
	Texto string `yaml:"texto"`
	URL   string `yaml:"url"`
}

// Regras, Conceitos, Criterios, Referencias e Axe são carregadas uma vez, do conteúdo embutido no binário.
var (
	Regras      = ler[[]Regra](regrasYAML)
	Conceitos   = ler[map[string]Conceito](conceitosYAML)
	Criterios   = ler[map[string]Conceito](criteriosYAML)
	Referencias = ler[map[string]Referencia](referenciasYAML)
	Axe         = ler[map[string]TextoAxe](axeYAML)
)

// Explicar devolve a explicação da regra ou, se for do axe-core, a do primeiro critério da WCAG que ela cobre.
func Explicar(id string, cobre []string) (Conceito, bool) {
	if c, ok := Conceitos[id]; ok {
		return c, true
	}
	for _, k := range cobre {
		if c, ok := Criterios[k]; ok {
			return c, true
		}
	}
	return Conceito{}, false
}

func ler[T any](b []byte) T {
	var v T
	if err := yaml.Unmarshal(b, &v); err != nil {
		panic(fmt.Sprintf("catálogo inválido: %v", err))
	}
	return v
}
