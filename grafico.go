package main

import (
	"fmt"
	"strings"
)

// graficoSVG desenha, de forma determinística, o feixe do farol e as
// barras de cada checagem da demo (pontos obtidos / máximo).
func graficoSVG() string {
	a := relatorioDemo().Pagina
	const larg, alt = 820, 460
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", larg, alt, larg, alt)
	b.WriteString(`<rect width="820" height="460" fill="#0b1d33"/>` + "\n")
	// feixe
	b.WriteString(`<polygon points="118,92 760,20 760,190" fill="#ffd97a" opacity="0.20"/>` + "\n")
	// mar
	b.WriteString(`<rect y="360" width="820" height="100" fill="#123a5c"/>` + "\n")
	for i := 0; i < 12; i++ {
		x := 20 + i*68
		y := 385 + (i%3)*22
		fmt.Fprintf(&b, `<path d="M%d %d q14 -8 28 0 q14 8 28 0" stroke="#7fb6d9" fill="none" stroke-width="2"/>`+"\n", x, y)
	}
	// farol
	b.WriteString(`<polygon points="92,360 104,130 132,130 144,360" fill="#f4ead8"/>` + "\n")
	b.WriteString(`<polygon points="98,300 138,300 141,360 95,360" fill="#c8433c"/>` + "\n")
	b.WriteString(`<polygon points="101,215 135,215 137,258 99,258" fill="#c8433c"/>` + "\n")
	b.WriteString(`<rect x="100" y="104" width="36" height="28" fill="#2b2b2b"/>` + "\n")
	b.WriteString(`<circle cx="118" cy="118" r="10" fill="#ffd97a"/>` + "\n")
	b.WriteString(`<polygon points="94,104 142,104 118,78" fill="#c8433c"/>` + "\n")
	fmt.Fprintf(&b, `<text x="118" y="410" text-anchor="middle" font-family="monospace" font-size="26" fill="#ffd97a">%d/100</text>`+"\n", a.Score)
	b.WriteString(`<text x="230" y="52" font-family="monospace" font-size="20" fill="#f4ead8">ARA 707 · SEO Técnico — checagens da demo</text>` + "\n")
	// barras: duas colunas de checagens
	for i, c := range a.Checagens {
		col := i / 8
		lin := i % 8
		x := 230 + col*300
		y := 84 + lin*34
		largura := 0
		if c.Maximo > 0 {
			largura = 150 * c.Pontos / c.Maximo
		}
		cor := "#e2574c"
		if c.Estado == "ok" {
			cor = "#5fc98a"
		} else if c.Estado == "aviso" {
			cor = "#ffd97a"
		}
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="12" fill="#cfe3f2">%s</text>`+"\n", x, y+4, escaparXML(c.Nome))
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="150" height="10" fill="#1d3d5c"/>`+"\n", x, y+8)
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="10" fill="%s"/>`+"\n", x, y+8, largura, cor)
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="12" fill="#f4ead8">%d/%d</text>`+"\n", x+158, y+17, c.Pontos, c.Maximo)
	}
	b.WriteString("</svg>\n")
	return b.String()
}

func escaparXML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}
