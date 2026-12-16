package main

import "strings"

// Página do ARA 168: azul profundo, vidro fosco e neon azul. O herói é a
// árvore de causas dos 5 porquês (tronco luminoso com elos em vidro);
// ao lado, Ishikawa 6M clicável, quadrantes impacto × esforço e o plano.
// Interação guiada: responder um "porquê" de cada vez até a causa-raiz.

func paginaHTML() string {
	return strings.Replace(paginaModelo, "__EXEMPLO_JSON__", string(problemaExemplo), 1)
}

const paginaModelo = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 168 — Resolução de Problemas</title>
<style>
:root{--fundo:#030d24;--vidro:rgba(56,130,246,.10);--vidro2:rgba(125,211,252,.14);
--borda:rgba(125,211,252,.28);--texto:#e0f2fe;--suave:#93c5fd;--neon:#38bdf8;--azul:#2563eb}
*{box-sizing:border-box}body{margin:0;font-family:Verdana,Geneva,sans-serif;color:var(--texto);
background:radial-gradient(900px 500px at 12% -10%,#0b3b8f 0,transparent 60%),
radial-gradient(800px 520px at 105% 8%,#07306e 0,transparent 55%),
linear-gradient(160deg,#030d24,#061a42 55%,#04122e);min-height:100vh}
header{max-width:1240px;margin:0 auto;padding:28px 22px 6px;display:flex;flex-wrap:wrap;gap:16px;align-items:center;justify-content:space-between}
.marca{display:flex;gap:14px;align-items:center}
.logo{width:56px;height:56px;border-radius:16px;background:linear-gradient(145deg,#0ea5e9,#1d4ed8);
display:grid;place-items:center;font-weight:bold;font-size:20px;box-shadow:0 0 28px rgba(56,189,248,.55)}
h1{margin:0;font-size:26px;letter-spacing:.3px}h1 span{color:var(--neon)}
.slogan{margin:3px 0 0;color:var(--suave);font-size:13px}
nav{display:flex;gap:8px;flex-wrap:wrap}
nav a{color:var(--texto);text-decoration:none;font-size:12.5px;padding:8px 14px;border-radius:999px;
background:var(--vidro);border:1px solid var(--borda);backdrop-filter:blur(8px)}
nav a:hover{background:var(--vidro2);box-shadow:0 0 14px rgba(56,189,248,.45)}
main{max-width:1240px;margin:0 auto;padding:16px 22px 40px;display:grid;grid-template-columns:1.15fr .85fr;gap:18px}
@media(max-width:900px){main{grid-template-columns:1fr}}
.cartao{background:var(--vidro);border:1px solid var(--borda);border-radius:22px;padding:20px;
backdrop-filter:blur(12px);box-shadow:0 18px 40px rgba(0,0,0,.35)}
.cartao h2{margin:0 0 4px;font-size:16px;letter-spacing:.4px}
.cartao .sub{color:var(--suave);font-size:12.5px;margin:0 0 14px}
.problema{font-size:19px;line-height:1.45;margin:6px 0 18px}
.problema b{color:var(--neon)}
/* Árvore de causas: tronco luminoso + elos de vidro alternados */
.arvore{position:relative;padding-left:8px}
.arvore:before{content:"";position:absolute;left:31px;top:14px;bottom:14px;width:4px;border-radius:4px;
background:linear-gradient(#38bdf8,#2563eb,#38bdf8);box-shadow:0 0 16px rgba(56,189,248,.8)}
.elo{display:flex;gap:16px;margin:0 0 14px;position:relative}
.elo .no{flex:0 0 50px;width:50px;height:50px;border-radius:50%;display:grid;place-items:center;font-weight:bold;
background:radial-gradient(circle at 32% 28%,#7dd3fc,#1d4ed8 70%);border:2px solid #bae6fd;
box-shadow:0 0 18px rgba(56,189,248,.65);z-index:1}
.elo .folha{flex:1;background:rgba(8,47,102,.55);border:1px solid var(--borda);border-radius:16px;padding:12px 15px}
.elo:nth-child(even) .folha{margin-left:34px}
.elo .perg{color:var(--neon);font-size:11px;letter-spacing:1.6px;text-transform:uppercase}
.elo .resp{font-size:15px;line-height:1.45;margin-top:3px}
.elo.raiz .folha{background:linear-gradient(135deg,rgba(14,165,233,.35),rgba(37,99,235,.35));
border-color:#38bdf8;box-shadow:0 0 24px rgba(56,189,248,.5)}
.elo.raiz .no{background:radial-gradient(circle at 32% 28%,#e0f2fe,#0284c7 72%)}
.selo{display:inline-block;margin-top:7px;font-size:10.5px;letter-spacing:1.4px;padding:3px 10px;border-radius:999px;
background:#0284c7;color:#f0f9ff}
.numeros{display:grid;grid-template-columns:repeat(3,1fr);gap:12px}
.numero{background:rgba(8,47,102,.5);border:1px solid var(--borda);border-radius:18px;padding:14px;text-align:center}
.numero .v{font-size:38px;font-weight:bold;background:linear-gradient(#e0f2fe,#38bdf8);
-webkit-background-clip:text;background-clip:text;color:transparent}
.numero .r{color:var(--suave);font-size:11px;letter-spacing:1px;text-transform:uppercase;margin-top:2px}
.pilulas{display:flex;flex-wrap:wrap;gap:8px;margin-bottom:12px}
.pilulas button{cursor:pointer;color:var(--texto);font:inherit;font-size:12.5px;padding:8px 13px;border-radius:999px;
background:var(--vidro);border:1px solid var(--borda)}
.pilulas button.ativa{background:linear-gradient(135deg,#0ea5e9,#2563eb);border-color:#7dd3fc;
box-shadow:0 0 16px rgba(56,189,248,.55)}
.causas{margin:0;padding-left:18px;line-height:1.7;font-size:14px}
.espinha{height:5px;border-radius:5px;margin:14px 0 4px;
background:linear-gradient(90deg,#38bdf8,#2563eb);box-shadow:0 0 14px rgba(56,189,248,.7)}
table{width:100%;border-collapse:collapse;font-size:13px}
td,th{padding:8px 6px;border-bottom:1px solid rgba(125,211,252,.16);text-align:left;vertical-align:top}
th{color:var(--neon);font-size:11px;letter-spacing:1px;text-transform:uppercase}
.q{display:inline-block;padding:2px 9px;border-radius:999px;font-size:11px;background:rgba(56,189,248,.18);border:1px solid var(--borda)}
.q.agora{background:#0284c7}.q.evitar{background:rgba(244,63,94,.25);border-color:rgba(251,113,133,.5)}
.passos{margin:0;padding-left:20px;line-height:1.75;font-size:14px}
.avisos{color:#fde68a;font-size:13px;line-height:1.6}
label{display:block;font-size:12px;color:var(--suave);letter-spacing:.6px;margin:12px 0 5px;text-transform:uppercase}
input,textarea{width:100%;font:inherit;font-size:14px;color:var(--texto);background:rgba(3,20,50,.65);
border:1px solid var(--borda);border-radius:13px;padding:11px 13px}
textarea{font-family:ui-monospace,Menlo,monospace;font-size:12px;min-height:150px}
button.acao{cursor:pointer;font:inherit;font-weight:bold;color:#f0f9ff;border:0;border-radius:999px;
padding:11px 20px;margin-top:14px;background:linear-gradient(135deg,#0ea5e9,#2563eb);
box-shadow:0 0 20px rgba(56,189,248,.5)}
.progresso{height:8px;border-radius:8px;background:rgba(125,211,252,.15);overflow:hidden;margin:10px 0}
.progresso i{display:block;height:100%;width:0;background:linear-gradient(90deg,#38bdf8,#2563eb);transition:width .35s}
.erro{color:#fda4af;font-size:13.5px;min-height:18px}
footer{max-width:1240px;margin:0 auto;padding:0 22px 30px;color:var(--suave);font-size:12.5px}
.larga{grid-column:1/-1}
</style>
</head>
<body>
<header>
  <div class="marca"><div class="logo">168</div>
    <div><h1>ARA 168 · <span>Resolução de Problemas</span></h1>
    <p class="slogan">Do sintoma à causa-raiz — 5 porquês, Ishikawa 6M e plano priorizado, só nesta máquina.</p></div>
  </div>
  <nav><a href="#arvore">Árvore de causas</a><a href="#ishikawa">Ishikawa 6M</a>
  <a href="#ranking">Priorização</a><a href="#plano">Plano de ação</a><a href="#guiado">Modo guiado</a></nav>
</header>
<main>
  <section class="cartao" id="arvore">
    <h2 id="titulo">Carregando…</h2>
    <p class="sub">Árvore de causas · cada elo responde “por quê?” ao anterior</p>
    <p class="problema" id="problema"></p>
    <div class="arvore" id="cadeia"></div>
  </section>
  <div style="display:grid;gap:18px;align-content:start">
    <section class="cartao"><h2>Raio-X da análise</h2><p class="sub">Números grandes, método transparente</p>
      <div class="numeros">
        <div class="numero"><div class="v" id="nMaturidade">–</div><div class="r">maturidade /100</div></div>
        <div class="numero"><div class="v" id="nCausas">–</div><div class="r">causas no 6M</div></div>
        <div class="numero"><div class="v" id="nCobertura">–</div><div class="r">cobertura 6M</div></div>
      </div>
      <p class="avisos" id="avisos"></p>
    </section>
    <section class="cartao" id="ishikawa"><h2>Ishikawa simplificado · 6M</h2>
      <p class="sub">Clique numa categoria para ver as causas dela (dominante: <b id="dominante">–</b>)</p>
      <div class="pilulas" id="categorias"></div>
      <ul class="causas" id="causas"></ul>
      <div class="espinha"></div>
      <p class="sub" style="margin:6px 0 0">espinha do peixe → cabeça: o problema</p>
    </section>
  </div>
  <section class="cartao" id="ranking"><h2>Priorização impacto × esforço</h2>
    <p class="sub">Pontuação = impacto×2 − esforço · quadrantes: fazer agora / planejar / quando sobrar tempo / evitar</p>
    <table><thead><tr><th>#</th><th>Ação</th><th>Imp×Esf</th><th>Pontos</th><th>Quadrante</th></tr></thead>
    <tbody id="linhas"></tbody></table>
  </section>
  <section class="cartao" id="plano"><h2>Plano de ação · próximos passos</h2>
    <p class="sub">Vencidas primeiro; depois o topo do ranking, sempre com dono e prazo</p>
    <ol class="passos" id="passos"></ol>
  </section>
  <section class="cartao larga" id="guiado"><h2>Modo guiado · os 5 porquês, um de cada vez</h2>
    <p class="sub">Descreva o problema e responda “por quê?” cinco vezes. Ao final, a análise roda com o Ishikawa e as ações do JSON abaixo (edite-os se quiser).</p>
    <label for="gProblema">O problema (sintoma observado)</label>
    <input id="gProblema" placeholder="Ex.: pedidos chegam atrasados">
    <div class="progresso"><i id="barra"></i></div>
    <p class="sub" id="gPergunta">Por quê nº 1 — por que o problema acontece?</p>
    <input id="gResposta" placeholder="Porque…">
    <button class="acao" id="gAvancar">Guardar e perguntar de novo</button>
    <p class="erro" id="gErro"></p>
    <label for="json">Problema completo em JSON (POST /api/analisar)</label>
    <textarea id="json" spellcheck="false">__EXEMPLO_JSON__</textarea>
    <button class="acao" id="analisar">Analisar este JSON</button>
    <p class="erro" id="erro"></p>
  </section>
</main>
<footer>ARA 168 roda só em 127.0.0.1:1680 — sem rede externa, sem CDN, sem telemetria. API: GET /api/health · GET /api/demo · POST /api/analisar.</footer>
<script>
const $=id=>document.getElementById(id);
let analise=null, categoriaAtiva=0;
function esc(s){return String(s).replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]))}
function render(a){
  analise=a;
  $("titulo").textContent=a.titulo;
  $("problema").innerHTML="<b>Problema:</b> "+esc(a.problema);
  $("cadeia").innerHTML=a.cadeia_5_porques.map(e=>
    '<div class="elo'+(e.causa_raiz?" raiz":"")+'"><div class="no">'+e.nivel+'</div><div class="folha">'+
    '<div class="perg">'+esc(e.pergunta)+'</div><div class="resp">'+esc(e.resposta)+'</div>'+
    (e.causa_raiz?'<span class="selo">CAUSA-RAIZ · profundidade '+a.profundidade+" ("+esc(a.status_profundidade)+")</span>":"")+
    "</div></div>").join("");
  $("nMaturidade").textContent=a.indice_maturidade;
  $("nCausas").textContent=a.total_causas_ishikawa;
  $("nCobertura").textContent=a.cobertura_6m_pct+"%";
  $("dominante").textContent=a.categoria_dominante;
  $("avisos").innerHTML=(a.avisos||[]).map(x=>"⚠ "+esc(x)).join("<br>");
  $("categorias").innerHTML=a.ishikawa_6m.map((c,i)=>
    '<button data-i="'+i+'" class="'+(i===categoriaAtiva?"ativa":"")+'">'+esc(c.rotulo)+" · "+c.total+"</button>").join("");
  document.querySelectorAll("#categorias button").forEach(b=>b.onclick=()=>{categoriaAtiva=+b.dataset.i;render(analise)});
  const cat=a.ishikawa_6m[categoriaAtiva];
  $("causas").innerHTML=cat.causas.length?cat.causas.map(c=>"<li>"+esc(c)+"</li>").join("")
    :"<li><i>nenhuma causa levantada nesta categoria — vale investigar</i></li>";
  $("linhas").innerHTML=a.ranking_acoes.map(x=>{
    const cls=x.quadrante==="fazer agora"?"q agora":x.quadrante==="evitar"?"q evitar":"q";
    return "<tr><td>"+x.posicao+"</td><td><b>"+esc(x.acao)+"</b><br><small>"+esc(x.responsavel)+" · até "+esc(x.prazo)+" ("+esc(x.situacao_prazo)+")</small></td>"+
    "<td>"+x.impacto+"×"+x.esforco+"</td><td><b>"+(x.pontuacao>0?"+":"")+x.pontuacao+'</b></td><td><span class="'+cls+'">'+esc(x.quadrante)+"</span></td></tr>"}).join("");
  $("passos").innerHTML=a.proximos_passos.map(p=>"<li>"+esc(p)+"</li>").join("");
}
async function analisarTexto(texto){
  const r=await fetch("/api/analisar",{method:"POST",headers:{"Content-Type":"application/json"},body:texto});
  const dados=await r.json();
  if(!r.ok)throw new Error(dados.erro||("HTTP "+r.status));
  categoriaAtiva=0;render(dados);
  document.getElementById("arvore").scrollIntoView({behavior:"smooth"});
}
$("analisar").onclick=async()=>{$("erro").textContent="";
  try{await analisarTexto($("json").value)}catch(e){$("erro").textContent="Erro: "+e.message}};
// Modo guiado: 5 respostas em sequência alimentam o JSON e disparam a análise.
let respostas=[];
$("gAvancar").onclick=async()=>{
  $("gErro").textContent="";
  const problema=$("gProblema").value.trim(), resp=$("gResposta").value.trim();
  if(!problema){$("gErro").textContent="Descreva o problema primeiro.";return}
  if(!resp){$("gErro").textContent="Responda o porquê nº "+(respostas.length+1)+" antes de avançar.";return}
  respostas.push(resp);$("gResposta").value="";
  $("barra").style.width=(respostas.length*20)+"%";
  if(respostas.length<5){
    $("gPergunta").textContent="Por quê nº "+(respostas.length+1)+" — e por que isso acontece?";
    $("gResposta").focus();return;
  }
  try{
    const obj=JSON.parse($("json").value);
    obj.problema=problema;obj.porques=respostas;
    if(!obj.titulo||obj.titulo==="Pedidos chegando atrasados")obj.titulo="Meu problema";
    $("json").value=JSON.stringify(obj,null,2);
    respostas=[];$("barra").style.width="0";
    $("gPergunta").textContent="Cadeia completa — análise atualizada acima. Quer refazer? Comece pelo porquê nº 1.";
    await analisarTexto($("json").value);
  }catch(e){$("gErro").textContent="Erro: "+e.message;respostas=[];$("barra").style.width="0"}
};
fetch("/api/demo").then(r=>r.json()).then(render)
  .catch(e=>{$("titulo").textContent="Falha ao carregar a demo: "+e.message});
</script>
</body>
</html>
`
