
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	a := os.Args[1:]
	if len(a) == 0 || a[0] == "-h" || a[0] == "--help" {
		fmt.Println("Uso: ara263 demo | organizar <arquivo.json> | grafico [saida.svg] | serve | --version")
		return
	}
	switch a[0] {
	case "--version":
		fmt.Println("ara263 1.0.0")
	case "demo":
		imprimir(analisar(demoDados()))
	case "organizar":
		if len(a) < 2 {
			fmt.Fprintln(os.Stderr, "informe o arquivo JSON")
			os.Exit(2)
		}
		b, err := os.ReadFile(a[1])
		if err != nil {
			panic(err)
		}
		var c Coletivo
		if err := json.Unmarshal(b, &c); err != nil {
			panic(err)
		}
		imprimir(analisar(c))
	case "grafico":
		svg := graficoSVG()
		if len(a) > 1 {
			if err := os.WriteFile(a[1], []byte(svg), 0o644); err != nil {
				panic(err)
			}
			fmt.Println(a[1])
		} else {
			fmt.Print(svg)
		}
	case "serve":
		serve()
	default:
		fmt.Fprintln(os.Stderr, "comando desconhecido:", a[0])
		os.Exit(2)
	}
}
