package main

import (
	"fmt"
	"html/template"
	"os"
)

func renderHTML(d *DanfeData, tmplPath, outHTML string) error {
	funcMap := template.FuncMap{
		"fmtCNPJ":  fmtCNPJ,
		"fmtCPF":   fmtCPF,
		"fmtDoc":   fmtDoc,
		"fmtCEP":   fmtCEP,
		"fmtDate":  fmtDate,
		"fmtHora":  fmtHora,
		"fmtFrete": fmtFrete,
		"fmtChave": fmtChave,
		"cst":      cst,
		"vbc":      vbc,
		"vicms":    vicms,
		"picms":    picms,
		"vipi":     vipi,
		"pipi":     pipi,
		"chunk":    chunk,
		"padDup":   padDup,
	}

	tmplContent, err := os.ReadFile(tmplPath)
	if err != nil {
		return fmt.Errorf("template nao encontrado (%s): %w\n"+"Certifique-se de que danfe.html.tmpl esta na mesma pasta do executavel", tmplPath, err)
	}

	tmpl, err := template.New("danfe").Funcs(funcMap).Parse(string(tmplContent))
	if err != nil {
		return fmt.Errorf("erro ao compilar o template: %w", err)
	}

	f, err := os.Create(outHTML)
	if err != nil {
		return fmt.Errorf("erro ao criar o HTML: %w", err)
	}

	defer f.Close()
	return tmpl.Execute(f, d)
}
