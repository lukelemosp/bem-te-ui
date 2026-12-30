package catalogo

import "testing"

func TestCatalogoCompleto(t *testing.T) {
	vistos := map[string]bool{}
	for _, r := range Regras {
		if vistos[r.ID] {
			t.Errorf("%s repetida", r.ID)
		}
		vistos[r.ID] = true
		if r.Titulo == "" || r.Positivo == "" || r.Criterio == "" || r.Correcao == "" || r.Aceite == "" || r.Categoria == "" {
			t.Errorf("%s incompleta", r.ID)
		}
		if r.Severidade < 1 || r.Severidade > 4 {
			t.Errorf("%s com severidade %d", r.ID, r.Severidade)
		}
		if len(r.Referencias) == 0 {
			t.Errorf("%s sem referência", r.ID)
		}
		for _, ref := range r.Referencias {
			if Referencias[ref].URL == "" {
				t.Errorf("%s cita referência inexistente: %s", r.ID, ref)
			}
		}
	}
}

func TestTodaRegraTemExplicacao(t *testing.T) {
	for _, r := range Regras {
		c, ok := Conceitos[r.ID]
		if !ok {
			t.Errorf("%s não tem explicação", r.ID)
			continue
		}
		if c.Conceito == "" || c.Porque == "" || c.Medida == "" || c.Limite == "" || c.Ressalva == "" {
			t.Errorf("%s tem explicação incompleta", r.ID)
		}
		if c.Base != "norma" && c.Base != "estudo" && c.Base != "projeto" {
			t.Errorf("%s tem base desconhecida: %q", r.ID, c.Base)
		}
	}
	if len(Conceitos) != len(Regras) {
		t.Errorf("há %d explicações para %d regras", len(Conceitos), len(Regras))
	}
}
