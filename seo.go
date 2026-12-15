package main

import (
	"encoding/json"
	"html"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// Analise é o relatório técnico de uma página HTML.
type Analise struct {
	Score          int               `json:"score"`
	Classe         string            `json:"classe"`
	Title          string            `json:"title"`
	TitleLen       int               `json:"title_len"`
	Description    string            `json:"description"`
	DescriptionLen int               `json:"description_len"`
	Canonical      string            `json:"canonical"`
	MetaRobots     string            `json:"meta_robots"`
	Lang           string            `json:"lang"`
	Charset        string            `json:"charset"`
	Viewport       string            `json:"viewport"`
	H1             []string          `json:"h1"`
	Headings       map[string]int    `json:"headings"`
	Imagens        int               `json:"imagens"`
	ImagensSemAlt  int               `json:"imagens_sem_alt"`
	LinksInternos  int               `json:"links_internos"`
	LinksExternos  int               `json:"links_externos"`
	LinksNofollow  int               `json:"links_nofollow"`
	Palavras       int               `json:"palavras"`
	OpenGraph      map[string]string `json:"open_graph"`
	JSONLD         int               `json:"json_ld_blocos"`
	JSONLDValidos  int               `json:"json_ld_validos"`
	Hreflang       []string          `json:"hreflang"`
	Checagens      []Checagem        `json:"checagens"`
}

// Checagem é um item pontuado do score (determinístico, soma 100).
type Checagem struct {
	Nome    string `json:"nome"`
	Estado  string `json:"estado"` // ok | aviso | falha
	Pontos  int    `json:"pontos"`
	Maximo  int    `json:"maximo"`
	Detalhe string `json:"detalhe"`
}

var (
	reTitle   = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	reMeta    = regexp.MustCompile(`(?is)<meta\b[^>]*>`)
	reLink    = regexp.MustCompile(`(?is)<link\b[^>]*>`)
	reImg     = regexp.MustCompile(`(?is)<img\b[^>]*>`)
	reA       = regexp.MustCompile(`(?is)<a\b[^>]*>`)
	reHeading = regexp.MustCompile(`(?is)<h([1-6])\b[^>]*>(.*?)</h[1-6]>`)
	reHTMLTag = regexp.MustCompile(`(?is)<html\b[^>]*>`)
	reScript  = regexp.MustCompile(`(?is)<script\b([^>]*)>(.*?)</script>`)
	reStyle   = regexp.MustCompile(`(?is)<style\b[^>]*>.*?</style>`)
	reTag     = regexp.MustCompile(`(?s)<[^>]+>`)
	reAttr    = regexp.MustCompile(`(?i)([a-zA-Z_:][-a-zA-Z0-9_:.]*)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'=<>` + "`" + `]+))`)
	reEspacos = regexp.MustCompile(`\s+`)
)

func atributos(tag string) map[string]string {
	out := map[string]string{}
	for _, m := range reAttr.FindAllStringSubmatch(tag, -1) {
		v := m[2]
		if v == "" {
			v = m[3]
		}
		if v == "" {
			v = m[4]
		}
		out[strings.ToLower(m[1])] = html.UnescapeString(strings.TrimSpace(v))
	}
	return out
}

func textoLimpo(s string) string {
	s = reTag.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	return strings.TrimSpace(reEspacos.ReplaceAllString(s, " "))
}

// AnalisarHTML examina o HTML localmente (sem rede) e pontua 0–100.
func AnalisarHTML(doc string) Analise {
	a := Analise{Headings: map[string]int{}, OpenGraph: map[string]string{}, H1: []string{}, Hreflang: []string{}}
	if m := reTitle.FindStringSubmatch(doc); m != nil {
		a.Title = textoLimpo(m[1])
	}
	a.TitleLen = utf8.RuneCountInString(a.Title)
	if m := reHTMLTag.FindString(doc); m != "" {
		a.Lang = atributos(m)["lang"]
	}
	for _, tag := range reMeta.FindAllString(doc, -1) {
		at := atributos(tag)
		nome := strings.ToLower(at["name"])
		prop := strings.ToLower(at["property"])
		switch {
		case nome == "description":
			a.Description = at["content"]
		case nome == "robots":
			a.MetaRobots = strings.ToLower(at["content"])
		case nome == "viewport":
			a.Viewport = at["content"]
		case at["charset"] != "":
			a.Charset = strings.ToLower(at["charset"])
		case strings.HasPrefix(prop, "og:"):
			a.OpenGraph[prop] = at["content"]
		}
		if strings.ToLower(at["http-equiv"]) == "content-type" && a.Charset == "" {
			if i := strings.Index(strings.ToLower(at["content"]), "charset="); i >= 0 {
				a.Charset = strings.TrimSpace(strings.ToLower(at["content"][i+8:]))
			}
		}
	}
	a.DescriptionLen = utf8.RuneCountInString(a.Description)
	for _, tag := range reLink.FindAllString(doc, -1) {
		at := atributos(tag)
		rel := strings.ToLower(at["rel"])
		if strings.Contains(rel, "canonical") {
			a.Canonical = at["href"]
		}
		if strings.Contains(rel, "alternate") && at["hreflang"] != "" {
			a.Hreflang = append(a.Hreflang, at["hreflang"])
		}
	}
	sort.Strings(a.Hreflang)
	for _, m := range reHeading.FindAllStringSubmatch(doc, -1) {
		nivel := "h" + m[1]
		a.Headings[nivel]++
		if nivel == "h1" {
			a.H1 = append(a.H1, textoLimpo(m[2]))
		}
	}
	for _, tag := range reImg.FindAllString(doc, -1) {
		a.Imagens++
		if strings.TrimSpace(atributos(tag)["alt"]) == "" {
			a.ImagensSemAlt++
		}
	}
	hostCanonico := ""
	if u, err := url.Parse(a.Canonical); err == nil {
		hostCanonico = u.Host
	}
	for _, tag := range reA.FindAllString(doc, -1) {
		at := atributos(tag)
		href := strings.TrimSpace(at["href"])
		if href == "" || strings.HasPrefix(href, "#") || strings.HasPrefix(strings.ToLower(href), "mailto:") || strings.HasPrefix(strings.ToLower(href), "tel:") || strings.HasPrefix(strings.ToLower(href), "javascript:") {
			continue
		}
		if strings.Contains(strings.ToLower(at["rel"]), "nofollow") {
			a.LinksNofollow++
		}
		u, err := url.Parse(href)
		if err == nil && u.Host != "" && u.Host != hostCanonico {
			a.LinksExternos++
		} else {
			a.LinksInternos++
		}
	}
	for _, m := range reScript.FindAllStringSubmatch(doc, -1) {
		if strings.Contains(strings.ToLower(atributos(m[1])["type"]), "ld+json") {
			a.JSONLD++
			var v any
			if json.Unmarshal([]byte(strings.TrimSpace(m[2])), &v) == nil {
				a.JSONLDValidos++
			}
		}
	}
	corpo := reScript.ReplaceAllString(doc, " ")
	corpo = reStyle.ReplaceAllString(corpo, " ")
	texto := textoLimpo(corpo)
	if texto != "" {
		a.Palavras = len(strings.Fields(texto))
	}
	a.Checagens = pontuar(a)
	for _, c := range a.Checagens {
		a.Score += c.Pontos
	}
	a.Classe = classeScore(a.Score)
	return a
}

func classeScore(s int) string {
	switch {
	case s >= 90:
		return "farol aceso — excelente"
	case s >= 75:
		return "navegação segura — bom"
	case s >= 55:
		return "neblina leve — regular"
	case s >= 35:
		return "recifes à vista — fraco"
	default:
		return "apagão no porto — crítico"
	}
}

func pontuar(a Analise) []Checagem {
	var cs []Checagem
	add := func(nome string, pontos, maximo int, detalhe string) {
		estado := "falha"
		if pontos == maximo {
			estado = "ok"
		} else if pontos > 0 {
			estado = "aviso"
		}
		cs = append(cs, Checagem{nome, estado, pontos, maximo, detalhe})
	}
	// title: 10 (presente 5 + comprimento 30–60: 5; 15–70: 2)
	p := 0
	if a.Title != "" {
		p = 5
		if a.TitleLen >= 30 && a.TitleLen <= 60 {
			p += 5
		} else if a.TitleLen >= 15 && a.TitleLen <= 70 {
			p += 2
		}
	}
	add("title", p, 10, detalheLen(a.Title, a.TitleLen, "30–60 caracteres"))
	// description: 10 (presente 5 + 70–160: 5; 40–200: 2)
	p = 0
	if a.Description != "" {
		p = 5
		if a.DescriptionLen >= 70 && a.DescriptionLen <= 160 {
			p += 5
		} else if a.DescriptionLen >= 40 && a.DescriptionLen <= 200 {
			p += 2
		}
	}
	add("meta description", p, 10, detalheLen(a.Description, a.DescriptionLen, "70–160 caracteres"))
	p = 0
	if a.Canonical != "" {
		p = 8
	}
	add("canonical", p, 8, ou(a.Canonical, "ausente"))
	p = 6
	det := ou(a.MetaRobots, "ausente (indexável por padrão)")
	if strings.Contains(a.MetaRobots, "noindex") {
		p = 0
		det += " — página fora do índice"
	} else if strings.Contains(a.MetaRobots, "nofollow") {
		p = 3
	}
	add("meta robots", p, 6, det)
	p = 0
	switch len(a.H1) {
	case 1:
		p = 10
	case 0:
		p = 0
	default:
		p = 4
	}
	add("h1 único", p, 10, itoa(len(a.H1))+" h1 encontrado(s)")
	p = 0
	if a.Headings["h2"] > 0 {
		p = 4
	}
	add("estrutura h2", p, 4, itoa(a.Headings["h2"])+" h2")
	p = 8
	if a.Imagens > 0 {
		p = 8 * (a.Imagens - a.ImagensSemAlt) / a.Imagens
	}
	add("alt nas imagens", p, 8, itoa(a.Imagens-a.ImagensSemAlt)+"/"+itoa(a.Imagens)+" com alt")
	p = 0
	if a.Lang != "" {
		p = 6
	}
	add("lang", p, 6, ou(a.Lang, "ausente"))
	p = 0
	if a.Charset != "" {
		p = 6
	}
	add("charset", p, 6, ou(a.Charset, "ausente"))
	p = 0
	if strings.Contains(strings.ToLower(a.Viewport), "width=device-width") {
		p = 6
	} else if a.Viewport != "" {
		p = 3
	}
	add("viewport", p, 6, ou(a.Viewport, "ausente"))
	og := 0
	for _, k := range []string{"og:title", "og:description", "og:image"} {
		if a.OpenGraph[k] != "" {
			og++
		}
	}
	add("open graph", og*8/3, 8, itoa(og)+"/3 tags (title, description, image)")
	p = 0
	if a.JSONLDValidos > 0 {
		p = 6
	} else if a.JSONLD > 0 {
		p = 2
	}
	add("json-ld", p, 6, itoa(a.JSONLDValidos)+"/"+itoa(a.JSONLD)+" bloco(s) válido(s)")
	p = 0
	if len(a.Hreflang) > 0 {
		p = 4
	}
	add("hreflang", p, 4, ou(strings.Join(a.Hreflang, ", "), "ausente"))
	p = 0
	if a.Palavras >= 150 {
		p = 4
	} else if a.Palavras >= 50 {
		p = 2
	}
	add("conteúdo", p, 4, itoa(a.Palavras)+" palavras")
	p = 0
	if a.LinksInternos >= 1 {
		p = 4
	}
	add("links internos", p, 4, itoa(a.LinksInternos)+" internos, "+itoa(a.LinksExternos)+" externos, "+itoa(a.LinksNofollow)+" nofollow")
	return cs
}

func detalheLen(v string, n int, ideal string) string {
	if v == "" {
		return "ausente (ideal: " + ideal + ")"
	}
	return itoa(n) + " caracteres (ideal: " + ideal + ")"
}
func ou(v, padrao string) string {
	if v == "" {
		return padrao
	}
	return v
}
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	b := []byte{}
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	if neg {
		return "-" + string(b)
	}
	return string(b)
}
