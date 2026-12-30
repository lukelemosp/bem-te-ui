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

// Referencia é uma fonte conferida.
type Referencia struct {
	Texto string `yaml:"texto"`
	URL   string `yaml:"url"`
}

// Regras e Referencias são carregadas uma vez, do conteúdo embutido no binário.
var (
	Regras      = ler[[]Regra](regrasYAML)
	Referencias = ler[map[string]Referencia](referenciasYAML)
)

func ler[T any](b []byte) T {
	var v T
	if err := yaml.Unmarshal(b, &v); err != nil {
		panic(fmt.Sprintf("catálogo inválido: %v", err))
	}
	return v
}
