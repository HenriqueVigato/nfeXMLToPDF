package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Uso: nfe_converter <arquivo.xml>")
		os.Exit(1)
	}

	xmlPath := os.Args[1]

	base := strings.TrimSuffix(xmlPath, filepath.Ext(xmlPath))
	htmlPath := base + ".html"

	execDir, _ := filepath.Abs(filepath.Dir(os.Args[0]))
	tmplPath := filepath.Join(execDir, "danfe.html.tmpl")
	if _, err := os.Stat(tmplPath); err != nil {
		tmplPath = filepath.Join(filepath.Dir(xmlPath), "danfe.html.tmpl")
	}

	raw, err := os.ReadFile(xmlPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "erro ao ler o XML: %v \n", err)
		os.Exit(1)
	}

	d, err := parseNFe(raw)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
	}

	if err := renderHTML(d, tmplPath, htmlPath); err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao gerar o HTML: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ PDF gerado:  %s\n", htmlPath)
	fmt.Println("💡 Abra o arquivo no navegador e use Ctrl+P → Salvar como PDF.")
}
