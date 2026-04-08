package main

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Uso: nfe_converter <arquivo.xml>")
		os.Exit(1)
	}

	xmlPath := os.Args[1]

	data, err := os.ReadFile(xmlPath)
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
	infNFe.Emit.CNPJ = fmtCNPJ(infNFe.Emit.CNPJ)
	infNFe.Dest.CNPJ = fmtCNPJ(infNFe.Dest.CNPJ)
	infNFe.Transp.ModFrete = fmtFrete(infNFe.Transp.ModFrete)
	infNFe.Ide.DhEmi = fmtDate(infNFe.Ide.DhEmi)
	for _, dup := range infNFe.Cobr.Dup {
		dup.DVenc = fmtDate(dup.DVenc)
	}

	dataJSON, _ := json.MarshalIndent(infNFe, "", " ")

	fmt.Println(string(dataJSON))
}
