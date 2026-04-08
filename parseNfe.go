package main

import (
	"encoding/xml"
	"fmt"
)

func parseNFe(raw []byte) (*DanfeData, error) {
	var d DanfeData
	d.ChaveAcesso = extractChave(raw)

	var proc NFeProc

	if err := xml.Unmarshal(raw, &proc); err == nil && proc.NFe.InfNFe.Ide.NNF != "" {
		d.InfNFe = proc.NFe.InfNFe
		d.Protocolo = proc.ProtNFe.InfProt.NProt
		d.DhRecbto = proc.ProtNFe.InfProt.DhRecbto

		return &d, nil
	}

	var nfe NFe
	if err := xml.Unmarshal(raw, &nfe); err != nil {
		return nil, fmt.Errorf("erro ao parsear XML: %w", err)
	}
	d.InfNFe = nfe.InfNFe
	return &d, nil
}
