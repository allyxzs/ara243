package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

const ajuda = `ARA 243 — Chats Saudáveis
Etiqueta, limites e bem-estar em mensageiros, sem sair da máquina.

Uso:
  ara243 demo                    retrato offline (simulação local rotulada)
  ara243 analisar <arquivo.json> volume, níveis e amostras sinalizadas
  ara243 serve [--porta N]       painel web em http://127.0.0.1:2430
  ara243 grafico [arquivo]       medidor SVG da demo (padrão: assets/grafico.svg)
  ara243 --version               mostra a versão
  ara243 help                    esta ajuda

Nenhum mensageiro é acessado: você fornece os números, o 243 organiza.
Segredos nas amostras aparecem sempre mascarados (••••).
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "--version", "version", "versao", "-v":
		fmt.Printf("ara243 %s\n", versao)
	case "demo":
		imprimir(Demo())
	case "analisar":
		if len(args) < 2 {
			falhar(fmt.Errorf("informe o arquivo JSON (ex.: exemplo/chats-exemplo.json)"))
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			falhar(err)
		}
		res, err := Analisar(dados)
		if err != nil {
			falhar(err)
		}
		imprimir(res)
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(GraficoSVG()), 0o644); err != nil {
			falhar(err)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := 2430
		resto := args[1:]
		for i, a := range resto {
			valor := ""
			if a == "--porta" && i+1 < len(resto) {
				valor = resto[i+1]
			} else if !strings.HasPrefix(a, "--") {
				valor = a
			}
			if valor != "" {
				var p int
				if _, err := fmt.Sscanf(valor, "%d", &p); err != nil || p < 1 || p > 65535 {
					fmt.Fprintln(os.Stderr, "erro: porta inválida:", valor)
					os.Exit(2)
				}
				porta = p
			}
		}
		if err := servir(porta); err != nil {
			falhar(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}

func imprimir(res Resultado) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(res)
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}
