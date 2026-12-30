package saida

import (
	_ "embed"
	"encoding/base64"
	"html/template"
	"strings"
	"time"

	"github.com/lukelemosp/bem-te-ui/api/internal/modelo"
)

//go:embed relatorio.html
var paginaHTML string

// As fontes vão dentro do HTML, para o PDF sair igual em qualquer máquina.
//
//go:embed fontes/nunito.woff2
var nunito []byte

//go:embed fontes/jetbrains-mono.woff2
var jetbrains []byte

func fonte(b []byte) func() template.CSS {
	css := template.CSS(`url("data:font/woff2;base64,` + base64.StdEncoding.EncodeToString(b) + `") format("woff2")`)
	return func() template.CSS { return css }
}

var pagina = template.Must(template.New("relatorio").Funcs(template.FuncMap{
	"nota":   nota,
	"nunito": fonte(nunito), "jetbrains": fonte(jetbrains),
	"efeito": Efeito,
	"par":    par, "dia": dia, "grupos": grupos,
	"notaComparacao": func() string { return notaComparacao },
	"como":           func(s string) string { return comoNome[s] },
	"resto":          func(v modelo.Verificacao) int { return v.Total - len(v.Ocorrencias) },
	"imagem": func(s string) template.URL {
		if strings.HasPrefix(s, "data:image/jpeg;base64,") { // só as capturas feitas por nós
			return template.URL(s)
		}
		return ""
	},
	"data": func(s string) string {
		t, err := time.Parse(time.RFC3339, s)
		if err != nil {
			return s
		}
		return t.Format("02/01/2006, 15:04")
	},
}).Parse(paginaHTML))

// HTML gera a versão que vira PDF. O html/template escapa tudo que veio da página.
func HTML(r *modelo.Relatorio) (string, error) {
	var b strings.Builder
	err := pagina.Execute(&b, map[string]any{
		"R": r, "Achados": r.Achados(), "Agente": r.DoAgente(), "Medidas": len(r.Verificacoes) - len(r.DoAgente()), "Bons": porSituacao(r, modelo.Aprovada),
		"Limites": Limites, "Referencias": referencias(r),
	})
	return b.String(), err
}
