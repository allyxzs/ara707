package main

// paginaFarol é o objeto-UI: um farol de porto à noite. O feixe gira
// varrendo embarcações (uma por grupo de checagens); clicar num barco
// ilumina o detalhe no diário de bordo. Abaixo, o cais: cole um HTML
// ou teste um robots.txt chamando a API local.
const paginaFarol = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 707 — SEO Técnico · farol do porto</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Georgia,'Times New Roman',serif;background:#081627;color:#f4ead8}
.ceu{background:linear-gradient(#06101f 0,#0b1d33 55%,#123a5c 78%,#0e2c47 100%);min-height:100vh;position:relative;overflow:hidden}
.estrela{position:absolute;width:2px;height:2px;background:#cfe3f2;border-radius:50%;opacity:.7}
.lua{position:absolute;top:34px;right:70px;width:52px;height:52px;border-radius:50%;background:#f7ecc8;box-shadow:0 0 34px #f7ecc866}
h1{position:absolute;top:22px;left:230px;margin:0;font-size:30px;letter-spacing:1px}
.sub{position:absolute;top:62px;left:232px;margin:0;font-style:italic;color:#b9d2e6}
.farol{position:absolute;left:56px;bottom:150px;width:110px;text-align:center;z-index:3}
.lampada{width:34px;height:34px;margin:0 auto;border-radius:50%;background:#ffd97a;box-shadow:0 0 46px 18px #ffd97a88;position:relative;z-index:2}
.teto{width:0;height:0;margin:0 auto;border-left:34px solid transparent;border-right:34px solid transparent;border-bottom:26px solid #c8433c}
.torre{width:74px;height:300px;margin:-4px auto 0;background:repeating-linear-gradient(#f4ead8 0 52px,#c8433c 52px 104px);clip-path:polygon(18% 0,82% 0,100% 100%,0 100%);border-radius:4px}
.rocha{height:26px;background:#22303d;border-radius:50% 50% 0 0;margin-top:-6px}
.score{font-family:ui-monospace,Menlo,monospace;font-size:30px;color:#ffd97a;margin-top:8px}
.feixe{position:absolute;left:104px;bottom:492px;width:980px;height:150px;transform-origin:0 50%;
 background:linear-gradient(90deg,#ffd97acc,#ffd97a22 70%,transparent);clip-path:polygon(0 44%,100% 0,100% 100%,0 56%);
 animation:varrer 9s ease-in-out infinite alternate;pointer-events:none;z-index:1}
@keyframes varrer{from{transform:rotate(-7deg)}to{transform:rotate(13deg)}}
.mar{position:absolute;left:0;right:0;bottom:0;height:150px;background:repeating-linear-gradient(#123a5c 0 14px,#0f3352 14px 28px);border-top:2px solid #7fb6d9}
.barco{position:absolute;z-index:2;background:none;border:none;color:#f4ead8;cursor:pointer;font-family:inherit;text-align:center;transition:transform .25s}
.barco:hover,.barco.aceso{transform:translateY(-7px)}
.barco .casco{font-size:15px;background:#5a3d24;border:2px solid #2e1f12;border-radius:0 0 42px 42px;padding:7px 16px 10px;min-width:128px}
.barco .vela{display:block;font-size:26px;line-height:1}
.barco .luz{color:#5fc98a}.barco .luz.aviso{color:#ffd97a}.barco .luz.falha{color:#e2574c}
.diario{position:absolute;right:26px;top:118px;width:330px;background:#f4ead8;color:#2b2118;border-radius:3px;padding:16px 18px;
 box-shadow:0 10px 30px #0009;transform:rotate(1.2deg);z-index:4;
 background-image:repeating-linear-gradient(transparent 0 25px,#d8c9a8 25px 26px)}
.diario h2{margin:0 0 6px;font-size:18px;border-bottom:2px solid #c8433c}
.diario p,.diario li{font-size:14px;line-height:26px;margin:0}
.diario ul{margin:0;padding-left:18px}
.cais{position:relative;z-index:5;margin:560px auto 0;max-width:980px;padding:0 20px 46px}
.cais h2{color:#ffd97a}
textarea,input{width:100%;background:#0b1d33;color:#f4ead8;border:1px solid #7fb6d9;border-radius:4px;padding:10px;font-family:ui-monospace,Menlo,monospace;font-size:13px}
button.acao{background:#c8433c;color:#fff;border:none;border-radius:4px;padding:10px 20px;font-family:inherit;font-size:16px;cursor:pointer;margin:10px 8px 0 0}
pre{background:#06101f;border:1px solid #1d3d5c;border-radius:4px;padding:14px;overflow:auto;font-size:13px;white-space:pre-wrap}
.duas{display:grid;grid-template-columns:1fr 1fr;gap:22px}@media(max-width:760px){.duas{grid-template-columns:1fr}.diario{position:static;width:auto;margin:150px 16px 0;transform:none}h1,.sub{left:190px}.cais{margin-top:40px}}
</style></head><body>
<div class="ceu" id="ceu">
<div class="lua"></div>
<h1>ARA 707 · SEO Técnico</h1>
<p class="sub">o farol varre o porto — cada barco é um grupo de checagens da página</p>
<div class="feixe"></div>
<div class="farol"><div class="teto"></div><div class="lampada"></div><div class="torre"></div><div class="rocha"></div>
<div class="score" id="score">…</div><div id="classe">acendendo…</div></div>
<div id="barcos"></div>
<aside class="diario"><h2>Diário de bordo</h2><div id="diario"><p>Carregando a ronda da demo…</p></div></aside>
<div class="mar"></div>
<section class="cais">
<h2>No cais: analise a sua página</h2>
<div class="duas">
<div><label>HTML da página<textarea id="html" rows="9" placeholder="&lt;html lang=&quot;pt-BR&quot;&gt;…"></textarea></label>
<button class="acao" id="btn-html">Varrer com o feixe</button></div>
<div><label>robots.txt<textarea id="robots" rows="6">User-agent: *
Disallow: /admin/</textarea></label>
<label>URL ou caminho<input id="url" value="/admin/painel"></label>
<button class="acao" id="btn-robots">Testar a rota</button></div>
</div>
<pre id="saida">A demo acima vem de GET /api/demo. Tudo roda em 127.0.0.1 — nada sai da máquina.</pre>
</section></div>
<script>
const ceu=document.getElementById('ceu');
for(let i=0;i<70;i++){const e=document.createElement('span');e.className='estrela';
 e.style.left=(Math.random()*100)+'%';e.style.top=(Math.random()*42)+'%';ceu.appendChild(e);}
const grupos=[['Title & descrição',['title','meta description']],['Índice & canonical',['canonical','meta robots','hreflang']],
 ['Estrutura',['h1 único','estrutura h2','conteúdo']],['Imagens & links',['alt nas imagens','links internos']],
 ['Base técnica',['lang','charset','viewport']],['Compartilhar',['open graph','json-ld']]];
const pos=[[24,300],[40,382],[56,296],[68,386],[36,470],[58,472]];
let dados=null;
function mostrarGrupo(i){
 document.querySelectorAll('.barco').forEach((b,j)=>b.classList.toggle('aceso',j===i));
 const [nome,nomes]=grupos[i];
 const itens=dados.pagina.checagens.filter(c=>nomes.includes(c.nome));
 document.getElementById('diario').innerHTML='<p><b>'+nome+'</b></p><ul>'+
  itens.map(c=>'<li>['+c.estado+'] '+c.nome+': '+c.pontos+'/'+c.maximo+' — '+c.detalhe+'</li>').join('')+'</ul>'+
  '<p>title ('+dados.pagina.title_len+'): '+dados.pagina.title+'</p>'+
  '<p>links: '+dados.pagina.links_internos+' internos, '+dados.pagina.links_externos+' externos, '+dados.pagina.links_nofollow+' nofollow · '+dados.pagina.palavras+' palavras</p>'+
  '<p>sitemap: '+dados.sitemap.total+' URLs · robots: '+dados.robots.grupos.length+' grupos</p>';
}
fetch('/api/demo').then(r=>r.json()).then(d=>{dados=d;
 document.getElementById('score').textContent=d.pagina.score+'/100';
 document.getElementById('classe').textContent=d.pagina.classe;
 const caixa=document.getElementById('barcos');
 grupos.forEach(([nome,nomes],i)=>{
  const itens=d.pagina.checagens.filter(c=>nomes.includes(c.nome));
  const pior=itens.some(c=>c.estado==='falha')?'falha':itens.some(c=>c.estado==='aviso')?'aviso':'ok';
  const pts=itens.reduce((s,c)=>s+c.pontos,0),max=itens.reduce((s,c)=>s+c.maximo,0);
  const b=document.createElement('button');b.className='barco';
  b.style.left=pos[i][0]+'%';b.style.bottom=(560-pos[i][1])+'px';
  b.innerHTML='<span class="vela">⛵</span><span class="casco"><span class="luz '+pior+'">●</span> '+nome+'<br>'+pts+'/'+max+'</span>';
  b.onclick=()=>mostrarGrupo(i);caixa.appendChild(b);});
 mostrarGrupo(0);
}).catch(e=>{document.getElementById('diario').textContent='Erro ao carregar /api/demo: '+e;});
const saida=document.getElementById('saida');
document.getElementById('btn-html').onclick=async()=>{
 const r=await fetch('/api/analisar',{method:'POST',headers:{'Content-Type':'application/json'},
  body:JSON.stringify({html:document.getElementById('html').value})});
 const d=await r.json();
 saida.textContent=r.ok?('score '+d.score+'/100 — '+d.classe+'\n'+d.checagens.map(c=>'['+c.estado+'] '+c.nome+' '+c.pontos+'/'+c.maximo+' — '+c.detalhe).join('\n')):('erro: '+d.erro);};
document.getElementById('btn-robots').onclick=async()=>{
 const r=await fetch('/api/robots',{method:'POST',headers:{'Content-Type':'application/json'},
  body:JSON.stringify({robots:document.getElementById('robots').value,url:document.getElementById('url').value,agente:'*'})});
 const d=await r.json();
 saida.textContent=r.ok?(d.caminho+': '+(d.permitido?'permitido':'BLOQUEADO')+' (regra: '+d.regra+')'):('erro: '+d.erro);};
</script></body></html>
`
