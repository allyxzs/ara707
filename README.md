# ARA 707 — SEO Técnico

![Demonstração do ARA 707: farol varrendo barcos-checagem](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo do ARA 707: farol de porto com feixe de luz">

> **O farol varre o porto: saúde técnica da página para buscadores, 100% local.**

O ARA 707 examina o HTML da sua página, o `robots.txt` e o `sitemap.xml`
direto na sua máquina — sem enviar nada para a nuvem, sem buscar URL
nenhuma, sem dependências (só a biblioteca padrão do Go). É uma
ferramenta determinística: o mesmo arquivo sempre rende o mesmo score.

## O que ele faz

- **Analisador de HTML** com score 0–100 em 15 checagens pontuadas:
  `title` e comprimento (ideal 30–60), meta description (ideal 70–160),
  canonical, meta robots (com alerta de `noindex`), h1 único, estrutura
  de headings, `alt` nas imagens, `lang`, charset, viewport, Open Graph
  (title/description/image), JSON-LD (com validação do JSON), hreflang,
  contagem de palavras e links internos/externos/`nofollow`.
- **Parser de `robots.txt`**: grupos por user-agent, regras
  Allow/Disallow com coringa `*` e âncora `$`, decisão pela regra de
  maior correspondência (empate: Allow vence, como nos buscadores),
  grupo específico substituindo o `*`, `Crawl-delay` e linhas `Sitemap:`.
- **Parser de `sitemap.xml`**: `urlset` e `sitemapindex`, com `loc`,
  `lastmod`, `changefreq` e `priority` de cada entrada.
- **Farol web local** em `127.0.0.1:7070`: o feixe gira varrendo
  barcos-checagem; clicar num barco mostra o detalhe no diário de bordo.
  No cais, você cola um HTML ou testa um `robots.txt` contra uma URL.

## Exemplo real (demo)

`./bin/ara707 demo` analisa a página fictícia de `exemplo/` (Farol &
Maré, passeios de barco) e imprime valores conferidos:

```text
score: 97/100 — farol aceso — excelente
title (56): Farol & Maré — passeios de barco em Santos ao pôr do sol
description (139): Passeios de barco em Santos com saída do porto, roteiro pelo canal, pôr do sol no farol e reserva simples para grupos de até vinte pessoas.
canonical: https://farolmare.example.br/passeios
meta robots: index, follow · lang: pt-BR · charset: utf-8 · viewport: width=device-width, initial-scale=1
h1: 1 · h2: 2 · h3: 1 · palavras: 234
imagens: 3 (1 sem alt) · links: 4 internos, 2 externos, 1 nofollow
open graph: 3/3 · json-ld válido: 1/1 · hreflang: en, pt-BR
```

A única perda são 3 pontos do `alt`: 2 de 3 imagens têm texto
alternativo (5/8 nessa checagem). O `robots.txt` de exemplo tem
2 grupos e bloqueia `/admin/painel` e `/carrinho`, mas libera
`/admin/publico` (Allow mais longo) e `/busca/ajuda` para o Googlebot.
O `sitemap.xml` lista 5 URLs, todas com `lastmod`.

![Print do farol do ARA 707 com os dados da demo](assets/print.png)

![Gráfico das checagens gerado pelo próprio código](assets/grafico.svg)

## Como rodar (CLI)

Requer Go 1.22+. O lançador compila na primeira chamada:

```sh
./bin/ara707 demo                              # ronda determinística com exemplo/
./bin/ara707 analisar exemplo/pagina.html      # score e checagens de um HTML
./bin/ara707 analisar minha-pagina.html --json # idem, em JSON
./bin/ara707 robots exemplo/robots.txt         # grupos, regras e sitemaps
./bin/ara707 robots exemplo/robots.txt /admin/painel
# /admin/painel: BLOQUEADO para * (regra vencedora: disallow: /admin/)
./bin/ara707 robots exemplo/robots.txt /busca/ajuda Googlebot
# /busca/ajuda: permitido para Googlebot (regra vencedora: allow: /busca/ajuda)
./bin/ara707 sitemap exemplo/sitemap.xml       # loc/lastmod de cada URL
./bin/ara707 grafico assets/grafico.svg        # SVG das checagens da demo
./bin/ara707 serve                             # farol web (porta opcional)
./bin/ara707 --version
./bin/ara707 --help
```

## Interface web

```sh
./bin/ara707 serve        # http://127.0.0.1:7070 (só localhost)
```

A página é um farol de porto à noite: o feixe varre seis
barcos-checagem (title & descrição, índice & canonical, estrutura,
imagens & links, base técnica, compartilhar) com os pontos reais da
demo; clicar num barco abre o detalhe no diário de bordo. Abaixo, no
cais, dá para colar o HTML de uma página e varrer com o feixe, ou
testar um `robots.txt` contra um caminho — tudo chamando a API local.

## API JSON

| Rota | Método | O que faz |
| --- | --- | --- |
| `/` | GET | interface do farol (HTML inline, sem CDN) |
| `/api/health` | GET | `{"ok":true,"agente":"ara707",...}` |
| `/api/demo` | GET | relatório completo da demo (página + robots + vereditos + sitemap) |
| `/api/analisar` | POST | corpo `{"html":"..."}` → análise com score e checagens |
| `/api/robots` | POST | corpo `{"robots":"...","url":"/caminho","agente":"*"}` → veredito |

Erros respondem JSON com `400` (corpo inválido), `404` (rota
inexistente) e `405` (método errado); o corpo é limitado a 2 MiB e as
respostas levam `Cache-Control: no-store`.

## Testes

```sh
make test    # go vet + go test ./... -count=1
make check   # testes + grafico + diff byte a byte + demo
make demo
make assets  # regenera print.png/demo.gif (Python + PIL)
```

Os testes cobrem o núcleo (HTML do exemplo, página ruim com `noindex`,
JSON-LD inválido, links do mesmo host, robots com coringa/âncora e
grupo específico, sitemap `urlset`/`sitemapindex`/XML quebrado), a CLI
sobre `exemplo/` e o servidor (health, demo, analisar, robots e os
erros 400/404/405).

## Privacidade

Tudo roda na sua máquina: nenhum arquivo é enviado, nenhuma URL é
buscada e o servidor escuta só em `127.0.0.1`. Os exemplos de
`exemplo/` são fictícios. Sem IA, sem nuvem, sem telemetria — só
regras técnicas determinísticas que você pode auditar no código.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
