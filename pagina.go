package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1332 — Literature Archive</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Georgia,'Times New Roman',serif;background:radial-gradient(900px 520px at 12% -10%,#123a6e,transparent),radial-gradient(800px 520px at 112% 112%,#0b2a52,transparent),#071426;color:#eaf2ff}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(147,197,253,.10);border:1px solid rgba(147,197,253,.28);border-radius:999px;padding:6px;backdrop-filter:blur(12px);font-family:system-ui,sans-serif}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#c7dcf7;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#2563eb,#60a5fa);color:#fff}
h1{font-size:clamp(30px,5vw,54px);margin:18px 0 4px;letter-spacing:.01em}.sub{color:#a9c4e8;max-width:760px;line-height:1.6;font-family:system-ui,sans-serif}
.grid{display:grid;grid-template-columns:minmax(300px,430px) 1fr;gap:18px;margin-top:22px}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(147,197,253,.08);border:1px solid rgba(147,197,253,.22);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.4)}
.drawer{border:2px solid #2b4d7d;border-radius:18px;padding:16px;background:linear-gradient(180deg,#0d2142,#081830)}
.tabs{display:flex;flex-wrap:wrap;gap:6px;margin-bottom:14px}
.tab{font-family:ui-monospace,monospace;font-size:13px;padding:6px 10px;border-radius:8px 8px 2px 2px;background:#f3ead2;color:#1d3557;font-weight:700}
.tab.hot{background:#fbbf24}
.handle{width:150px;height:16px;border:3px solid #93c5fd;border-top:0;border-radius:0 0 16px 16px;margin:14px auto 4px;opacity:.8}
.big{font-size:68px;font-weight:800;line-height:1;font-family:system-ui,sans-serif}.unit{color:#93c5fd;font-size:20px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:14px;font-family:system-ui,sans-serif}
.kpi{background:rgba(147,197,253,.08);border:1px solid rgba(147,197,253,.2);border-radius:20px;padding:16px}
.kpi b{font-size:32px;display:block}.kpi span{color:#a9c4e8;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.ficha{background:repeating-linear-gradient(180deg,#f7f0da 0 27px,#e8dcc0 27px 28px);color:#1d3557;border-radius:6px 14px 14px 6px;padding:14px 16px 12px 26px;margin-top:12px;position:relative;cursor:pointer;border-left:6px solid #2563eb;font-family:ui-monospace,monospace;box-shadow:0 10px 24px rgba(0,0,0,.35)}
.ficha:before{content:"";position:absolute;left:9px;top:50%;width:9px;height:9px;border-radius:50%;background:#071426;transform:translateY(-50%)}
.ficha.sel{outline:3px solid #fbbf24}
.ficha .call{font-size:12px;letter-spacing:.12em;color:#8a6d1f;font-weight:700}
.ficha .ttl{font-family:Georgia,serif;font-size:19px;font-weight:700;line-height:1.25}
.ficha .meta{font-size:13px;color:#3c587f;display:flex;flex-wrap:wrap;gap:10px}
.stamp{display:inline-block;border:2px solid #b45309;color:#b45309;border-radius:6px;padding:1px 8px;font-size:11px;font-weight:800;letter-spacing:.1em;transform:rotate(-3deg)}
.stamp.ok{border-color:#1d6f42;color:#1d6f42}.stamp.bad{border-color:#b91c1c;color:#b91c1c}
.chips{display:flex;flex-wrap:wrap;gap:8px;font-family:system-ui,sans-serif}
.chip{background:rgba(96,165,250,.16);border:1px solid rgba(147,197,253,.4);border-radius:999px;padding:6px 13px;font-size:14px}
input[type=search]{width:100%;border-radius:999px;border:1px solid rgba(147,197,253,.4);background:#050f1f;color:#eaf2ff;padding:12px 18px;font-size:16px}
textarea{width:100%;min-height:130px;border-radius:16px;border:1px solid rgba(147,197,253,.35);background:#050f1f;color:#eaf2ff;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,#2563eb,#60a5fa);color:#fff;cursor:pointer;margin-top:12px;font-family:system-ui,sans-serif}
.note{color:#8fb0d8;font-size:14px;line-height:1.6;margin-top:18px;font-family:system-ui,sans-serif}
.bar{height:10px;border-radius:99px;background:rgba(255,255,255,.12);overflow:hidden;margin-top:8px}.bar i{display:block;height:100%;background:linear-gradient(90deg,#2563eb,#93c5fd)}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1332 · 13xx</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card"><h2 data-i18n="drawer"></h2>
<div class="drawer"><div class="tabs" id="tabs"></div>
<div class="big"><span id="k-unique">–</span><span class="unit" data-i18n="works"></span></div>
<p class="note" data-i18n="drawerhint"></p><div class="handle"></div></div>
<h2 data-i18n="subjects"></h2><div class="chips" id="subjects"></div></section>
<section class="card"><h2 data-i18n="indicators"></h2><div class="kpis">
<div class="kpi"><span data-i18n="records"></span><b id="k-count">–</b></div>
<div class="kpi"><span data-i18n="duplicates"></span><b id="k-dup">–</b></div>
<div class="kpi"><span data-i18n="complete"></span><b id="k-complete">–</b></div>
<div class="kpi"><span data-i18n="avg"></span><b id="k-avg">–</b></div></div>
<h2 data-i18n="cards"></h2>
<input type="search" id="q">
<div id="list"></div>
<p class="note" id="detail"></p></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="catalog"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Literature Archive",subtitle:"A private card-catalog drawer for literary records: metadata validation, ISBN-13 check digits, SHA-256 integrity fingerprints, deduplication and a subject index — offline, on your machine only.",drawer:"Catalog drawer",works:" unique works",drawerhint:"Tabs mark the genres present in the drawer; the gold tab is the largest shelf.",subjects:"Subject index",indicators:"Archive indicators",records:"Records",duplicates:"Duplicates",complete:"Complete cards",avg:"Avg. completeness",cards:"Index cards",search:"Search title, author or subject…",try:"Catalog your records",tryhint:"Paste JSON like the example ({\"records\":[...]}) and catalog locally.",catalog:"Catalog",limits:"Honest limits: a local organizer of metadata you provide. It does not fetch or verify records against national libraries or ISBN agencies, does not store full texts, and a checksum only proves the metadata matches what was archived here.",completeS:"COMPLETE",reviewS:"REVIEW",incompleteS:"INCOMPLETE",dup:"DUPLICATE OF",checksum:"checksum",pages:"pages",issues:"issues",none:"none",ok:"Archive updated.",err:"Invalid JSON or records."},
pt:{title:"Arquivo de Literatura",subtitle:"Uma gaveta privada de fichas para registros literários: validação de metadados, dígito verificador ISBN-13, impressões de integridade SHA-256, deduplicação e índice de assuntos — offline, só na sua máquina.",drawer:"Gaveta do catálogo",works:" obras únicas",drawerhint:"As abas marcam os gêneros presentes na gaveta; a aba dourada é a maior prateleira.",subjects:"Índice de assuntos",indicators:"Indicadores do arquivo",records:"Registros",duplicates:"Duplicados",complete:"Fichas completas",avg:"Completude média",cards:"Fichas do índice",search:"Busque título, autor ou assunto…",try:"Catalogue seus registros",tryhint:"Cole JSON como o exemplo ({\"records\":[...]}) e catalogue localmente.",catalog:"Catalogar",limits:"Limites honestos: organizador local dos metadados que você fornece. Não busca nem confere registros em bibliotecas nacionais ou agências de ISBN, não guarda textos completos, e o checksum só prova que os metadados batem com o arquivado aqui.",completeS:"COMPLETA",reviewS:"REVISAR",incompleteS:"INCOMPLETA",dup:"DUPLICADA DE",checksum:"checksum",pages:"páginas",issues:"problemas",none:"nenhum",ok:"Arquivo atualizado.",err:"JSON ou registros inválidos."},
es:{title:"Archivo de Literatura",subtitle:"Un cajón privado de fichas para registros literarios: validación de metadatos, dígito de control ISBN-13, huellas de integridad SHA-256, deduplicación e índice de materias — sin conexión, solo en tu máquina.",drawer:"Cajón del catálogo",works:" obras únicas",drawerhint:"Las pestañas marcan los géneros presentes en el cajón; la pestaña dorada es el estante mayor.",subjects:"Índice de materias",indicators:"Indicadores del archivo",records:"Registros",duplicates:"Duplicados",complete:"Fichas completas",avg:"Completitud media",cards:"Fichas del índice",search:"Busca título, autor o materia…",try:"Cataloga tus registros",tryhint:"Pega JSON como el ejemplo ({\"records\":[...]}) y cataloga localmente.",catalog:"Catalogar",limits:"Límites honestos: organizador local de los metadatos que aportas. No busca ni verifica registros en bibliotecas nacionales ni agencias de ISBN, no guarda textos completos, y la suma de verificación solo prueba que los metadatos coinciden con lo archivado aquí.",completeS:"COMPLETA",reviewS:"REVISAR",incompleteS:"INCOMPLETA",dup:"DUPLICADA DE",checksum:"checksum",pages:"páginas",issues:"problemas",none:"ninguno",ok:"Archivo actualizado.",err:"JSON o registros no válidos."}};
let lang=localStorage.getItem("ara1332-lang")||"en"; if(!I18N[lang])lang="en";
let data=null, sel=null;
function esc(s){return String(s==null?"":s).replace(/[&<>"']/g,function(c){return {"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c];});}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(function(e){e.textContent=I18N[lang][e.dataset.i18n];});
 document.querySelectorAll("[data-lang]").forEach(function(b){b.classList.toggle("on",b.dataset.lang===lang);});
 document.getElementById("q").placeholder=I18N[lang].search;
 if(data)render();}
function stamp(c,t){if(c.duplicate_of)return '<span class="stamp">'+t.dup+" "+esc(c.duplicate_of)+"</span>";
 var cls=c.status==="complete"?"ok":(c.status==="incomplete"?"bad":"");
 return '<span class="stamp '+cls+'">'+t[c.status+"S"]+"</span>";}
function render(){var d=data,t=I18N[lang];
 document.getElementById("k-unique").textContent=d.unique;
 document.getElementById("k-count").textContent=d.count;
 document.getElementById("k-dup").textContent=d.duplicate_count;
 document.getElementById("k-complete").textContent=d.complete;
 document.getElementById("k-avg").textContent=d.avg_completeness+"%";
 document.getElementById("tabs").innerHTML=d.by_genre.map(function(g,i){
  return '<span class="tab'+(i===0?" hot":"")+'">'+esc(g.name.toUpperCase())+" · "+g.count+"</span>";}).join("");
 document.getElementById("subjects").innerHTML=d.subject_index.map(function(s){
  return '<span class="chip">'+esc(s.name)+" · "+s.count+"</span>";}).join("");
 var q=document.getElementById("q").value.toLowerCase();
 var cards=d.cards.filter(function(c){return !q||(c.title+" "+c.author+" "+c.subjects.join(" ")).toLowerCase().indexOf(q)>=0;});
 document.getElementById("list").innerHTML=cards.map(function(c){
  return '<article class="ficha'+(sel===c.id?" sel":"")+'" data-id="'+esc(c.id)+'"><div class="call">'+esc(c.call_number)+" · #"+esc(c.checksum)+'</div><div class="ttl">'+esc(c.title||"—")+'</div><div class="meta"><span>'+esc(c.author||"—")+"</span><span>"+(c.year||"s.d.")+"</span><span>"+esc(c.genre)+"</span><span>"+c.pages+" "+t.pages+"</span>"+stamp(c,t)+'</div><div class="bar"><i style="width:'+c.completeness+'%"></i></div></article>';}).join("");
 document.querySelectorAll(".ficha").forEach(function(el){el.onclick=function(){sel=el.dataset.id;render();};});
 var c=d.cards.filter(function(x){return x.id===sel;})[0];
 document.getElementById("detail").textContent=c?(c.call_number+" · "+t.checksum+" #"+c.checksum+" · ISBN "+(c.isbn||"—")+" · "+t.issues+": "+(c.issues.length?c.issues.join(", "):t.none)):"";}
document.querySelectorAll("[data-lang]").forEach(function(b){b.onclick=function(){lang=b.dataset.lang;localStorage.setItem("ara1332-lang",lang);apply();};});
document.getElementById("q").oninput=render;
document.getElementById("run").onclick=async function(){try{var r=await fetch("/api/catalog",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); sel=null; render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(function(r){return r.json();}).then(function(d){data=d;apply();});
document.getElementById("input").value=JSON.stringify({records:[{"id":"lit-001","title":"The Ink Blue Library","author":"Marina Vale","year":1998,"genre":"novel","language":"en","pages":342,"isbn":"9780306406157","subjects":["libraries","memory"]}]},null,2);
apply();
</script></body></html>`
