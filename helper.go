package main

import "time"

func fmtCNPJ(s string) string {
	if len(s) != 14 {
		return s
	}
	return s[0:2] + "." + s[2:5] + "." + s[5:8] + "." + s[8:12] + "-" + s[12:14]
}

func fmtCEP(s string) string {
	if len(s) != 8 {
		return s
	}
	return s[0:5] + "-" + s[5:8]
}

func fmtDate(s string) string {
	for _, l := range []string{time.RFC3339, "2006-01-02"} {
		if t, err := time.Parse(l, s); err == nil {
			return t.Format("02/01/2006")
		}
	}
	return s
}

func fmtFrete(s string) string {
	switch s {
	case "0":
		return "0 - Emitente"
	case "1":
		return "1 - Destinatario"
	case "2":
		return "2 - Terceiro"
	case "9":
		return "Sem frete"
	}
	return s
}

func trunc(s string, max int) string {
	r := []rune(s)
	if len(s) > max {
		return string(r[:max]) + "..."
	}
	return s
}
