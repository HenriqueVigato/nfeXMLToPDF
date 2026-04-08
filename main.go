package main

import (
	"encoding/xml"
	"fmt"
	"os"
)

func main() {
	const fontRegular = "MesloLGLNerdFont-Regular"
	const fontBold = "MesloLGLNerdFont-Bold"

	if len(os.Args) < 2 {
		fmt.Println("Uso: nfe_converter <arquivo.xml> [saida.pdf]")
		os.Exit(1)
	}

	// xmlPath := os.Args[1]
	// pdfPath := strings.TrimSuffix(xmlPath, filepath.Ext(xmlPath)) + ".pdf"
	// if len(os.Args) >= 3 {
	// 	pdfPath = os.Args[2]
	// }

	data, err := os.ReadFile("./test.xml")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao ler XML: %v\n", err)
	}

	var infNFe *InfNFe
	var proc NFeProc
	if xml.Unmarshal(data, &proc) == nil && proc.NFe.InfNFe.Ide.NNF != "" {
		infNFe = &proc.NFe.InfNFe
	} else {
		var nfe NFe
		if err := xml.Unmarshal(data, &nfe); err != nil {
			fmt.Fprintf(os.Stderr, "Erro ao parsear XML: %v\n", err)
			os.Exit(1)
		}
		infNFe = &nfe.InfNFe
	}

	fmt.Println(infNFe)
}
