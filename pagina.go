package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1160</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#a78bfa55,transparent),radial-gradient(820px 520px at 112% 112%,#f472b644,transparent),#120a24;color:#f4f7fb}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#e6edf5;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#a78bfa,#f472b6);color:#10131c}
h1{font-size:clamp(30px,5vw,54px);margin:20px 0 4px;line-height:1.05}.sub{color:#c3cede;max-width:760px;line-height:1.55}
.grid{display:grid;grid-template-columns:minmax(290px,430px) 1fr;gap:18px;margin-top:22px}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:28px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35);min-width:0}
.big{font-size:clamp(48px,8vw,76px);font-weight:850;line-height:1;color:#a78bfa}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:14px;margin-top:14px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px;overflow-wrap:anywhere}
.kpi b{font-size:clamp(22px,3vw,32px);display:block}.kpi span{color:#b9c7d8;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
label{display:block;margin:12px 0;color:#c3cede;font-size:14px}
input,textarea{width:100%;margin-top:6px;border-radius:14px;border:1px solid rgba(255,255,255,.22);background:rgba(0,0,0,.35);color:#fff;padding:12px;font-size:16px}
textarea{min-height:150px;font-family:monospace;font-size:13px}
.btn{border:0;border-radius:999px;padding:13px 24px;font-weight:850;background:linear-gradient(90deg,#a78bfa,#f472b6);color:#10131c;cursor:pointer;margin-top:10px}
.row{display:flex;flex-wrap:wrap;gap:8px 14px;justify-content:space-between;padding:11px 15px;border-radius:15px;background:rgba(255,255,255,.06);margin-top:9px;border-left:6px solid #a78bfa;overflow-wrap:anywhere}
.note{color:#aebdd0;font-size:14px;line-height:1.55;margin-top:18px}
.orbits{position:relative;width:min(300px,80vw);aspect-ratio:1;margin:8px auto}.ring{position:absolute;border:2px solid #a78bfa88;border-radius:50%;inset:0}.ring.r2{inset:15%}.ring.r3{inset:30%}.dot{position:absolute;width:18px;height:18px;border-radius:50%;background:#f472b6;box-shadow:0 0 16px #f472b6}.core{position:absolute;inset:38%;display:flex;align-items:center;justify-content:center;text-align:center}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1160</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card"><h2 data-i18n="hero"></h2><div class="orbits"><div class="ring"></div><div class="ring r2"></div><div class="ring r3"></div><div class="dot" style="top:-6px;left:48%"></div><div class="dot" style="bottom:12%;right:4%"></div><div class="dot" style="bottom:20%;left:8%"></div><div class="core"><div class="big" id="big">–</div></div></div><p class="note" data-i18n="heronote"></p></section>
<section class="card"><h2 data-i18n="results"></h2><div class="kpis" id="kpis"></div><div id="list"></div></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="form"></h2><p class="note" data-i18n="formhint"></p>
<label><span data-i18n="f_week"></span><input id="f-week" type="number" value="24" min="1" max="42"></label>
<label><span data-i18n="f_sleep"></span><input id="f-sleep" type="number" value="7.5" min="0" max="16" step="0.5"></label>
<label><span data-i18n="f_water"></span><input id="f-water" type="number" value="6" min="0" max="20"></label>
<label><span data-i18n="f_walk"></span><input id="f-walk" type="number" value="25" min="0" max="300"></label>
<label><span data-i18n="f_meals"></span><input id="f-meals" type="number" value="3" min="0" max="6"></label>
<button class="btn" id="run" data-i18n="run"></button><p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p><p class="note" data-i18n="privacy"></p>
</div>
<script>
const I18N={"en": {"title": "Pregnancy Companion", "subtitle": "Your week, your orbits — sleep, water, walks and care in one calm local panel.", "ok": "Updated locally.", "err": "Check the values and try again.", "limits": "It does not replace an obstetrician or any health professional. It only organizes information you provide; for symptoms, pain, bleeding, reduced fetal movement or any worry, seek professional care promptly.", "privacy": "Local and private: 127.0.0.1 only, no account, no telemetry, nothing leaves this machine.", "hero": "Your orbits", "heronote": "Sleep, water and walks orbit the week. The center is today's routine score.", "results": "Routine summary", "form": "Score today's routine", "formhint": "Week of pregnancy and today's habits. Gentle guidance only.", "run": "Score routine", "f_week": "Week of pregnancy (1-42)", "f_sleep": "Sleep last night (hours)", "f_water": "Glasses of water today", "f_walk": "Gentle walk (minutes)", "f_meals": "Meals today (0-6)", "k_score": "Routine score", "k_trimester": "Trimester", "k_week": "Week", "k_water": "Water goal glasses", "checklist": "Care checklist", "c_sleep": "Rest and sleep", "c_water": "Keep water nearby", "c_walk": "Gentle movement if it feels good", "c_meals": "Regular nourishing meals", "c_appointment": "Keep prenatal appointments", "c_rest": "Rest without guilt"}, "pt": {"title": "Companheiro de Gestantes", "subtitle": "Sua semana, suas órbitas — sono, água, caminhadas e cuidados num painel local e calmo.", "ok": "Atualizado localmente.", "err": "Confira os valores e tente de novo.", "limits": "Não substitui obstetra nem qualquer profissional de saúde. Apenas organiza as informações que você fornece; diante de sintomas, dor, sangramento, redução dos movimentos do bebê ou qualquer preocupação, procure atendimento profissional sem demora.", "privacy": "Local e privado: só 127.0.0.1, sem conta, sem telemetria, nada sai desta máquina.", "hero": "Suas órbitas", "heronote": "Sono, água e caminhadas orbitam a semana. No centro, a nota da rotina de hoje.", "results": "Resumo da rotina", "form": "Pontue a rotina de hoje", "formhint": "Semana da gestação e hábitos de hoje. Só orientação gentil.", "run": "Pontuar rotina", "f_week": "Semana da gestação (1-42)", "f_sleep": "Sono da noite passada (horas)", "f_water": "Copos de água hoje", "f_walk": "Caminhada leve (minutos)", "f_meals": "Refeições hoje (0-6)", "k_score": "Nota da rotina", "k_trimester": "Trimestre", "k_week": "Semana", "k_water": "Meta de copos de água", "checklist": "Checklist de cuidados", "c_sleep": "Descanso e sono", "c_water": "Água sempre por perto", "c_walk": "Movimento leve, se fizer bem", "c_meals": "Refeições regulares e nutritivas", "c_appointment": "Manter as consultas do pré-natal", "c_rest": "Descansar sem culpa"}, "es": {"title": "Acompañante de Embarazo", "subtitle": "Tu semana, tus órbitas — sueño, agua, paseos y cuidados en un panel local y tranquilo.", "ok": "Actualizado localmente.", "err": "Revisa los valores e inténtalo de nuevo.", "limits": "No sustituye a un obstetra ni a ningún profesional de la salud. Solo organiza la información que aportas; ante síntomas, dolor, sangrado, reducción de los movimientos del bebé o cualquier preocupación, busca atención profesional sin demora.", "privacy": "Local y privado: solo 127.0.0.1, sin cuenta, sin telemetría, nada sale de esta máquina.", "hero": "Tus órbitas", "heronote": "Sueño, agua y paseos orbitan la semana. En el centro, la nota de la rutina de hoy.", "results": "Resumen de la rutina", "form": "Puntúa la rutina de hoy", "formhint": "Semana de embarazo y hábitos de hoy. Solo orientación suave.", "run": "Puntuar rutina", "f_week": "Semana de embarazo (1-42)", "f_sleep": "Sueño de anoche (horas)", "f_water": "Vasos de agua hoy", "f_walk": "Paseo suave (minutos)", "f_meals": "Comidas hoy (0-6)", "k_score": "Nota de rutina", "k_trimester": "Trimestre", "k_week": "Semana", "k_water": "Meta de vasos de agua", "checklist": "Lista de cuidados", "c_sleep": "Descanso y sueño", "c_water": "Agua siempre cerca", "c_walk": "Movimiento suave, si sienta bien", "c_meals": "Comidas regulares y nutritivas", "c_appointment": "Mantener las citas prenatales", "c_rest": "Descansar sin culpa"}};
let lang=localStorage.getItem("ara1160-lang")||"en"; if(!I18N[lang])lang="en";
let data=null,custom=false;
function el(id){return document.getElementById(id);}
function kpi(l,v){return '<div class="kpi"><span>'+l+'</span><b>'+v+'</b></div>';}
function row(a,b){return '<div class="row"><strong>'+a+'</strong><span>'+b+'</span></div>';}
function num(id){return parseFloat(el(id).value);}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(function(e){e.textContent=I18N[lang][e.dataset.i18n];});
 document.querySelectorAll("[data-lang]").forEach(function(b){b.classList.toggle("on",b.dataset.lang===lang);});
 if(data)render(); if(!custom)loadDemo();}
function loadDemo(){fetch("/api/demo?lang="+lang).then(function(r){return r.json();}).then(function(d){data=d;render();}).catch(function(){});}
function render(){var d=data,t=I18N[lang]; if(!d)return;
el("big").textContent=d.score;
 el("kpis").innerHTML=kpi(t.k_score,d.score+" / 100")+kpi(t.k_week,d.week)+kpi(t.k_trimester,d.trimester)+kpi(t.k_water,d.water_goal_glasses);
 el("list").innerHTML=row(t.checklist,"")+d.checklist.map(function(c){return row("✓",t["c_"+c]||c);}).join("");
}
document.querySelectorAll("[data-lang]").forEach(function(b){b.onclick=function(){lang=b.dataset.lang;localStorage.setItem("ara1160-lang",lang);apply();};});
el("run").onclick=function(){var body;
 try{body=payload();}catch(e){el("msg").textContent=I18N[lang].err;return;}
 fetch("/api/routine",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body)})
 .then(function(r){if(!r.ok)throw 0;return r.json();})
 .then(function(d){data=d;custom=true;render();el("msg").textContent=I18N[lang].ok;})
 .catch(function(){el("msg").textContent=I18N[lang].err;});};
function payload(){
return {week:num("f-week"),sleep_hours:num("f-sleep"),water_glasses:num("f-water"),walk_minutes:num("f-walk"),meals:num("f-meals")};
}
apply();
</script></body></html>`
