package main

import (
	"encoding/xml"
	"fmt"
	"strings"
)

// EntradaSitemap é um <url> ou <sitemap> do arquivo.
type EntradaSitemap struct {
	Loc        string `json:"loc"`
	Lastmod    string `json:"lastmod,omitempty"`
	Changefreq string `json:"changefreq,omitempty"`
	Priority   string `json:"priority,omitempty"`
}

// Sitemap é o sitemap.xml interpretado (urlset ou sitemapindex).
type Sitemap struct {
	Tipo     string           `json:"tipo"` // urlset | sitemapindex
	Total    int              `json:"total"`
	Entradas []EntradaSitemap `json:"entradas"`
	ComData  int              `json:"com_lastmod"`
}

type xmlURL struct {
	Loc        string `xml:"loc"`
	Lastmod    string `xml:"lastmod"`
	Changefreq string `xml:"changefreq"`
	Priority   string `xml:"priority"`
}
type xmlURLSet struct {
	XMLName xml.Name `xml:"urlset"`
	URLs    []xmlURL `xml:"url"`
}
type xmlIndex struct {
	XMLName  xml.Name `xml:"sitemapindex"`
	Sitemaps []xmlURL `xml:"sitemap"`
}

// ParseSitemap lê urlset ou sitemapindex (namespace padrão é ignorado
// pelo encoding/xml ao casar só pelo nome local).
func ParseSitemap(dados []byte) (Sitemap, error) {
	texto := string(dados)
	var entradas []xmlURL
	tipo := ""
	if strings.Contains(texto, "<sitemapindex") {
		var idx xmlIndex
		if err := xml.Unmarshal(dados, &idx); err != nil {
			return Sitemap{}, fmt.Errorf("sitemapindex inválido: %w", err)
		}
		tipo, entradas = "sitemapindex", idx.Sitemaps
	} else {
		var set xmlURLSet
		if err := xml.Unmarshal(dados, &set); err != nil {
			return Sitemap{}, fmt.Errorf("urlset inválido: %w", err)
		}
		tipo, entradas = "urlset", set.URLs
	}
	s := Sitemap{Tipo: tipo, Entradas: []EntradaSitemap{}}
	for _, e := range entradas {
		loc := strings.TrimSpace(e.Loc)
		if loc == "" {
			continue
		}
		en := EntradaSitemap{Loc: loc, Lastmod: strings.TrimSpace(e.Lastmod),
			Changefreq: strings.TrimSpace(e.Changefreq), Priority: strings.TrimSpace(e.Priority)}
		if en.Lastmod != "" {
			s.ComData++
		}
		s.Entradas = append(s.Entradas, en)
	}
	s.Total = len(s.Entradas)
	return s, nil
}
