package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed exemplo/pagina.html
var exemploPagina string

//go:embed exemplo/robots.txt
var exemploRobots string

//go:embed exemplo/sitemap.xml
var exemploSitemap string

// RelatorioDemo junta página, robots e sitemap do exemplo fictício.
type RelatorioDemo struct {
	Pagina    Analise          `json:"pagina"`
	Robots    Robots           `json:"robots"`
	Vereditos []VereditoRobots `json:"vereditos"`
	Sitemap   Sitemap          `json:"sitemap"`
}

func relatorioDemo() RelatorioDemo {
	rob := ParseRobots(exemploRobots)
	sm, _ := ParseSitemap([]byte(exemploSitemap))
	return RelatorioDemo{
		Pagina: AnalisarHTML(exemploPagina),
		Robots: rob,
		Vereditos: []VereditoRobots{
			rob.Permitido("*", "https://farolmare.example.br/passeios"),
			rob.Permitido("*", "https://farolmare.example.br/admin/painel"),
			rob.Permitido("*", "https://farolmare.example.br/admin/publico"),
			rob.Permitido("Googlebot", "https://farolmare.example.br/busca/ajuda"),
			rob.Permitido("*", "https://farolmare.example.br/carrinho"),
		},
		Sitemap: sm,
	}
}

// rodarDemo é determinística e offline: só lê os exemplos embutidos.
func rodarDemo() string {
	d := relatorioDemo()
	a := d.Pagina
	var b strings.Builder
	b.WriteString("ARA 707 — SEO Técnico · ronda do farol (demo offline, dados fictícios)\n")
	fmt.Fprintf(&b, "score: %d/100 — %s\n", a.Score, a.Classe)
	fmt.Fprintf(&b, "title (%d): %s\n", a.TitleLen, a.Title)
	fmt.Fprintf(&b, "description (%d): %s\n", a.DescriptionLen, a.Description)
	fmt.Fprintf(&b, "canonical: %s\n", a.Canonical)
	fmt.Fprintf(&b, "meta robots: %s · lang: %s · charset: %s · viewport: %s\n", a.MetaRobots, a.Lang, a.Charset, a.Viewport)
	fmt.Fprintf(&b, "h1: %d · h2: %d · h3: %d · palavras: %d\n", a.Headings["h1"], a.Headings["h2"], a.Headings["h3"], a.Palavras)
	fmt.Fprintf(&b, "imagens: %d (%d sem alt) · links: %d internos, %d externos, %d nofollow\n",
		a.Imagens, a.ImagensSemAlt, a.LinksInternos, a.LinksExternos, a.LinksNofollow)
	fmt.Fprintf(&b, "open graph: %d/3 · json-ld válido: %d/%d · hreflang: %s\n",
		ogPrincipais(a), a.JSONLDValidos, a.JSONLD, strings.Join(a.Hreflang, ", "))
	b.WriteString("checagens:\n")
	for _, c := range a.Checagens {
		fmt.Fprintf(&b, "  [%s] %-18s %2d/%2d  %s\n", c.Estado, c.Nome, c.Pontos, c.Maximo, c.Detalhe)
	}
	fmt.Fprintf(&b, "robots.txt: %d grupos, sitemaps: %s\n", len(d.Robots.Grupos), strings.Join(d.Robots.Sitemaps, ", "))
	for _, v := range d.Vereditos {
		estado := "permitido"
		if !v.Permitido {
			estado = "BLOQUEADO"
		}
		fmt.Fprintf(&b, "  %s %-10s %s (%s)\n", v.Agente, estado, v.Caminho, v.Regra)
	}
	fmt.Fprintf(&b, "sitemap.xml: %s com %d URLs, %d com lastmod\n", d.Sitemap.Tipo, d.Sitemap.Total, d.Sitemap.ComData)
	for _, e := range d.Sitemap.Entradas {
		fmt.Fprintf(&b, "  %s  lastmod=%s priority=%s\n", e.Loc, e.Lastmod, e.Priority)
	}
	return b.String()
}

func ogPrincipais(a Analise) int {
	n := 0
	for _, k := range []string{"og:title", "og:description", "og:image"} {
		if a.OpenGraph[k] != "" {
			n++
		}
	}
	return n
}
