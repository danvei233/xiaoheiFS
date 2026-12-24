<script setup lang="ts">
import { useData, withBase } from 'vitepress'

const { theme } = useData()
const icons = [
  'M3 5h18v14H3zM3 9h18M8 9v10M11 12h7M11 15h4',
  'M4 5h16v11H4zM8 20h8M12 16v4M7 9l3 2-3 2M13 13h3',
  'M9 3h6v5a3 3 0 1 1 5 3v8h-6a3 3 0 1 0-5 0H3v-7a3 3 0 1 0 0-5V3z',
  'M8 6l-6 6 6 6M16 6l6 6-6 6M14 3l-4 18'
]
const stages = [
  ['安装系统','/start/install'],
  ['对接上游','/plugins/overview'],
  ['上架套餐','/admin/catalog'],
  ['下单支付','/user/buy'],
  ['登录实例','/user/vps']
]
const link = (path: string) => withBase(path + '.html')
</script>

<template>
  <section class="intro">
    <div class="bounds hero">
      <div>
        <div class="label">xiaoheiFS <span>/</span> 中文使用手册</div>
        <h1>小黑云财务文档</h1>
        <p>从搭建站点到交付云服务器，跟着图解完成第一笔订单。</p>
        <a class="cta" :href="link('/start/first')">开通第一台云服务器
          <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M3 12h18m-7-7 7 7-7 7"/></svg>
        </a>
        <a class="faq" :href="link('/start/faq')">常见问题</a>
      </div>
      <svg viewBox="0 0 460 290" class="illustration" aria-hidden="true">
        <defs>
          <linearGradient id="lid"><stop stop-color="#fff"/><stop offset="1" stop-color="#c7ddff"/></linearGradient>
          <linearGradient id="edge"><stop stop-color="#619aff"/><stop offset="1" stop-color="#0052d9"/></linearGradient>
          <g id="machine">
            <path fill="#073ea5" d="M0 55 104 0l104 55v28l-104 56L0 83Z"/>
            <path fill="url(#edge)" d="M0 55v28l104 56v-28Z"/>
            <path fill="url(#lid)" stroke="#a6c9ff" d="M0 55 104 0l104 55-104 56Z"/>
            <path stroke="#b5f5ff" stroke-width="4" d="m12 75 6 3m5 3 6 3m21 11 41 22"/>
            <path stroke="#5a9bff" stroke-width="2" d="m130 107 1 10m5-13 1 10m5-13 1 10m5-13 1 10m5-13 1 10"/>
          </g>
        </defs>
        <g fill="none" stroke="#588bea" opacity=".6">
          <path d="m10 167 228 116 211-110M10 198l239-124 200 105M10 121l222 115 217-113" opacity=".4"/>
          <path d="M168 181 82 224l-53-27M284 190l101 52 43-22M121 139l-77-40M323 138l81-44" stroke-dasharray="4 4"/>
          <circle cx="29" cy="197" r="5"/><circle cx="428" cy="220" r="5"/>
        </g>
        <path fill="#226dee" opacity=".12" d="M99 194 230 128l127 66-127 68Z"/>
        <use href="#machine" x="125" y="94"/>
        <use href="#machine" x="125" y="55"/>
        <use href="#machine" x="125" y="16"/>
        <g transform="matrix(1 .52 -1 .52 221 40)">
          <path fill="#0052d9" d="M9 12h43v40H9z"/><path d="M19 22h22M19 31h22m-22 9h12" fill="none" stroke="#fff" stroke-width="4"/>
        </g>
        <g fill="url(#edge)"><path d="m44 105-21-11V70l21 11 21-11v24Z"/><path d="m404 97-21-11V62l21 11 21-11v24Z"/></g>
        <g fill="#a7ccff"><path d="m44 81-21-11 21-11 21 11Z"/><path d="m404 73-21-11 21-11 21 11Z"/></g>
      </svg>
    </div>
  </section>
  <div class="bounds">
    <nav aria-label="开通步骤" class="stages">
      <a v-for="([title,path],i) in stages" :key="path" :href="link(path)"><b>0{{ i+1 }}</b>{{ title }}</a>
    </nav>
    <h2>按功能查阅</h2>
    <div class="topics">
      <section v-for="(group,index) in theme.sidebar.slice(1)" :key="group.text">
        <h3><svg viewBox="0 0 24 24" aria-hidden="true"><path :d="icons[index]"/></svg>{{ group.text }}</h3>
        <a v-for="page in group.items" :key="page.link" :href="link(page.link)">{{ page.text }}</a>
      </section>
    </div>
    <footer>本文档对应 xiaoheiFS 的默认 Web 界面。示例数据均为虚构，点击正文截图可放大查看。</footer>
  </div>
</template>

<style scoped>
.bounds{max-width:1192px;padding:0 36px;margin:auto}
.intro{background:linear-gradient(105deg,#f5f9ff,#e5efff 85%,#eaf3ff);border-bottom:1px solid var(--vp-c-divider)}
.dark .intro{background:linear-gradient(110deg,#131f35,#142e50)}
.hero{display:flex;align-items:center;justify-content:space-between;padding-top:28px;padding-bottom:42px;min-height:352px}
.label{color:var(--vp-c-brand-1);font-size:15px;font-weight:600}
.label span{margin:0 9px;opacity:.55}
h1{font-size:clamp(32px,4vw,48px);line-height:1.4;margin:10px 0 11px;letter-spacing:.018em;font-weight:650}
p,footer{color:var(--vp-c-text-2)}
p{font-size:17px;line-height:1.8}
.cta,.faq{margin-top:25px;font-size:15px;display:inline-flex;align-items:center}
.cta{padding:11px 20px;gap:14px;background:#0052d9;color:white;border-radius:4px}
.cta:hover{background:#003cab}
.faq{margin-left:25px;color:var(--vp-c-brand-1)}
.illustration{width:40%;max-width:440px}
.stages{display:grid;grid-template-columns:repeat(5,1fr);margin-top:-23px;border:1px solid var(--vp-c-divider);background:var(--vp-c-bg);border-radius:7px;box-shadow:0 6px 24px #0a35820a;padding:20px 0}
.stages a{display:flex;align-items:center;justify-content:center;gap:11px;border-right:1px solid var(--vp-c-divider);font-size:16px}
.stages a:last-child{border:0}
.stages b{font:600 16px/1.6 monospace;color:var(--vp-c-brand-1)}
h2{font-size:24px;font-weight:600;margin:46px 0 24px}
.topics{display:grid;gap:18px;grid-template-columns:repeat(4,1fr)}
.topics section{border:1px solid var(--vp-c-divider);padding:23px 24px;border-radius:6px}
h3{display:flex;align-items:center;gap:10px;font-size:18px;font-weight:600;margin-bottom:13px}
h3 svg,.cta svg{width:23px;fill:none;stroke:var(--vp-c-brand-1);stroke-width:1.65;stroke-linejoin:round;stroke-linecap:round}
.cta svg{width:18px;stroke:white}
.topics a{display:block;color:var(--vp-c-text-2);font-size:15px;padding:5px 0}
.topics a:hover,.stages a:hover{color:var(--vp-c-brand-1)}
footer{font-size:13px;margin:30px 0 40px}
@media(max-width:940px){.topics{grid-template-columns:repeat(2,1fr)}.illustration{width:34%}}
@media(max-width:760px){.bounds{padding-left:22px;padding-right:22px}.hero{min-height:0;padding-top:42px;padding-bottom:40px}.illustration{display:none}.stages{margin-top:22px;padding:13px 18px;grid-template-columns:repeat(2,1fr);gap:8px}.stages a{border:0;justify-content:flex-start;font-size:15px;min-height:36px}h2{margin:32px 0 20px}p{font-size:16px}.faq{margin-left:14px}.cta{padding:10px 14px}}
@media(max-width:560px){.topics{grid-template-columns:1fr}.topics section{padding:18px 20px}.topics a{padding:8px 0}}
</style>
