package main

import (
	"html/template"
	"strings"
	"time"
)

func fmtCNPJ(s string) string {
	if len(s) != 14 {
		return s
	}
	return s[0:2] + "." + s[2:5] + "." + s[5:8] + "/" + s[8:12] + "-" + s[12:14]
}

func fmtCPF(s string) string {
	if len(s) != 11 {
		return s
	}
	return s[0:3] + "." + s[3:6] + "." + s[6:9] + "-" + s[9:11]
}

func fmtDoc(cnpj, cpf string) string {
	if cnpj != "" {
		return fmtCNPJ(cnpj)
	}
	return fmtCPF(cpf)
}

func fmtCEP(s string) string {
	if len(s) != 8 {
		return s
	}
	return s[0:5] + "-" + s[5:8]
}

func fmtDate(s string) string {
	for _, l := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02"} {
		if t, err := time.Parse(l, s); err == nil {
			return t.Format("02/01/2006")
		}
	}
	return s
}

func fmtHora(s string) string {
	for _, l := range []string{time.RFC3339, "2006-01-02T15:04:05"} {
		if t, err := time.Parse(l, s); err == nil {
			return t.Format("15:04:05")
		}
	}
	return ""
}

func fmtFrete(c string) string {
	switch c {
	case "0":
		return "0 - Por conta do emitente (CIF)"
	case "1":
		return "1 - Por conta do dest./rem. (FOB)"
	case "2":
		return "2 - Por conta de terceiros"
	case "3":
		return "3 - Próprio/remetente"
	case "4":
		return "4 - Próprio/destinatário"
	case "9":
		return "9 - Sem frete"
	}
	return c
}

func fmtChave(chave string) string {
	chave = strings.ReplaceAll(chave, " ", "")
	var parts []string
	for i := 0; i < len(chave); i += 4 {
		end := i + 4
		if end > len(chave) {
			end = len(chave)
		}
		parts = append(parts, chave[i:end])
	}
	return strings.Join(parts, " ")
}

func firstICMS(det Det) *ICMSInner {
	if len(det.Imposto.ICMS.Inner) > 0 {
		return &det.Imposto.ICMS.Inner[0]
	}
	return nil
}

func firstIPI(det Det) *IPIInner {
	if len(det.Imposto.IPI.Inner) > 0 {
		return &det.Imposto.IPI.Inner[0]
	}
	return nil
}

func cst(det Det) string {
	if ic := firstICMS(det); ic != nil {
		if ic.CST != "" {
			return ic.CST
		}

		return ic.CSOSN
	}
	return ""
}

func vbc(det Det) string {
	if ic := firstICMS(det); ic != nil && ic.VBC != "" {
		return ic.VBC
	}
	return "0,00"
}

func vicms(det Det) string {
	if ic := firstICMS(det); ic != nil && ic.VICMS != "" {
		return ic.VICMS
	}
	return "0,00"
}

func picms(det Det) string {
	if ic := firstICMS(det); ic != nil {
		return ic.PICMS
	}
	return ""
}

func vipi(det Det) string {
	if ip := firstIPI(det); ip != nil && ip.VIPI != "" {
		return ip.VIPI
	}
	return "0,00"
}

func pipi(det Det) string {
	if ip := firstIPI(det); ip != nil {
		return ip.PIPI
	}

	return ""
}

func chunk(dups []Dup, n int) [][]Dup {
	var result [][]Dup
	for i := 0; i < len(dups); i += n {
		end := i + n
		if end > len(dups) {
			end = len(dups)
		}
		result = append(result, dups[i:end])
	}
	return result
}

func padDup(dups []Dup, n int) template.HTML {
	pad := n - len(dups)
	if pad <= 0 {
		return ""
	}
	var sb strings.Builder
	for i := 0; i < pad; i++ {
		sb.WriteString("<td></td><td></td><td></td>")
	}
	return template.HTML(sb.String())
}

// ─── Extrai chave de acesso ───────────────────────────────────────────────────

func extractChave(raw []byte) string {
	s := string(raw)
	marker := `Id="NFe`
	idx := strings.Index(s, marker)
	if idx == -1 {
		return ""
	}
	start := idx + len(marker)
	if start+44 > len(s) {
		return ""
	}
	candidate := s[start : start+44]
	if strings.ContainsAny(candidate, ` "<`) {
		return ""
	}
	return candidate
}
