package main

// Página do ARA 243: teal escuro, balões de chat e medidor de volume.

const pagina = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 243 — Chats Saudáveis</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Inter,system-ui,Arial,sans-serif;color:#e6fffb;
background:radial-gradient(820px 460px at 12% -10%,#0f766e66 0,transparent 60%),
radial-gradient(680px 420px at 96% 0,#134e4a88 0,transparent 55%),#04252a;min-height:100vh}
header{max-width:1120px;margin:0 auto;padding:28px 20px 6px;display:flex;flex-wrap:wrap;
gap:18px;justify-content:space-between;align-items:center}
h1{margin:0;font-size:34px}h1 span{color:#2dd4bf}
.sub{color:#99e5dd;margin:5px 0 0}
.medidor{width:230px;text-align:center}
.medidor .grande{font-size:54px;font-weight:900;line-height:1}
.medidor .grande small{font-size:17px;color:#5eead4}
.trilho{height:14px;border-radius:99px;background:#ffffff1c;overflow:hidden;margin:10px 0 6px}
.trilho i{display:block;height:100%;border-radius:99px;
background:linear-gradient(90deg,#2dd4bf,#facc15,#fb7185)}
nav{display:flex;gap:8px;flex-wrap:wrap;max-width:1120px;margin:14px auto 0;padding:0 20px}
nav button{background:#ffffff10;color:#ccfbf1;border:1px solid #2dd4bf44;border-radius:999px;
padding:8px 16px;font:inherit;cursor:pointer;backdrop-filter:blur(8px)}
nav button.ativo{background:linear-gradient(90deg,#0d9488,#2dd4bf);color:#03211f;font-weight:800;border-color:transparent}
main{max-width:1120px;margin:0 auto;padding:18px 20px 42px;display:grid;
grid-template-columns:1.05fr .95fr;gap:18px}
@media(max-width:880px){main{grid-template-columns:1fr}}
.cartao{background:linear-gradient(160deg,#ffffff12,#ffffff07);border:1px solid #ffffff20;
border-radius:22px;padding:20px;backdrop-filter:blur(14px);box-shadow:0 18px 40px #0009}
.cartao h2{margin:0 0 14px;font-size:19px}
.conversa{padding:12px 0;border-bottom:1px dashed #ffffff24}
.conversa .topo{display:flex;justify-content:space-between;gap:12px;align-items:center}
.nivel{padding:3px 11px;border-radius:999px;font-size:12px;font-weight:800;white-space:nowrap}
.saturada{background:#fb7185;color:#3a0a12}.atencao{background:#facc15;color:#3a2c00}
.moderada{background:#2dd4bf;color:#03211f}.tranquila{background:#5eead4;color:#03211f}
.silenciada{background:#64748b;color:#f1f5f9}
.barra{height:10px;border-radius:99px;background:#ffffff1a;overflow:hidden;margin:8px 0 6px}
.barra i{display:block;height:100%;background:linear-gradient(90deg,#14b8a6,#5eead4);border-radius:99px}
.meta{color:#99e5dd;font-size:13px;line-height:1.5}
.baloes{display:grid;gap:12px}
.balao{max-width:88%;padding:12px 16px;border-radius:20px 20px 20px 6px;line-height:1.45;
background:linear-gradient(150deg,#115e59,#0f766e);border:1px solid #2dd4bf55;position:relative}
.balao:nth-child(even){justify-self:end;border-radius:20px 20px 6px 20px;
background:linear-gradient(150deg,#134e4a,#155e63)}
.balao b{color:#5eead4}.balao .hora{color:#99e5dd;font-size:12px}
.motivo{display:inline-block;padding:2px 10px;border-radius:999px;background:#fb718522;
border:1px solid #fb718566;color:#fecdd3;font-size:12px;margin:6px 4px 0 0}
textarea{width:100%;min-height:150px;background:#00000055;color:#e6fffb;border:1px solid #ffffff30;
border-radius:14px;padding:12px;font:12px ui-monospace,monospace}
button.acao{background:linear-gradient(90deg,#0d9488,#2dd4bf);color:#03211f;border:0;border-radius:999px;
padding:10px 20px;font:inherit;font-weight:900;cursor:pointer}
.nota{color:#99e5dd;font-size:13px;line-height:1.5}
</style></head><body>
<header><div><h1>ARA 243 · Chats <span>Saudáveis</span></h1>
<p class="sub">Etiqueta, limites e bem-estar em mensageiros — 127.0.0.1:2430</p></div>
<div class="medidor"><div class="grande" id="indice">–<small>/100</small></div>
<div class="trilho"><i id="medidor-barra" style="width:0%"></i></div>
<p class="nota" id="medidor-nota">índice de bem-estar</p></div></header>
<nav id="abas"></nav>
<main>
<section class="cartao" id="sec-volume"><h2>Volume por conversa</h2><div id="conversas"></div>
<p class="nota" id="resumo"></p></section>
<section class="cartao" id="sec-etiqueta"><h2>Etiqueta nas amostras</h2>
<div class="baloes" id="baloes"></div><p class="nota" id="etiqueta-nota"></p></section>
<section class="cartao" style="grid-column:1/-1"><h2>Medir meus chats</h2>
<p class="nota">Cole o JSON com seu limite diário, suas conversas e amostras de mensagens.
Tudo local; segredos são mascarados (••••). Isto organiza limites — não é diagnóstico de saúde.</p>
<textarea id="entrada" aria-label="JSON dos chats"></textarea>
<p><button class="acao" id="analisar">Medir o volume</button></p>
<p class="nota" id="resultado"></p></section>
</main>
<script>
const esc=s=>String(s).replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]));
const abas=[['volume','Volume'],['etiqueta','Etiqueta']];
document.getElementById('abas').innerHTML=abas.map(([id,n],i)=>
 '<button data-alvo="sec-'+id+'" class="'+(i?'':'ativo')+'">'+n+'</button>').join('');
document.querySelectorAll('#abas button').forEach(b=>b.onclick=()=>{
 document.querySelectorAll('#abas button').forEach(x=>x.classList.remove('ativo'));
 b.classList.add('ativo');
 document.getElementById(b.dataset.alvo).scrollIntoView({behavior:'smooth'});});
function mostrar(d){
 document.getElementById('indice').innerHTML=d.indice_bem_estar+'<small>/100</small>';
 document.getElementById('medidor-barra').style.width=d.indice_bem_estar+'%';
 document.getElementById('medidor-nota').textContent=d.total_notificacoes_dia+
  ' notificações/dia para um limite de '+d.limite_notificacoes_dia+' ('+d.carga_total_pct+'%)';
 document.getElementById('conversas').innerHTML=d.conversas.map(c=>
  '<div class="conversa"><div class="topo"><b>'+esc(c.nome)+'</b>'+
  '<span class="nivel '+c.nivel+'">'+c.nivel+'</span></div>'+
  '<div class="barra"><i style="width:'+Math.min(100,c.carga_pct)+'%"></i></div>'+
  '<div class="meta">'+c.notificacoes_dia+' notificações/dia ('+c.carga_pct+
  '% do limite) · '+c.mensagens_dia+' mensagens/dia · '+c.participantes+' participantes'+
  (c.horario_silencio?' · silêncio '+esc(c.horario_silencio):'')+
  '<br>'+esc(c.recomendacao)+'.</div></div>').join('');
 document.getElementById('resumo').textContent=d.recomendacoes.join(' · ')+'. '+d.nota+'.';
 document.getElementById('baloes').innerHTML=d.amostras_sinalizadas.map(a=>
  '<div class="balao"><b>'+esc(a.autor)+'</b> <span class="hora">'+esc(a.conversa)+' · '+
  esc(a.hora)+'</span><br>'+esc(a.texto)+'<br>'+
  a.motivos.map(m=>'<span class="motivo">'+esc(m)+'</span>').join('')+'</div>').join('')||
  '<p class="nota">Nenhuma amostra sinalizada. Etiqueta em dia! 🎉</p>';
 document.getElementById('etiqueta-nota').textContent=d.amostras_sinalizadas.length+' de '+
  d.total_amostras+' amostras sinalizadas (caixa alta, textão, @todos, madrugada, segredo).';
}
fetch('/api/demo').then(r=>r.json()).then(mostrar);
document.getElementById('analisar').onclick=async()=>{
 let corpo; try{corpo=JSON.parse(document.getElementById('entrada').value)}
 catch(e){document.getElementById('resultado').textContent='JSON inválido: '+e.message;return}
 const r=await fetch('/api/analisar',{method:'POST',headers:{'Content-Type':'application/json'},
  body:JSON.stringify(corpo)});
 const d=await r.json();
 document.getElementById('resultado').textContent=d.erro?('⚠️ '+d.erro):
  '✅ Bem-estar '+d.indice_bem_estar+'/100 · '+d.total_notificacoes_dia+' notificações/dia.';
 if(!d.erro)mostrar(d);
};
</script></body></html>
`
