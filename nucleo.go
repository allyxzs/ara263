
package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

type Desafio struct {
	Tema          string `json:"tema"`
	Participantes int    `json:"participantes"`
	Entregas      int    `json:"entregas"`
	Prazo         string `json:"prazo"`
}
type Album struct {
	Titulo    string   `json:"titulo"`
	Fotos     int      `json:"fotos"`
	Curadores []string `json:"curadores"`
}
type Exposicao struct {
	Local      string `json:"local"`
	Obras      int    `json:"obras"`
	Capacidade int    `json:"capacidade"`
}
type Coletivo struct {
	Nome         string    `json:"nome"`
	Referencia   string    `json:"referencia"`
	Desafios     []Desafio `json:"desafios"`
	Albuns       []Album   `json:"albuns"`
	Exposicao    Exposicao `json:"exposicao"`
	ContatoToken string    `json:"contato_token"`
}
type Resultado struct {
	Agente          string   `json:"agente"`
	Nome            string   `json:"nome"`
	Desafios        int      `json:"desafios"`
	Participantes   int      `json:"participantes"`
	Entregas        int      `json:"entregas"`
	EntregaPct      int      `json:"entrega_pct"`
	DesafioDoMes    string   `json:"desafio_do_mes"`
	Albuns          int      `json:"albuns"`
	Fotos           int      `json:"fotos"`
	Obras           int      `json:"obras"`
	Capacidade      int      `json:"capacidade"`
	OcupacaoPct     int      `json:"ocupacao_pct"`
	TokenMascarado  string   `json:"contato_token_mascarado"`
	Avisos          []string `json:"avisos"`
}

func mascarar(s string) string {
	r := []rune(s)
	if len(r) > 4 {
		return string(r[:2]) + "***" + string(r[len(r)-1:])
	}
	if len(r) == 0 {
		return ""
	}
	return "***"
}

func demoDados() Coletivo {
	return Coletivo{
		Nome: "Coletivo Luz da Rua", Referencia: "2026-12-16",
		Desafios: []Desafio{
			{Tema: "Sombras do meio-dia", Participantes: 22, Entregas: 18, Prazo: "2026-12-31"},
			{Tema: "Mercados e feiras", Participantes: 17, Entregas: 9, Prazo: "2026-12-20"},
			{Tema: "Retratos de vizinhos", Participantes: 14, Entregas: 14, Prazo: "2026-12-18"},
		},
		Albuns: []Album{
			{Titulo: "Bairro em foco", Fotos: 86, Curadores: []string{"Lia Prado", "Tomás Reis"}},
			{Titulo: "Rio e margem", Fotos: 54, Curadores: []string{"Marta Sol"}},
			{Titulo: "Noite aberta", Fotos: 37, Curadores: []string{}},
		},
		Exposicao:    Exposicao{Local: "Biblioteca municipal", Obras: 42, Capacidade: 50},
		ContatoToken: "segredo-ficticio-263",
	}
}

func analisar(c Coletivo) Resultado {
	r := Resultado{Agente: "ara263", Nome: c.Nome, Desafios: len(c.Desafios), Albuns: len(c.Albuns),
		Obras: c.Exposicao.Obras, Capacidade: c.Exposicao.Capacidade,
		TokenMascarado: mascarar(c.ContatoToken), Avisos: []string{}}
	melhor := -1
	for _, d := range c.Desafios {
		r.Participantes += d.Participantes
		r.Entregas += d.Entregas
		if d.Entregas > melhor {
			melhor, r.DesafioDoMes = d.Entregas, d.Tema
		}
		if d.Entregas < d.Participantes {
			r.Avisos = append(r.Avisos, fmt.Sprintf("desafio '%s': faltam %d entrega(s) (prazo %s)", d.Tema, d.Participantes-d.Entregas, d.Prazo))
		}
	}
	for _, a := range c.Albuns {
		r.Fotos += a.Fotos
		if len(a.Curadores) == 0 {
			r.Avisos = append(r.Avisos, fmt.Sprintf("álbum '%s' sem curador(a)", a.Titulo))
		}
	}
	if r.Participantes > 0 {
		r.EntregaPct = r.Entregas * 100 / r.Participantes
	}
	if r.Capacidade > 0 {
		r.OcupacaoPct = r.Obras * 100 / r.Capacidade
	}
	if r.Obras > r.Capacidade {
		r.Avisos = append(r.Avisos, fmt.Sprintf("exposição com obras além da capacidade: %d/%d", r.Obras, r.Capacidade))
	}
	sort.Strings(r.Avisos)
	return r
}

func imprimir(r Resultado) {
	fmt.Printf("📷 %s — desafios, álbuns e exposição\n", r.Nome)
	fmt.Printf("Desafios: %d · participantes: %d · entregas: %d (%d%%)\n", r.Desafios, r.Participantes, r.Entregas, r.EntregaPct)
	fmt.Printf("Desafio em destaque: %s\n", r.DesafioDoMes)
	fmt.Printf("Álbuns: %d · fotos catalogadas: %d\n", r.Albuns, r.Fotos)
	fmt.Printf("Exposição: %d/%d obras (%d%% da parede)\n", r.Obras, r.Capacidade, r.OcupacaoPct)
	for _, a := range r.Avisos {
		fmt.Printf("  ⚠ %s\n", a)
	}
	if r.TokenMascarado != "" {
		fmt.Printf("  token de contato (mascarado): %s\n", r.TokenMascarado)
	}
}

func graficoSVG() string {
	r := analisar(demoDados())
	barras := []struct {
		rot string
		v   int
		cor string
	}{{"Entregas dos desafios", r.EntregaPct, "#22d3ee"}, {"Parede da exposição", r.OcupacaoPct, "#e2e8f0"}}
	var b strings.Builder
	b.WriteString("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 720 300\">\n<rect width=\"720\" height=\"300\" fill=\"#050708\"/>\n")
	b.WriteString("<text x=\"36\" y=\"48\" font-family=\"sans-serif\" font-size=\"26\" font-weight=\"bold\" fill=\"#fff\">Fotografia Coletiva — entregas e exposição</text>\n")
	for i, x := range barras {
		y := 100 + i*82
		fmt.Fprintf(&b, "<text x=\"36\" y=\"%d\" font-family=\"sans-serif\" font-size=\"18\" fill=\"#a5f3fc\">%s</text>\n", y+24, x.rot)
		fmt.Fprintf(&b, "<rect x=\"300\" y=\"%d\" width=\"340\" height=\"34\" rx=\"17\" fill=\"#164e63\"/>\n", y)
		fmt.Fprintf(&b, "<rect x=\"300\" y=\"%d\" width=\"%d\" height=\"34\" rx=\"17\" fill=\"%s\"/>\n", y, 340*x.v/100, x.cor)
		fmt.Fprintf(&b, "<text x=\"652\" y=\"%d\" font-family=\"sans-serif\" font-size=\"18\" fill=\"#fff\">%d%%</text>\n", y+24, x.v)
	}
	b.WriteString("</svg>\n")
	return b.String()
}

func resultadoJSON(r Resultado) []byte {
	b, _ := json.Marshal(r)
	return b
}
