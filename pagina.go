package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1900 — Receituário Vivo · Feiras e Mercados</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#f59e0b33,transparent),radial-gradient(820px 520px at 112% 112%,#22c55e2b,transparent),#070b14;color:#eef4fb}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#dbe7f3;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#f59e0b,#22c55e);color:#0a0e16}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px;line-height:1.08}.sub{color:#a9bccd;max-width:780px;line-height:1.55}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35);min-width:0;margin-top:20px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px;margin-top:18px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px;min-width:0}
.kpi b{font-size:30px;display:block;overflow-wrap:anywhere}.kpi span{color:#a9bccd;font-size:13px;text-transform:uppercase;letter-spacing:.08em}
.row{display:flex;flex-wrap:wrap;gap:10px;align-items:center;justify-content:space-between;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #f59e0b}
.row.warn{border-left-color:#f87171}.row.best{border-left-color:#22c55e;background:rgba(255,255,255,.1)}
textarea{width:100%;min-height:150px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#050a12;color:#eef4fb;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#f59e0b,#22c55e);color:#0a0e16;cursor:pointer;margin-top:12px}
.note{color:#93a7ba;font-size:14px;line-height:1.55;margin-top:18px}
.bar{height:12px;border-radius:999px;background:rgba(255,255,255,.12);overflow:hidden;flex:1 1 140px;min-width:110px}
.bar i{display:block;height:100%;border-radius:999px;background:linear-gradient(90deg,#f59e0b,#22c55e)}
.chip{display:inline-block;padding:4px 12px;border-radius:999px;background:rgba(255,255,255,.1);border:1px solid rgba(255,255,255,.18);font-size:13px;margin:2px}

.awning{height:54px;border-radius:18px 18px 6px 6px;background:repeating-linear-gradient(90deg,#f59e0b 0 64px,#fff7e6 64px 128px);box-shadow:0 14px 30px rgba(0,0,0,.35);margin-bottom:18px}
.board{background:linear-gradient(180deg,rgba(20,40,28,.85),rgba(10,24,16,.9));border:3px solid #8a5a2b;border-radius:18px;padding:18px}
.crates{display:grid;grid-template-columns:repeat(auto-fit,minmax(210px,1fr));gap:14px;margin-top:14px}
.crate{background:linear-gradient(180deg,rgba(245,158,11,.16),rgba(255,255,255,.05));border:2px solid rgba(245,158,11,.45);border-radius:16px;padding:16px;min-width:0}
.crate.cook{border-color:#22c55e}.crate h3{margin:0 0 8px;font-size:19px;overflow-wrap:anywhere}
.crate .pct{font-size:38px;font-weight:800;color:#f59e0b}.crate.cook .pct{color:#22c55e}
.crate p{color:#c8d6e4;margin:8px 0 0;line-height:1.5;font-size:14px}

</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1900</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card"><div class="awning"></div><h2 data-i18n="hero"></h2><div class="board"><h3 data-i18n="recipes" style="margin:0"></h3><div class="crates" id="crates"></div></div></section>
<div class="kpis"><div class="kpi"><span data-i18n="cookable"></span><b id="k-cook">–</b></div><div class="kpi"><span data-i18n="basket"></span><b id="k-basket">–</b></div><div class="kpi"><span data-i18n="basketcost"></span><b id="k-cost">–</b></div><div class="kpi"><span data-i18n="best"></span><b id="k-best">–</b></div></div>
<section class="card"><h2 data-i18n="tryit"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="run"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={"en":{"title":"Receituário Vivo · Feiras e Mercados","subtitle":"Living recipe book: recipes ranked by what your market basket already covers — private and offline.","hero":"Market stall board","recipes":"Recipes ranked by basket coverage","cookable":"Cookable now","basket":"Basket items","basketcost":"Basket cost","best":"Best match","coverage":"coverage","missing":"missing","usedcost":"ingredients cost","minutes":"min","servings":"servings","nothing":"nothing missing","tryit":"Match your basket","tryhint":"Paste JSON like the example (basket, recipes) and match locally.","run":"Match recipes","ok":"Board updated.","err":"Invalid JSON, basket or recipes.","limits":"Honest limits: your basket and recipes only; prices are what you typed. No freshness, nutrition or food-safety judgement — wash produce and respect expiry dates."},"pt":{"title":"Receituário Vivo · Feiras e Mercados","subtitle":"Receituário vivo: receitas ordenadas pelo que sua cesta da feira já cobre — privado e offline.","hero":"Quadro da banca da feira","recipes":"Receitas ordenadas pela cobertura da cesta","cookable":"Dá para cozinhar agora","basket":"Itens da cesta","basketcost":"Custo da cesta","best":"Melhor combinação","coverage":"cobertura","missing":"falta","usedcost":"custo dos ingredientes","minutes":"min","servings":"porções","nothing":"não falta nada","tryit":"Combine sua cesta","tryhint":"Cole JSON como o exemplo (basket, recipes) e combine localmente.","run":"Combinar receitas","ok":"Quadro atualizado.","err":"JSON, cesta ou receitas inválidos.","limits":"Limites honestos: só sua cesta e suas receitas; preços são os digitados. Sem juízo de frescor, nutrição ou segurança alimentar — lave os produtos e respeite as validades."},"es":{"title":"Receituário Vivo · Feiras e Mercados","subtitle":"Recetario vivo: recetas ordenadas por lo que tu cesta del mercado ya cubre — privado y sin conexión.","hero":"Tablero del puesto del mercado","recipes":"Recetas ordenadas por cobertura de la cesta","cookable":"Para cocinar ahora","basket":"Artículos de la cesta","basketcost":"Costo de la cesta","best":"Mejor combinación","coverage":"cobertura","missing":"falta","usedcost":"costo de ingredientes","minutes":"min","servings":"porciones","nothing":"no falta nada","tryit":"Combina tu cesta","tryhint":"Pega JSON como el ejemplo (basket, recipes) y combina localmente.","run":"Combinar recetas","ok":"Tablero actualizado.","err":"JSON, cesta o recetas no válidos.","limits":"Límites honestos: solo tu cesta y tus recetas; los precios son los escritos. Sin juicio de frescura, nutrición o seguridad alimentaria: lava los productos y respeta las caducidades."}};
let lang=localStorage.getItem("ara1900-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]||"");
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function el(id){return document.getElementById(id);}
function esc(s){return String(s).replace(/&/g,"&amp;").replace(/</g,"&lt;");}

function render(){const d=data,t=I18N[lang];
 el("k-cook").textContent=d.cookable; el("k-basket").textContent=d.basket_items;
 el("k-cost").textContent=d.basket_cost.toFixed(2); el("k-best").textContent=d.best;
 el("crates").innerHTML=d.recipes.map(r=>{
  const miss=r.missing.length?r.missing.map(m=>t.missing+" "+esc(m.item)+" "+m.have+"/"+m.need+" "+m.unit).join(" · "):t.nothing;
  return '<article class="crate'+(r.cookable?" cook":"")+'"><h3>'+esc(r.name)+'</h3>'
   +'<div class="pct">'+r.coverage_pct+"%</div>"
   +'<div class="bar"><i style="width:'+r.coverage_pct+'%"></i></div>'
   +"<p>"+r.minutes+" "+t.minutes+" · "+r.servings+" "+t.servings+" · "+t.usedcost+" "+r.used_cost.toFixed(2)+"</p>"
   +"<p>"+miss+"</p></article>";}).join("");}

document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1900-lang",lang);apply();});
el("run").onclick=async()=>{try{const r=await fetch("/api/match",{method:"POST",headers:{"Content-Type":"application/json"},body:el("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); el("msg").textContent=I18N[lang].ok;}
 catch(e){el("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
el("input").value=JSON.stringify({"basket": [{"item": "tomate", "qty": 1, "unit": "kg", "price": 8.0}, {"item": "cebola", "qty": 500, "unit": "g", "price": 3.0}, {"item": "ovos", "qty": 1, "unit": "dz", "price": 9.0}, {"item": "queijo minas", "qty": 400, "unit": "g", "price": 16.0}, {"item": "couve", "qty": 2, "unit": "un", "price": 5.0}, {"item": "mandioca", "qty": 1.5, "unit": "kg", "price": 7.5}, {"item": "feijao fradinho", "qty": 500, "unit": "g", "price": 6.0}, {"item": "limao", "qty": 6, "unit": "un", "price": 3.0}, {"item": "farinha de mandioca", "qty": 500, "unit": "g", "price": 5.5}, {"item": "leite", "qty": 1, "unit": "l", "price": 5.0}], "recipes": [{"name": "Omelete da feira", "minutes": 15, "servings": 2, "ingredients": [{"item": "ovos", "qty": 4, "unit": "un"}, {"item": "tomate", "qty": 200, "unit": "g"}, {"item": "cebola", "qty": 100, "unit": "g"}, {"item": "queijo minas", "qty": 80, "unit": "g"}]}, {"name": "Caldo de mandioca com couve", "minutes": 40, "servings": 4, "ingredients": [{"item": "mandioca", "qty": 800, "unit": "g"}, {"item": "couve", "qty": 1, "unit": "un"}, {"item": "cebola", "qty": 150, "unit": "g"}, {"item": "leite", "qty": 300, "unit": "ml"}]}, {"name": "Feijao fradinho com couve e farofa", "minutes": 35, "servings": 4, "ingredients": [{"item": "feijao fradinho", "qty": 400, "unit": "g"}, {"item": "couve", "qty": 1, "unit": "un"}, {"item": "farinha de mandioca", "qty": 150, "unit": "g"}, {"item": "limao", "qty": 1, "unit": "un"}]}, {"name": "Moqueca de peixe", "minutes": 45, "servings": 4, "ingredients": [{"item": "peixe", "qty": 800, "unit": "g"}, {"item": "tomate", "qty": 400, "unit": "g"}, {"item": "leite de coco", "qty": 400, "unit": "ml"}, {"item": "limao", "qty": 2, "unit": "un"}]}, {"name": "Bolo de fuba com queijo", "minutes": 50, "servings": 8, "ingredients": [{"item": "fuba", "qty": 300, "unit": "g"}, {"item": "ovos", "qty": 3, "unit": "un"}, {"item": "leite", "qty": 400, "unit": "ml"}, {"item": "queijo minas", "qty": 100, "unit": "g"}, {"item": "acucar", "qty": 200, "unit": "g"}]}]},null,2);
apply();
</script></body></html>
`
