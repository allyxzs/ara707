package main

import (
	"os"
	"strings"
	"testing"
)

func TestAnalisarExemplo(t *testing.T) {
	a := AnalisarHTML(exemploPagina)
	if a.Title != "Farol & Maré — passeios de barco em Santos ao pôr do sol" {
		t.Errorf("title = %q", a.Title)
	}
	if a.TitleLen < 30 || a.TitleLen > 70 {
		t.Errorf("title_len = %d", a.TitleLen)
	}
	if a.DescriptionLen < 70 || a.DescriptionLen > 160 {
		t.Errorf("description_len = %d", a.DescriptionLen)
	}
	if a.Canonical != "https://farolmare.example.br/passeios" || a.Lang != "pt-BR" || a.Charset != "utf-8" {
		t.Errorf("canonical/lang/charset = %q %q %q", a.Canonical, a.Lang, a.Charset)
	}
	if a.MetaRobots != "index, follow" || !strings.Contains(a.Viewport, "width=device-width") {
		t.Errorf("robots/viewport = %q %q", a.MetaRobots, a.Viewport)
	}
	if len(a.H1) != 1 || a.Headings["h2"] != 2 || a.Headings["h3"] != 1 {
		t.Errorf("headings = %v h1=%v", a.Headings, a.H1)
	}
	if a.Imagens != 3 || a.ImagensSemAlt != 1 {
		t.Errorf("imagens = %d sem alt %d", a.Imagens, a.ImagensSemAlt)
	}
	if a.LinksInternos != 4 || a.LinksExternos != 2 || a.LinksNofollow != 1 {
		t.Errorf("links = %d/%d/%d", a.LinksInternos, a.LinksExternos, a.LinksNofollow)
	}
	if a.Palavras < 150 {
		t.Errorf("palavras = %d", a.Palavras)
	}
	if len(a.OpenGraph) != 4 || a.JSONLD != 1 || a.JSONLDValidos != 1 {
		t.Errorf("og=%v jsonld=%d/%d", a.OpenGraph, a.JSONLDValidos, a.JSONLD)
	}
	if len(a.Hreflang) != 2 || a.Hreflang[0] != "en" || a.Hreflang[1] != "pt-BR" {
		t.Errorf("hreflang = %v", a.Hreflang)
	}
	soma, maximo := 0, 0
	for _, c := range a.Checagens {
		soma += c.Pontos
		maximo += c.Maximo
	}
	if maximo != 100 || soma != a.Score {
		t.Errorf("score %d soma %d maximo %d", a.Score, soma, maximo)
	}
	if a.Score < 90 { // só perde parte do alt (1 de 3 imagens)
		t.Errorf("score do exemplo = %d, esperado >= 90", a.Score)
	}
}

func TestAnalisarPaginaRuim(t *testing.T) {
	a := AnalisarHTML(`<html><head><meta name="robots" content="noindex"></head><body><h1>Um</h1><h1>Dois</h1><img src="x.jpg"></body></html>`)
	if a.Score >= 35 {
		t.Errorf("score página ruim = %d", a.Score)
	}
	if a.Classe == "" || len(a.H1) != 2 || a.ImagensSemAlt != 1 {
		t.Errorf("análise ruim inesperada: %+v", a)
	}
	for _, c := range a.Checagens {
		if c.Nome == "meta robots" && c.Pontos != 0 {
			t.Errorf("noindex deveria zerar meta robots: %+v", c)
		}
		if c.Nome == "title" && c.Estado != "falha" {
			t.Errorf("sem title deveria falhar: %+v", c)
		}
	}
}

func TestAnalisarJSONLDInvalidoELinksMesmoHost(t *testing.T) {
	a := AnalisarHTML(`<html lang="en"><head><link rel="canonical" href="https://exemplo.com/a">
<script type="application/ld+json">{quebrado</script></head>
<body><a href="https://exemplo.com/b">interno absoluto</a><a href="#topo">âncora</a>
<a href="mailto:x@exemplo.com">email</a></body></html>`)
	if a.JSONLD != 1 || a.JSONLDValidos != 0 {
		t.Errorf("jsonld = %d/%d", a.JSONLDValidos, a.JSONLD)
	}
	if a.LinksInternos != 1 || a.LinksExternos != 0 {
		t.Errorf("links = %d/%d", a.LinksInternos, a.LinksExternos)
	}
}

func TestRobotsExemplo(t *testing.T) {
	r := ParseRobots(exemploRobots)
	if len(r.Grupos) != 2 || len(r.Sitemaps) != 1 {
		t.Fatalf("grupos=%d sitemaps=%v", len(r.Grupos), r.Sitemaps)
	}
	casos := []struct {
		agente, url string
		permitido   bool
	}{
		{"*", "/passeios", true},
		{"*", "/admin/painel", false},
		{"*", "/admin/publico", true}, // Allow mais longo vence
		{"*", "/admin/publico/x", true},
		{"*", "/carrinho", false},
		{"*", "/busca?q=barco", false},
		{"Googlebot", "/busca", false},
		{"Googlebot", "/busca/ajuda", true},
		{"Googlebot", "/admin/painel", true}, // grupo específico substitui o *
		{"OutroBot", "/admin/painel", false},
	}
	for _, c := range casos {
		if v := r.Permitido(c.agente, c.url); v.Permitido != c.permitido {
			t.Errorf("Permitido(%q,%q) = %v (%s), esperado %v", c.agente, c.url, v.Permitido, v.Regra, c.permitido)
		}
	}
	if r.Grupos[0].CrawlDelay != "5" {
		t.Errorf("crawl-delay = %q", r.Grupos[0].CrawlDelay)
	}
}

func TestRobotsCoringaEAncora(t *testing.T) {
	r := ParseRobots("User-agent: *\nDisallow: /*.pdf$\nAllow: /livre.pdf$\nDisallow: /tmp/*\n")
	if r.Permitido("*", "/docs/a.pdf").Permitido {
		t.Error("*.pdf$ deveria bloquear")
	}
	if !r.Permitido("*", "/livre.pdf").Permitido {
		t.Error("allow mais longo deveria liberar /livre.pdf")
	}
	if !r.Permitido("*", "/docs/a.pdf?x=1").Permitido {
		t.Error("$ ancora o fim: com query não casa")
	}
	if r.Permitido("*", "https://exemplo.com/tmp/x").Permitido {
		t.Error("URL completa deveria virar caminho /tmp/x bloqueado")
	}
}

func TestSitemapExemploEIndice(t *testing.T) {
	s, err := ParseSitemap([]byte(exemploSitemap))
	if err != nil {
		t.Fatal(err)
	}
	if s.Tipo != "urlset" || s.Total != 5 || s.ComData != 5 {
		t.Errorf("sitemap = %+v", s)
	}
	if s.Entradas[1].Loc != "https://farolmare.example.br/passeios" || s.Entradas[1].Lastmod != "2026-12-12" {
		t.Errorf("entrada[1] = %+v", s.Entradas[1])
	}
	idx, err := ParseSitemap([]byte(`<?xml version="1.0"?><sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` +
		`<sitemap><loc>https://exemplo.com/s1.xml</loc><lastmod>2026-01-01</lastmod></sitemap></sitemapindex>`))
	if err != nil || idx.Tipo != "sitemapindex" || idx.Total != 1 {
		t.Errorf("índice = %+v err=%v", idx, err)
	}
	if _, err := ParseSitemap([]byte("<urlset><url>")); err == nil {
		t.Error("XML quebrado deveria dar erro")
	}
}

func TestDemoDeterministicaEGrafico(t *testing.T) {
	if rodarDemo() != rodarDemo() {
		t.Error("demo não determinística")
	}
	d := rodarDemo()
	for _, trecho := range []string{"score:", "robots.txt: 2 grupos", "sitemap.xml: urlset com 5 URLs", "BLOQUEADO"} {
		if !strings.Contains(d, trecho) {
			t.Errorf("demo sem %q", trecho)
		}
	}
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "<svg") {
		t.Error("grafico não determinístico")
	}
}

func TestCLIArquivosExemplo(t *testing.T) {
	var b strings.Builder
	if err := comandoAnalisar([]string{"exemplo/pagina.html"}, &b); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "score:") {
		t.Errorf("saída analisar: %s", b.String())
	}
	b.Reset()
	if err := comandoRobots([]string{"exemplo/robots.txt", "/admin/painel"}, &b); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "BLOQUEADO") {
		t.Errorf("saída robots: %s", b.String())
	}
	b.Reset()
	if err := comandoSitemap([]string{"exemplo/sitemap.xml", "--json"}, &b); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), `"total": 5`) {
		t.Errorf("saída sitemap json: %s", b.String())
	}
	if _, err := os.Stat("exemplo/pagina.html"); err != nil {
		t.Error(err)
	}
}
