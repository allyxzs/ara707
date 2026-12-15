# Changelog

## 1.0.0 — 2026-12-15

- Lançamento do ARA 707 — SEO Técnico (Go, só biblioteca padrão).
- Analisador local de HTML com score determinístico 0–100 em 15
  checagens: title e comprimento, meta description e comprimento,
  canonical, meta robots (alerta de `noindex`), h1/headings, `alt` nas
  imagens, links internos/externos/`nofollow`, palavras, viewport,
  lang, charset, Open Graph, JSON-LD validado e hreflang.
- Parser de `robots.txt`: grupos user-agent, Allow/Disallow com
  coringa `*` e âncora `$`, regra de maior correspondência (empate:
  Allow), grupo específico sobre o `*`, `Crawl-delay` e `Sitemap:`.
- Parser de `sitemap.xml` (`urlset` e `sitemapindex`) com loc/lastmod.
- CLI `demo` (determinística, offline, sobre `exemplo/`), `analisar`,
  `robots`, `sitemap` (todos com `--json`), `serve`, `grafico`,
  `versao`/`--version` e `help`/`--help`.
- Farol web em `127.0.0.1:7070`: feixe girando sobre barcos-checagem
  clicáveis, diário de bordo e cais para analisar HTML/robots pela API
  JSON local (`/api/health`, `/api/demo`, `/api/analisar`, `/api/robots`).
- Gráfico SVG gerado pelo próprio código, determinístico byte a byte.
