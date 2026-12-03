package main

import (
	"apimockbuilder/api"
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

	api.Start(get_ver())
}
