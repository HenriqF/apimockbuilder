package main

import (
	"apimockbuilder/api"
	"log"
	"os"
	"path/filepath"
)

func get_ver() string{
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
	api.Start(get_ver())
}
