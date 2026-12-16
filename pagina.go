
package main

const pagina = `<!doctype html><html lang="pt-BR"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 263 · Fotografia Coletiva</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:#050708;color:#f8fafc}
main{max-width:1120px;margin:auto;padding:42px 28px}.pill{display:inline-block;padding:7px 14px;border:1px solid #22d3ee88;border-radius:99px;color:#67e8f9}
h1{font-size:54px;margin:14px 0 4px}.sub{color:#cbd5e1}
.grade{display:grid;grid-template-columns:repeat(4,1fr);gap:12px;margin:26px 0}
.foto{aspect-ratio:1;border-radius:14px;border:6px solid #f8fafc;position:relative;overflow:hidden}
.foto span{position:absolute;left:10px;bottom:8px;font-size:13px;background:#000a;padding:3px 9px;border-radius:99px}
.card{background:#ffffff0d;border:1px solid #ffffff22;border-radius:24px;padding:22px}
.grande{font-size:64px;font-weight:800;color:#22d3ee}
@media(max-width:800px){.grade{grid-template-columns:repeat(2,1fr)}h1{font-size:38px}}
</style></head><body><main>
<span class="pill">ARA 263 · 127.0.0.1:2630 · local</span>
<h1>Fotografia Coletiva</h1><p class="sub">Desafios, álbuns e exposições em grupo — grade desenhada, sem fotos reais.</p>
<div class="grade" id="grade"></div>
<section class="card"><div class="grande" id="entrega">—%</div>
<p>entregas dos desafios · desafio do mês: <b id="mes"></b> · fotos catalogadas: <b id="fotos"></b></p>
<ul id="avisos"></ul></section>
</main><script>
const fundos=['linear-gradient(150deg,#0e7490,#f8fafc)','linear-gradient(150deg,#111827,#22d3ee)','linear-gradient(150deg,#164e63,#a5f3fc)','linear-gradient(150deg,#f8fafc,#0e7490)','linear-gradient(150deg,#082f49,#e2e8f0)','linear-gradient(150deg,#155e75,#67e8f9)','linear-gradient(150deg,#0f172a,#f8fafc)','linear-gradient(150deg,#0891b2,#111827)'];
fetch('/api/demo').then(r=>r.json()).then(d=>{
 grade.innerHTML=d.dados.albuns.concat(d.dados.desafios).map((x,i)=>'<div class="foto" style="background:'+fundos[i%8]+'"><span>'+(x.titulo||x.tema)+'</span></div>').join('');
 entrega.textContent=d.resultado.entrega_pct+'%';mes.textContent=d.resultado.desafio_do_mes;fotos.textContent=d.resultado.fotos;
 avisos.innerHTML=d.resultado.avisos.map(a=>'<li>⚠ '+a+'</li>').join('');
});
</script></body></html>`
