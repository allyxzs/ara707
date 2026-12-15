package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

const versao = "1.0.0"

const ajuda = `ARA 707 — SEO Técnico
O farol varre o porto: saúde técnica da página para buscadores, 100% local.

Uso:
  ara707 demo                     ronda com página/robots/sitemap fictícios
  ara707 analisar <pagina.html>   analisa um HTML local [--json]
  ara707 robots <robots.txt> [url] [agente]
                                  interpreta o robots.txt e, com URL,
                                  diz se o rastreio é permitido
  ara707 sitemap <sitemap.xml>    lista loc/lastmod do sitemap [--json]
  ara707 serve [porta]            farol web em http://127.0.0.1:7070 (só local)
  ara707 grafico [arquivo]        gera o SVG das checagens da demo
                                  (padrão: assets/grafico.svg)
  ara707 versao                   mostra a versão
  ara707 help                     esta ajuda

Nada sai da máquina: nenhum arquivo é enviado e nenhuma URL é buscada.
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	var err error
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 707 SEO Técnico %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "analisar", "analise":
		err = comandoAnalisar(args[1:], os.Stdout)
	case "robots":
		err = comandoRobots(args[1:], os.Stdout)
	case "sitemap":
		err = comandoSitemap(args[1:], os.Stdout)
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err = os.WriteFile(destino, []byte(graficoSVG()), 0o644); err == nil {
			fmt.Printf("gráfico gravado em %s\n", destino)
		}
	case "serve", "servir":
		porta := 7070
		if len(args) > 1 {
			var p int
			if _, e := fmt.Sscanf(args[1], "%d", &p); e != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "erro: porta inválida:", args[1])
				os.Exit(2)
			}
			porta = p
		}
		err = servir(porta)
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func querJSON(args []string) ([]string, bool) {
	out := []string{}
	jsonOut := false
	for _, a := range args {
		if a == "--json" {
			jsonOut = true
		} else {
			out = append(out, a)
		}
	}
	return out, jsonOut
}

func imprimirJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func comandoAnalisar(args []string, w io.Writer) error {
	args, jsonOut := querJSON(args)
	if len(args) != 1 {
		return fmt.Errorf("uso: ara707 analisar <pagina.html> [--json]")
	}
	dados, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	a := AnalisarHTML(string(dados))
	if jsonOut {
		return imprimirJSON(w, a)
	}
	fmt.Fprintf(w, "score: %d/100 — %s\n", a.Score, a.Classe)
	fmt.Fprintf(w, "title (%d): %s\n", a.TitleLen, ou(a.Title, "(ausente)"))
	fmt.Fprintf(w, "description (%d): %s\n", a.DescriptionLen, ou(a.Description, "(ausente)"))
	fmt.Fprintf(w, "canonical: %s\n", ou(a.Canonical, "(ausente)"))
	fmt.Fprintf(w, "meta robots: %s · lang: %s · charset: %s · viewport: %s\n",
		ou(a.MetaRobots, "(ausente)"), ou(a.Lang, "(ausente)"), ou(a.Charset, "(ausente)"), ou(a.Viewport, "(ausente)"))
	fmt.Fprintf(w, "h1: %d · h2: %d · h3: %d · palavras: %d\n", a.Headings["h1"], a.Headings["h2"], a.Headings["h3"], a.Palavras)
	fmt.Fprintf(w, "imagens: %d (%d sem alt) · links: %d internos, %d externos, %d nofollow\n",
		a.Imagens, a.ImagensSemAlt, a.LinksInternos, a.LinksExternos, a.LinksNofollow)
	fmt.Fprintf(w, "open graph: %d tags · json-ld válido: %d/%d · hreflang: %s\n",
		len(a.OpenGraph), a.JSONLDValidos, a.JSONLD, ou(strings.Join(a.Hreflang, ", "), "(nenhum)"))
	for _, c := range a.Checagens {
		fmt.Fprintf(w, "  [%s] %-18s %2d/%2d  %s\n", c.Estado, c.Nome, c.Pontos, c.Maximo, c.Detalhe)
	}
	return nil
}

func comandoRobots(args []string, w io.Writer) error {
	args, jsonOut := querJSON(args)
	if len(args) < 1 || len(args) > 3 {
		return fmt.Errorf("uso: ara707 robots <robots.txt> [url] [agente] [--json]")
	}
	dados, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	r := ParseRobots(string(dados))
	if len(args) >= 2 {
		agente := "*"
		if len(args) == 3 {
			agente = args[2]
		}
		v := r.Permitido(agente, args[1])
		if jsonOut {
			return imprimirJSON(w, v)
		}
		estado := "permitido"
		if !v.Permitido {
			estado = "BLOQUEADO"
		}
		fmt.Fprintf(w, "%s: %s para %s (regra vencedora: %s)\n", v.Caminho, estado, v.Agente, v.Regra)
		return nil
	}
	if jsonOut {
		return imprimirJSON(w, r)
	}
	for _, g := range r.Grupos {
		fmt.Fprintf(w, "user-agent: %s\n", strings.Join(g.Agentes, ", "))
		for _, regra := range g.Regras {
			fmt.Fprintf(w, "  %s: %s\n", regra.Tipo, regra.Padrao)
		}
		if g.CrawlDelay != "" {
			fmt.Fprintf(w, "  crawl-delay: %s\n", g.CrawlDelay)
		}
	}
	for _, s := range r.Sitemaps {
		fmt.Fprintf(w, "sitemap: %s\n", s)
	}
	return nil
}

func comandoSitemap(args []string, w io.Writer) error {
	args, jsonOut := querJSON(args)
	if len(args) != 1 {
		return fmt.Errorf("uso: ara707 sitemap <sitemap.xml> [--json]")
	}
	dados, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	s, err := ParseSitemap(dados)
	if err != nil {
		return err
	}
	if jsonOut {
		return imprimirJSON(w, s)
	}
	fmt.Fprintf(w, "%s: %d entradas, %d com lastmod\n", s.Tipo, s.Total, s.ComData)
	for _, e := range s.Entradas {
		fmt.Fprintf(w, "  %s  lastmod=%s changefreq=%s priority=%s\n",
			e.Loc, ou(e.Lastmod, "-"), ou(e.Changefreq, "-"), ou(e.Priority, "-"))
	}
	return nil
}
