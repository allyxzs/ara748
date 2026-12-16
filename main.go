package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

const versao = "1.0.0"

func uso() {
	fmt.Print(`ARA 748 — Cache de CI (escaninhos de correio)
Pipelines rápidas reaproveitando o que não mudou. Nada sai da máquina.

Uso:
  ara748 demo                     simulação determinística de exemplo
  ara748 simular [arquivo]        simula um pipeline JSON (sem arquivo: stdin)
  ara748 simular --json arq       relatório em JSON
  ara748 grafico [arquivo]        gera assets/grafico.svg (ou stdout)
  ara748 serve                    interface web em http://127.0.0.1:7480
  ara748 --version | --help
`)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	switch args[0] {
	case "--version", "-v":
		fmt.Println("ara748", versao)
	case "--help", "-h", "ajuda":
		uso()
	case "demo":
		fmt.Print(RelatorioDemo().ResumoTexto())
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(GraficoSVG())
		}
	case "simular":
		rest := args[1:]
		jsonOut := false
		if len(rest) > 0 && rest[0] == "--json" {
			jsonOut = true
			rest = rest[1:]
		}
		var dados []byte
		var err error
		if len(rest) > 0 && rest[0] != "-" {
			dados, err = os.ReadFile(rest[0])
		} else {
			dados, err = io.ReadAll(os.Stdin)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro ao ler pipeline:", err)
			os.Exit(1)
		}
		var cfg Config
		if err := json.Unmarshal(dados, &cfg); err != nil {
			fmt.Fprintln(os.Stderr, "JSON inválido:", err)
			os.Exit(1)
		}
		rel := Simular(cfg)
		if jsonOut {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(rel)
		} else {
			fmt.Print(rel.ResumoTexto())
		}
	case "serve":
		if err := Servir(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "comando desconhecido:", args[0])
		uso()
		os.Exit(1)
	}
}
