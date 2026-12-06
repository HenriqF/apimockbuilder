package main

import (
	"apimockbuilder/api"
	"fmt"
	"log"
	"log/slog"
	"os"
	"path/filepath"
)

func get_ver() string {
	exe, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	versao_b, err := os.ReadFile(filepath.Join(filepath.Dir(exe), ".versao"))
	if err != nil {
		log.Fatal(err)
	}

	return string(versao_b)
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
	}))
	slog.SetDefault(logger)

	// operacao := `[
	// 	["resposta", {
	// 		"status": "@200",
	// 		"body": "@ maiusculo 2"
	// 		}]
	// ]`
	// ambiente := make(map[string]ops.Valor)
	// _, resposta := api.Executar_regras(operacao, ambiente)
	// fmt.Println(resposta)

	fmt.Println("RODANDO")
	api.Start(get_ver())
}
