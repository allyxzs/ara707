package main

import (
	"net/url"
	"strings"
)

// RegraRobots é uma linha Allow/Disallow.
type RegraRobots struct {
	Tipo   string `json:"tipo"` // allow | disallow
	Padrao string `json:"padrao"`
}

// GrupoRobots reúne regras de um ou mais user-agents.
type GrupoRobots struct {
	Agentes    []string      `json:"agentes"`
	Regras     []RegraRobots `json:"regras"`
	CrawlDelay string        `json:"crawl_delay,omitempty"`
}

// Robots é o robots.txt interpretado.
type Robots struct {
	Grupos   []GrupoRobots `json:"grupos"`
	Sitemaps []string      `json:"sitemaps"`
}

// VereditoRobots responde se uma URL pode ser rastreada.
type VereditoRobots struct {
	URL       string `json:"url"`
	Caminho   string `json:"caminho"`
	Agente    string `json:"agente"`
	Permitido bool   `json:"permitido"`
	Regra     string `json:"regra"` // regra vencedora ou "nenhuma regra casou"
}

// ParseRobots interpreta grupos user-agent, allow/disallow, crawl-delay
// e linhas Sitemap:. Comentários (#) e linhas inválidas são ignorados.
func ParseRobots(texto string) Robots {
	r := Robots{Grupos: []GrupoRobots{}, Sitemaps: []string{}}
	var atual *GrupoRobots
	temRegra := false
	fechar := func() {
		if atual != nil && len(atual.Agentes) > 0 {
			r.Grupos = append(r.Grupos, *atual)
		}
		atual = nil
		temRegra = false
	}
	for _, linha := range strings.Split(texto, "\n") {
		if i := strings.Index(linha, "#"); i >= 0 {
			linha = linha[:i]
		}
		linha = strings.TrimSpace(linha)
		if linha == "" {
			continue
		}
		i := strings.Index(linha, ":")
		if i < 0 {
			continue
		}
		campo := strings.ToLower(strings.TrimSpace(linha[:i]))
		valor := strings.TrimSpace(linha[i+1:])
		switch campo {
		case "user-agent":
			if atual == nil || temRegra {
				fechar()
				atual = &GrupoRobots{Agentes: []string{}, Regras: []RegraRobots{}}
			}
			atual.Agentes = append(atual.Agentes, valor)
		case "allow", "disallow":
			if atual != nil && valor != "" {
				atual.Regras = append(atual.Regras, RegraRobots{campo, valor})
				temRegra = true
			}
		case "crawl-delay":
			if atual != nil {
				atual.CrawlDelay = valor
				temRegra = true
			}
		case "sitemap":
			if valor != "" {
				r.Sitemaps = append(r.Sitemaps, valor)
			}
		}
	}
	fechar()
	return r
}

// casaPadrao aplica o casamento do robots.txt: prefixo, * coringa e
// $ ancora o fim. Devolve o comprimento do padrão se casar, senão -1.
func casaPadrao(padrao, caminho string) int {
	ancora := strings.HasSuffix(padrao, "$")
	p := strings.TrimSuffix(padrao, "$")
	partes := strings.Split(p, "*")
	pos := 0
	for i, parte := range partes {
		if parte == "" {
			continue
		}
		if i == 0 {
			if !strings.HasPrefix(caminho, parte) {
				return -1
			}
			pos = len(parte)
			continue
		}
		j := strings.Index(caminho[pos:], parte)
		if j < 0 {
			return -1
		}
		pos += j + len(parte)
	}
	if ancora && pos != len(caminho) {
		return -1
	}
	return len(padrao)
}

// Permitido decide pela regra de maior correspondência (a mais longa);
// em empate, Allow vence — como fazem os buscadores.
func (r Robots) Permitido(agente, endereco string) VereditoRobots {
	caminho := endereco
	if u, err := url.Parse(endereco); err == nil && u.Host != "" {
		caminho = u.Path
		if u.RawQuery != "" {
			caminho += "?" + u.RawQuery
		}
	}
	if caminho == "" {
		caminho = "/"
	}
	if !strings.HasPrefix(caminho, "/") {
		caminho = "/" + caminho
	}
	if agente == "" {
		agente = "*"
	}
	// Grupo específico do agente vence o grupo "*".
	var grupos []GrupoRobots
	for _, g := range r.Grupos {
		for _, ag := range g.Agentes {
			if strings.EqualFold(ag, agente) {
				grupos = append(grupos, g)
			}
		}
	}
	if len(grupos) == 0 {
		for _, g := range r.Grupos {
			for _, ag := range g.Agentes {
				if ag == "*" {
					grupos = append(grupos, g)
				}
			}
		}
	}
	v := VereditoRobots{URL: endereco, Caminho: caminho, Agente: agente, Permitido: true, Regra: "nenhuma regra casou"}
	melhor := -1
	for _, g := range grupos {
		for _, regra := range g.Regras {
			n := casaPadrao(regra.Padrao, caminho)
			if n < 0 {
				continue
			}
			if n > melhor || (n == melhor && regra.Tipo == "allow") {
				melhor = n
				v.Permitido = regra.Tipo == "allow"
				v.Regra = regra.Tipo + ": " + regra.Padrao
			}
		}
	}
	return v
}
