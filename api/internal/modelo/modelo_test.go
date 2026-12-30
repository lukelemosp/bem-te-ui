package modelo

import "testing"

func TestPontuar(t *testing.T) {
	v := func(id, s string, p Severidade) Verificacao {
		return Verificacao{ID: id, Categoria: "x", Situacao: s, Severidade: p}
	}
	vs := []Verificacao{v("a", Aprovada, 3), v("b", Reprovada, 1), v("c", NaoAplicavel, 4), v("d", Inconclusiva, 4)}
	if n := Pontuar(vs, "x"); n == nil || *n != 75 {
		t.Fatalf("esperado 75, veio %v", n)
	}
	if n := Pontuar(vs, "x", "b"); *n != 100 {
		t.Fatalf("simulação: %d", *n)
	}
	if Pontuar(vs, "outra") != nil {
		t.Fatal("categoria sem verificação não pode ter nota")
	}
	muitas := []Verificacao{v("b", Reprovada, 1)}
	for range 300 {
		muitas = append(muitas, v("a", Aprovada, 4))
	}
	if n := Pontuar(muitas, "x"); *n != 99 {
		t.Fatalf("com falha não pode ser 100: %d", *n)
	}
}
