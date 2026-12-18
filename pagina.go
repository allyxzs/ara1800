package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1800 — Urban Bus Route Planner</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#fbbf2433,transparent),radial-gradient(820px 520px at 112% 112%,#f973162b,transparent),#070b14;color:#eef4fb}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#dbe7f3;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#fbbf24,#f97316);color:#0a0e16}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px;line-height:1.08}.sub{color:#a9bccd;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35);min-width:0}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px;margin-top:18px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px;min-width:0}
.kpi b{font-size:32px;display:block;overflow-wrap:anywhere}.kpi span{color:#a9bccd;font-size:13px;text-transform:uppercase;letter-spacing:.08em}
.row{display:flex;flex-wrap:wrap;gap:10px;align-items:center;justify-content:space-between;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #fbbf24}
.row.warn{border-left-color:#f87171}.row.best{border-left-color:#f97316;background:rgba(255,255,255,.1)}
textarea{width:100%;min-height:150px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#050a12;color:#eef4fb;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#fbbf24,#f97316);color:#0a0e16;cursor:pointer;margin-top:12px}
.note{color:#93a7ba;font-size:14px;line-height:1.55;margin-top:18px}
.big{font-size:clamp(44px,7vw,72px);font-weight:800;line-height:1}
.ribbon-card{margin-top:20px;border-top:8px solid #fbbf24}
.ribbon{position:relative;height:120px;margin:26px 8px 6px}
.ribbon .track{position:absolute;left:0;right:0;top:52px;height:16px;border-radius:999px;background:linear-gradient(90deg,#fbbf24,#f97316);box-shadow:0 0 24px #fbbf2466}
.ribbon .stop{position:absolute;top:44px;width:32px;height:32px;margin-left:-16px;border-radius:50%;background:#0b1220;border:5px solid #fff}
.ribbon .lab{position:absolute;top:86px;transform:translateX(-50%);font-size:12px;color:#c8d6e4;white-space:nowrap}
.ribbon .bus{position:absolute;top:0;transform:translateX(-50%);background:#fbbf24;color:#0a0e16;font-weight:800;border-radius:10px;padding:4px 10px;transition:left .8s}
@media(max-width:640px){.ribbon .lab{display:none}.ribbon .lab:first-of-type{display:block}}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1800</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card ribbon-card"><h2 data-i18n="hero"></h2>
<div class="ribbon" id="ribbon"></div>
<p class="note"><span data-i18n="from"></span> <strong id="orig">–</strong> · <span data-i18n="to"></span> <strong id="dest">–</strong></p>
<h2 data-i18n="alternatives"></h2><div id="alts"></div></section>
<div class="kpis"><div class="kpi"><span data-i18n="best"></span><b id="k-best">–</b></div><div class="kpi"><span data-i18n="total"></span><b id="k-total">–</b></div><div class="kpi"><span data-i18n="fare"></span><b id="k-fare">–</b></div><div class="kpi"><span data-i18n="alternatives"></span><b id="k-count">–</b></div></div>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="run"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={"en":{"title":"Urban Bus Route Planner","subtitle":"Direct buses and one-transfer alternatives ranked by door-to-door time — private and offline.","hero":"Best route ribbon","alternatives":"Alternatives ranked","best":"Best","total":"Total","minutes":"min","ride":"ride","wait":"wait","stops":"stops","transfers":"transfers","fare":"fare","direct":"direct","via":"via","from":"From","to":"To","try":"Plan with your network","tryhint":"Paste JSON like the example (origin, destination, walk_min, routes) and plan locally.","run":"Plan route","ok":"Plan updated.","err":"Invalid JSON or network.","limits":"Honest limits: estimates from your data (waiting = half the headway). No live traffic or official timetable; check the transit authority."},"pt":{"title":"Roteirista de Rotas · Ônibus Urbano","subtitle":"Ônibus diretos e alternativas com uma baldeação ordenados pelo tempo porta a porta — privado e offline.","hero":"Fita da melhor rota","alternatives":"Alternativas ordenadas","best":"Melhor","total":"Total","minutes":"min","ride":"viagem","wait":"espera","stops":"pontos","transfers":"baldeações","fare":"tarifa","direct":"direto","via":"via","from":"De","to":"Para","try":"Planeje com sua rede","tryhint":"Cole JSON como o exemplo (origin, destination, walk_min, routes) e planeje localmente.","run":"Planejar rota","ok":"Plano atualizado.","err":"JSON ou rede inválidos.","limits":"Limites honestos: estimativas dos seus dados (espera = metade do intervalo). Sem trânsito ao vivo nem tabela oficial; confira o órgão de transporte."},"es":{"title":"Planificador de Rutas de Autobús Urbano","subtitle":"Autobuses directos y alternativas con un transbordo ordenados por tiempo puerta a puerta — privado y sin conexión.","hero":"Cinta de la mejor ruta","alternatives":"Alternativas ordenadas","best":"Mejor","total":"Total","minutes":"min","ride":"viaje","wait":"espera","stops":"paradas","transfers":"transbordos","fare":"tarifa","direct":"directo","via":"vía","from":"Desde","to":"Hasta","try":"Planifica con tu red","tryhint":"Pega JSON como el ejemplo (origin, destination, walk_min, routes) y planifica localmente.","run":"Planificar ruta","ok":"Plan actualizado.","err":"JSON o red no válidos.","limits":"Límites honestos: estimaciones de tus datos (espera = mitad del intervalo). Sin tráfico en vivo ni horarios oficiales; consulta la autoridad de transporte."}};
let lang=localStorage.getItem("ara1800-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]||"");
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function el(id){return document.getElementById(id);}
function render(){const d=data,t=I18N[lang];const b=d.alternatives[0];
 el("orig").textContent=d.origin; el("dest").textContent=d.destination;
 el("k-best").textContent=b.lines.join(" + "); el("k-total").textContent=b.total_min+" "+t.minutes;
 el("k-fare").textContent=b.fare.toFixed(2); el("k-count").textContent=d.alternatives.length;
 const stops=b.path; let h='<div class="track"></div><div class="bus" style="left:50%">'+b.lines[0]+'</div>';
 stops.forEach((s,i)=>{const x=stops.length<2?50:i/(stops.length-1)*100;
  h+='<div class="stop" style="left:'+x+'%"></div><div class="lab" style="left:'+x+'%">'+s+'</div>';});
 el("ribbon").innerHTML=h;
 el("alts").innerHTML=d.alternatives.map((x,i)=>'<div class="row'+(i===0?" best":"")+'"><strong>'+x.lines.join(" + ")+'</strong><span>'+(x.transfers===0?t.direct:t.via+" "+x.via)+' · '+x.stops+' '+t.stops+' · '+t.ride+' '+x.ride_min+' '+t.minutes+' · '+t.wait+' '+x.wait_min+' '+t.minutes+' · '+t.fare+' '+x.fare.toFixed(2)+'</span><strong>'+x.total_min+' '+t.minutes+'</strong></div>').join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1800-lang",lang);apply();});
el("run").onclick=async()=>{try{const r=await fetch("/api/plan",{method:"POST",headers:{"Content-Type":"application/json"},body:el("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); el("msg").textContent=I18N[lang].ok;}
 catch(e){el("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
el("input").value=JSON.stringify({"origin":"Praça Central","destination":"Universidade","walk_min":4,"routes":[{"line":"101","name":"Circular Centro","headway_min":10,"fare":4.5,"stops":[{"name":"Praça Central","min_from_prev":0},{"name":"Mercado","min_from_prev":4},{"name":"Biblioteca","min_from_prev":3},{"name":"Hospital","min_from_prev":5},{"name":"Universidade","min_from_prev":6}]},{"line":"204","name":"Expresso Norte","headway_min":15,"fare":4.5,"stops":[{"name":"Praça Central","min_from_prev":0},{"name":"Terminal Norte","min_from_prev":7},{"name":"Parque","min_from_prev":4},{"name":"Universidade","min_from_prev":5}]},{"line":"310","name":"Perimetral","headway_min":8,"fare":5.0,"stops":[{"name":"Praça Central","min_from_prev":0},{"name":"Rodoviária","min_from_prev":6},{"name":"Estádio","min_from_prev":6},{"name":"Shopping","min_from_prev":4},{"name":"Universidade","min_from_prev":7}]},{"line":"412","name":"Alimentadora","headway_min":12,"fare":4.5,"stops":[{"name":"Praça Central","min_from_prev":0},{"name":"Mercado","min_from_prev":4},{"name":"Bairro Alto","min_from_prev":5}]},{"line":"518","name":"Campus","headway_min":20,"fare":4.5,"stops":[{"name":"Bairro Alto","min_from_prev":0},{"name":"Jardim","min_from_prev":4},{"name":"Universidade","min_from_prev":5}]}]},null,2);
apply();
</script></body></html>
`
