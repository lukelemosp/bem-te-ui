package saida

import (
	"encoding/json"
	"errors"
	"regexp"

	"github.com/lukelemosp/bem-te-ui/api/internal/modelo"
)

// identificador resume o relatório em uma linha de JSON. O Marshal escapa < e >,
// e tudo fica em uma linha só, então o texto não consegue sair de onde é gravado.
func identificador(r *modelo.Relatorio) string {
	i := modelo.Identificador{Arquivo: r.Arquivo, Data: r.Data, Alvo: r.Alvo, Verificacoes: map[string]string{}}
	for _, v := range r.Verificacoes {
		if v.ObtidoPor == modelo.PeloAgente {
			i.Agente = append(i.Agente, v.ID)
		} else {
			i.Verificacoes[v.ID] = v.Situacao
		}
	}
	b, _ := json.Marshal(i)
	return string(b)
}

var fimPDF = regexp.MustCompile(`startxref\s+(\d+)\s+%%EOF\s*$`)

// IdentificarPDF grava o identificador como comentário do PDF, que nenhum leitor exibe.
// O final é repetido para o arquivo continuar válido.
func IdentificarPDF(pdf []byte, r *modelo.Relatorio) ([]byte, error) {
	m := fimPDF.FindSubmatch(pdf)
	if m == nil {
		return nil, errors.New("o PDF gerado está incompleto")
	}
	fim := "\n" + modelo.MarcaPDF + identificador(r) + "\nstartxref\n" + string(m[1]) + "\n%%EOF\n"
	return append(append([]byte{}, pdf...), fim...), nil
}
