import{N as oe,ao as ne,ap as ce,aU as be,cj as E,ck as ee,af as Ee,cq as P,d3 as $e,cv as je,ad as de,ct as ue,cr as N,cs as re,cn as t,cu as U,a4 as M,co as le,Y as l,aL as Oe,d6 as Re,aw as Ue,ci as j,cl as a,bs as p,d7 as Be,be as $,aa as ve,R as Pe}from"./preview-DC7xUQ8t.js";import{b1 as ze,H as fe,b2 as ye,b3 as Ne,b4 as Ae,b5 as De,b6 as qe,G as Fe,b7 as Ye}from"./admin-DBszvFEB.js";import{m as Y,M as he}from"./bootstrap-xBb2puNF.js";import"./index-B4bY1TT7.js";import"./fixtures-fRoDPSnI.js";import"./index-Ct23gZAZ.js";import"./index-kBM_W453.js";import"./ConsoleLayout-ClCzyr6e.js";import"./user-DuoNlLlU.js";import"./setting-Dl7Qzy-1.js";import"./secured--rGj1EHq.js";import"./mail-DYFkuZqn.js";const Ke=["onClick"],Je=["innerHTML"],We={class:"menu-text"},Xe={key:1,class:"menu-shortcut"},Ge=oe({__name:"ContextMenu",props:{visible:{type:Boolean},x:{},y:{},menuItems:{}},emits:["close","itemClick"],setup(V,{emit:i}){const S=V,L=i,s=M(null),u=v=>{var _;v.disabled||v.separator||((_=v.action)==null||_.call(v),L("itemClick",v),L("close"))},g=v=>{s.value&&!s.value.contains(v.target)&&L("close")};return ne([()=>S.x,()=>S.y],([v,_])=>{if(!s.value)return;const m=s.value.getBoundingClientRect(),H=window.innerWidth,I=window.innerHeight;v+m.width>H&&(s.value.style.left=v-m.width+"px"),_+m.height>I&&(s.value.style.top=_-m.height+"px")}),ce(()=>{document.addEventListener("click",g),document.addEventListener("contextmenu",g)}),be(()=>{document.removeEventListener("click",g),document.removeEventListener("contextmenu",g)}),(v,_)=>(E(),ee(Ee,{to:"body"},[V.visible?(E(),P("div",{key:0,ref_key:"menuRef",ref:s,class:"context-menu",style:je({left:V.x+"px",top:V.y+"px"}),onClick:_[0]||(_[0]=$e(()=>{},["stop"]))},[(E(!0),P(de,null,ue(V.menuItems,m=>(E(),P("div",{key:m.key,class:N(["context-menu-item",{disabled:m.disabled,separator:m.separator}]),onClick:H=>u(m)},[m.icon?(E(),P("span",{key:0,innerHTML:m.icon,class:"menu-icon"},null,8,Je)):re("",!0),t("span",We,U(m.label),1),m.shortcut?(E(),P("span",Xe,U(m.shortcut),1)):re("",!0)],10,Ke))),128))],4)):re("",!0)]))}}),Ze=le(Ge,[["__scopeId","data-v-59ede832"]]),Ce=()=>`
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
    <path d="M3 7v6h6"></path>
    <path d="M21 17a9 9 0 00-9-9 9 9 0 00-6 2.3L3 13"></path>
  </svg>
`,we=()=>`
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
    <path d="M21 7v6h-6"></path>
    <path d="M3 17a9 9 0 019-9 9 9 0 016 2.3L21 13"></path>
  </svg>
`,Qe=()=>`
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
    <path d="M6 4h8a4 4 0 014 4 4 4 0 01-4 4H6z"></path>
    <path d="M6 12h9a4 4 0 014 4 4 4 0 01-4 4H6z"></path>
  </svg>
`,et=()=>`
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
    <line x1="19" y1="4" x2="10" y2="4"></line>
    <line x1="14" y1="20" x2="5" y2="20"></line>
    <line x1="15" y1="4" x2="9" y2="20"></line>
  </svg>
`,tt=()=>`
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
    <path d="M6 3v7a6 6 0 006 6 6 6 0 006-6V3"></path>
    <line x1="4" y1="21" x2="20" y2="21"></line>
  </svg>
`,nt=()=>`
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
    <path d="M16 4H9a3 3 0 00-3 3v0a3 3 0 003 3h6"></path>
    <path d="M8 20h7a3 3 0 003-3v0a3 3 0 00-3-3H8"></path>
    <line x1="4" y1="12" x2="20" y2="12"></line>
  </svg>
`,ot=()=>`
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
    <line x1="17" y1="10" x2="3" y2="10"></line>
    <line x1="21" y1="6" x2="3" y2="6"></line>
    <line x1="21" y1="14" x2="3" y2="14"></line>
    <line x1="17" y1="18" x2="3" y2="18"></line>
  </svg>
`,lt=()=>`
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
    <line x1="18" y1="10" x2="6" y2="10"></line>
    <line x1="21" y1="6" x2="3" y2="6"></line>
    <line x1="21" y1="14" x2="3" y2="14"></line>
    <line x1="18" y1="18" x2="6" y2="18"></line>
  </svg>
`,st=()=>`
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
    <line x1="21" y1="10" x2="7" y2="10"></line>
    <line x1="21" y1="6" x2="3" y2="6"></line>
    <line x1="21" y1="14" x2="3" y2="14"></line>
    <line x1="21" y1="18" x2="7" y2="18"></line>
  </svg>
`,at=()=>`
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
    <line x1="21" y1="10" x2="3" y2="10"></line>
    <line x1="21" y1="6" x2="3" y2="6"></line>
    <line x1="21" y1="14" x2="3" y2="14"></line>
    <line x1="21" y1="18" x2="3" y2="18"></line>
  </svg>
`,it=()=>`
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
    <line x1="8" y1="6" x2="21" y2="6"></line>
    <line x1="8" y1="12" x2="21" y2="12"></line>
    <line x1="8" y1="18" x2="21" y2="18"></line>
    <line x1="3" y1="6" x2="3.01" y2="6"></line>
    <line x1="3" y1="12" x2="3.01" y2="12"></line>
    <line x1="3" y1="18" x2="3.01" y2="18"></line>
  </svg>
`,rt=()=>`
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
    <line x1="10" y1="6" x2="21" y2="6"></line>
    <line x1="10" y1="12" x2="21" y2="12"></line>
    <line x1="10" y1="18" x2="21" y2="18"></line>
    <path d="M4 6h1v4"></path>
    <path d="M4 10h2"></path>
    <path d="M6 18H4c0-1 2-2 2-3s-1-1.5-2-1"></path>
  </svg>
`,dt=()=>`
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
    <polyline points="11 17 6 12 11 7"></polyline>
    <line x1="21" y1="12" x2="7" y2="12"></line>
    <line x1="21" y1="6" x2="3" y2="6"></line>
    <line x1="21" y1="18" x2="3" y2="18"></line>
  </svg>
`,ut=()=>`
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
    <polyline points="7 17 12 12 7 7"></polyline>
    <line x1="21" y1="12" x2="7" y2="12"></line>
    <line x1="21" y1="6" x2="3" y2="6"></line>
    <line x1="21" y1="18" x2="3" y2="18"></line>
  </svg>
`,ct=()=>`
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
    <path d="M10 13a5 5 0 007.54.54l3-3a5 5 0 00-7.07-7.07l-1.72 1.71"></path>
    <path d="M14 11a5 5 0 00-7.54-.54l-3 3a5 5 0 007.07 7.07l1.71-1.71"></path>
  </svg>
`,pt=()=>`
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
    <rect x="3" y="3" width="18" height="18" rx="2" ry="2"></rect>
    <circle cx="8.5" cy="8.5" r="1.5"></circle>
    <polyline points="21 15 16 10 5 21"></polyline>
  </svg>
`,mt=()=>`
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
    <rect x="3" y="3" width="18" height="18" rx="2" ry="2"></rect>
    <line x1="3" y1="9" x2="21" y2="9"></line>
    <line x1="3" y1="15" x2="21" y2="15"></line>
    <line x1="9" y1="3" x2="9" y2="21"></line>
    <line x1="15" y1="3" x2="15" y2="21"></line>
  </svg>
`,ke=()=>`
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
    <polyline points="16 18 22 12 16 6"></polyline>
    <polyline points="8 6 2 12 8 18"></polyline>
  </svg>
`,_e=()=>`
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
    <path d="M8 3H5a2 2 0 00-2 2v3m18 0V5a2 2 0 00-2-2h-3m0 18h3a2 2 0 002-2v-3M3 16v3a2 2 0 002 2h3"></path>
  </svg>
`,Te=()=>`
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
    <polyline points="3 6 5 6 21 6"></polyline>
    <path d="M19 6v14a2 2 0 01-2 2H7a2 2 0 01-2-2V6m3 0V4a2 2 0 012-2h4a2 2 0 012 2v2"></path>
    <line x1="10" y1="11" x2="10" y2="17"></line>
    <line x1="14" y1="11" x2="14" y2="17"></line>
  </svg>
`,vt=()=>`
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
    <circle cx="6" cy="6" r="3"></circle>
    <circle cx="6" cy="18" r="3"></circle>
    <line x1="20" y1="4" x2="8.12" y2="15.88"></line>
    <line x1="14.47" y1="14.48" x2="20" y2="20"></line>
    <line x1="8.12" y1="8.12" x2="12" y2="12"></line>
  </svg>
`,ft=()=>`
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
    <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
    <path d="M5 15H4a2 2 0 01-2-2V4a2 2 0 012-2h9a2 2 0 012 2v1"></path>
  </svg>
`,yt=()=>`
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
    <path d="M16 4h2a2 2 0 012 2v14a2 2 0 01-2 2H6a2 2 0 01-2-2V6a2 2 0 012-2h2"></path>
    <rect x="8" y="2" width="8" height="4" rx="1" ry="1"></rect>
  </svg>
`,bt={class:"editor-wrapper"},xt=["data-placeholder"],gt=oe({__name:"EditorContent",props:{modelValue:{},placeholder:{},canUndo:{type:Boolean},canRedo:{type:Boolean}},emits:["update:modelValue","undo","redo","removeFormat"],setup(V,{expose:i,emit:S}){const L=V,s=S,u=M(null);let g=null,v=null;const _=M(!1),m=M(0),H=M(0),I=M([{key:"undo",label:"撤销",icon:Ce(),shortcut:"Ctrl+Z",disabled:!L.canUndo,action:()=>s("undo")},{key:"redo",label:"重做",icon:we(),shortcut:"Ctrl+Y",disabled:!L.canRedo,action:()=>s("redo")},{key:"sep1",label:"",separator:!0},{key:"cut",label:"剪切",icon:vt(),shortcut:"Ctrl+X",action:()=>document.execCommand("cut")},{key:"copy",label:"复制",icon:ft(),shortcut:"Ctrl+C",action:()=>document.execCommand("copy")},{key:"paste",label:"粘贴",icon:yt(),shortcut:"Ctrl+V",action:()=>document.execCommand("paste")},{key:"sep2",label:"",separator:!0},{key:"removeFormat",label:"清除格式",icon:Te(),action:()=>s("removeFormat")}]),q=()=>{const r=window.getSelection();if(!r||r.rangeCount===0||!u.value)return;const x=r.getRangeAt(0);if(!u.value.contains(x.commonAncestorContainer)){v=null;return}v={node:x.startContainer,offset:x.startOffset}},z=()=>{if(!(!v||!u.value)){if(!u.value.contains(v.node)){v=null;return}try{const r=window.getSelection();if(!r)return;const x=document.createRange();x.setStart(v.node,v.offset),x.collapse(!0),r.removeAllRanges(),r.addRange(x)}catch{v=null}}},K=r=>{r.preventDefault(),m.value=r.clientX,H.value=r.clientY,I.value[0].disabled=!L.canUndo,I.value[1].disabled=!L.canRedo,_.value=!0},O=r=>{if(!u.value)return;u.value.focus(),z();const x=window.getSelection();if(!x)return;let n;if(x.rangeCount===0){n=document.createRange();const y=u.value.lastChild;y?n.setStartAfter(y):n.setStart(u.value,0),n.collapse(!0),x.addRange(n)}else n=x.getRangeAt(0);const e=document.createElement("span");e.className="template-variable",e.contentEditable="false",e.dataset.variable=r,e.textContent=r,n.deleteContents(),n.insertNode(e);const k=document.createRange();k.setStartAfter(e),k.collapse(!0),x.removeAllRanges(),x.addRange(k),s("update:modelValue",F())},A=/(\{\{\s*\.[a-zA-Z0-9_.]+\s*\}\})/g,J=r=>r.replace(A,'<span class="template-variable" contenteditable="false" data-variable="$1">$1</span>'),b=r=>r.replace(/<span class="template-variable"[^>]*>(.*?)<\/span>/g,"$1"),W=r=>{u.value&&(u.value.innerHTML=J(r))},F=()=>u.value?b(u.value.innerHTML):"",G=()=>{u.value&&(g=new MutationObserver(r=>{r.forEach(x=>{x.addedNodes.forEach(n=>{n.nodeType===Node.ELEMENT_NODE&&n.querySelectorAll(".template-variable").forEach(k=>{const y=k.dataset.variable;y&&k.textContent!==y&&(k.textContent=y)})})})}),g.observe(u.value,{childList:!0,subtree:!0,characterData:!0}))};ne(()=>L.modelValue,r=>{r!==F()&&W(r)},{immediate:!0});const Z=()=>{s("update:modelValue",F())},Q=()=>{var y,w;const r=window.getSelection();if(!r||r.rangeCount===0)return"";const x=r.getRangeAt(0);let n="",e=x.startContainer,k=x.startOffset;if(e.nodeType===Node.TEXT_NODE){n=((y=e.textContent)==null?void 0:y.slice(0,k))||"";let R=e.previousSibling;for(;R;)R.nodeType===Node.TEXT_NODE&&(n=R.textContent+n),R=R.previousSibling;let B=e.parentElement;for(;B&&B!==u.value;){let D=B.previousSibling;for(;D;)n+=D.textContent||"",D=D.previousSibling;B=B.parentElement}}else{const R=document.createTreeWalker(u.value,NodeFilter.SHOW_TEXT,null);let B;for(;(B=R.nextNode())&&!(B===e||e.contains(B));)n+=B.textContent||"";e.nodeType===Node.TEXT_NODE&&e===x.startContainer&&(n+=((w=e.textContent)==null?void 0:w.slice(0,k))||"")}return n},c=()=>{if(Q().endsWith("{{")){const x=window.getSelection();if(!x||x.rangeCount===0)return!1;const n=x.getRangeAt(0);n.setStart(n.startContainer,n.startOffset-2),n.deleteContents();const e=prompt("请输入变量名（如 .user.username）：");if(e){const k=`{{ ${e} }}`;O(k)}return!0}return!1},T=r=>{if(r.key==="Tab"){if(r.preventDefault(),c())return;document.execCommand("insertText",!1,"  ");return}if(r.ctrlKey||r.metaKey)switch(r.key.toLowerCase()){case"b":r.preventDefault(),document.execCommand("bold",!1);break;case"i":r.preventDefault(),document.execCommand("italic",!1);break;case"u":r.preventDefault(),document.execCommand("underline",!1);break}if(r.key==="Enter"&&!r.shiftKey){const x=window.getSelection();if(x&&x.rangeCount>0){const n=x.getRangeAt(0),e=n.startContainer;if(e.parentNode instanceof HTMLElement){const w=e.parentNode;if(w.tagName==="PRE"||w.tagName==="CODE")return}r.preventDefault();const k=document.createElement("p");k.innerHTML="<br>",n.deleteContents(),n.insertNode(k);const y=document.createRange();y.setStart(k,0),y.collapse(!0),x.removeAllRanges(),x.addRange(y)}}},C=r=>{var n;r.preventDefault();const x=((n=r.clipboardData)==null?void 0:n.getData("text/plain"))||"";document.execCommand("insertText",!1,x)},d=()=>{var r;(r=u.value)==null||r.focus()},o=()=>{q()},h=()=>{var r;(r=u.value)==null||r.focus()};return ce(()=>{u.value&&(W(L.modelValue),G(),u.value.addEventListener("contextmenu",K))}),be(()=>{g&&g.disconnect(),u.value&&u.value.removeEventListener("contextmenu",K)}),i({getContent:F,setContent:W,insertVariable:O,focus:()=>{var r;return(r=u.value)==null?void 0:r.focus()},getEditor:()=>u.value}),(r,x)=>(E(),P("div",bt,[t("div",{ref_key:"editorRef",ref:u,class:"editor-content",contenteditable:"true","data-placeholder":V.placeholder,onInput:Z,onKeydown:T,onPaste:C,onClick:d,onBlur:o,onFocus:h},null,40,xt),l(Ze,{visible:_.value,x:m.value,y:H.value,"menu-items":I.value,onClose:x[0]||(x[0]=n=>_.value=!1)},null,8,["visible","x","y","menu-items"])]))}}),ht=["rows"],kt=oe({__name:"EditorCodeView",props:{modelValue:{},rows:{}},emits:["update:modelValue"],setup(V,{expose:i,emit:S}){const L=V,s=S,u=M(null),g=M(L.modelValue);ne(()=>L.modelValue,m=>{m!==g.value&&(g.value=m)},{immediate:!0});const v=()=>{s("update:modelValue",g.value)},_=m=>{if(m.key==="Tab"){m.preventDefault();const H=u.value;if(!H)return;const I=H.selectionStart,q=H.selectionEnd,z=g.value;g.value=z.substring(0,I)+"  "+z.substring(q),s("update:modelValue",g.value),Ue(()=>{H.selectionStart=H.selectionEnd=I+2})}};return i({focus:()=>{var m;return(m=u.value)==null?void 0:m.focus()}}),(m,H)=>Oe((E(),P("textarea",{ref_key:"textareaRef",ref:u,"onUpdate:modelValue":H[0]||(H[0]=I=>g.value=I),class:"editor-code",rows:V.rows,onInput:v,onKeydown:_},null,40,ht)),[[Re,g.value]])}}),_t=le(kt,[["__scopeId","data-v-f938b6a3"]]),Ct={class:"variable-selector"},wt={class:"variable-icon"},Tt={class:"cloud-commands"},Mt=["title"],Vt=["onClick"],St={class:"variable-label"},Lt={class:"variable-code"},Ht=oe({__name:"VariableSelector",emits:["insert"],setup(V,{emit:i}){const S=i,L={用户信息:[{key:"user.id",label:"用户 ID",code:"{{ .user.id }}"},{key:"user.username",label:"用户名",code:"{{ .user.username }}"},{key:"user.email",label:"邮箱",code:"{{ .user.email }}"},{key:"user.qq",label:"QQ",code:"{{ .user.qq }}"}],订单信息:[{key:"order.no",label:"订单号",code:"{{ .order.no }}"},{key:"order.amount",label:"订单金额",code:"{{ .order.amount }}"}],"VPS 信息":[{key:"vps.name",label:"VPS 名称",code:"{{ .vps.name }}"},{key:"vps.ip",label:"IP 地址",code:"{{ .vps.ip }}"},{key:"vps.expire_at",label:"到期时间",code:"{{ .vps.expire_at }}"}],其他:[{key:"message",label:"消息",code:"{{ .message }}"},{key:"now",label:"当前时间",code:"{{ .now }}"}]},s=({key:u})=>{for(const g of Object.values(L)){const v=g.find(_=>_.key===u);if(v){S("insert",v.code);return}}};return(u,g)=>{const v=j("t-button"),_=j("t-popup");return E(),P("div",Ct,[l(_,{trigger:"click",placement:"bottom-left"},{content:a(()=>[t("div",Tt,[(E(),P(de,null,ue(L,(m,H)=>t("div",{key:H,title:H},[(E(!0),P(de,null,ue(m,I=>(E(),P("button",{type:"button",class:"cloud-command",key:I.key,onClick:q=>s({key:I.key})},[t("span",St,U(I.label),1),t("span",Lt,U(I.code),1)],8,Vt))),128))],8,Mt)),64))])]),default:a(()=>[l(v,{theme:"default",variant:"text",size:"small",class:"variable-btn"},{default:a(()=>[t("span",wt,U(),1),g[0]||(g[0]=t("span",null,"插入变量",-1))]),_:1})]),_:1})])}}}),It=le(Ht,[["__scopeId","data-v-5aaacce4"]]);function Et(V){const i=M([]),S=M(-1),L=50,s=()=>{if(!V.value)return;const c=V.value.innerHTML,T=u();S.value<i.value.length-1&&(i.value=i.value.slice(0,S.value+1)),!(i.value.length>0&&i.value[S.value].html===c)&&(i.value.push({html:c,selection:T}),i.value.length>L?i.value.shift():S.value++)},u=()=>{const c=window.getSelection();if(!c||c.rangeCount===0)return;const T=c.getRangeAt(0),C=v(T.startContainer),d=v(T.endContainer);return{startOffset:T.startOffset,endOffset:T.endOffset,startContainerPath:C,endContainerPath:d}},g=c=>{if(!V.value)return;const T=window.getSelection();if(!T)return;const C=_(V.value,c.startContainerPath),d=_(V.value,c.endContainerPath);if(!C||!d)return;const o=document.createRange();o.setStart(C,c.startOffset),o.setEnd(d,c.endOffset),T.removeAllRanges(),T.addRange(o)},v=c=>{const T=[];let C=c;for(;C&&C!==V.value;){const d=C.parentNode;if(!d)break;const h=Array.from(d.childNodes).indexOf(C);T.unshift(h),C=d}return T},_=(c,T)=>{let C=c;for(const d of T)if(C.childNodes[d])C=C.childNodes[d];else return null;return C},m=(c,T=null)=>{var C;document.execCommand(c,!1,T),(C=V.value)==null||C.focus()};return{formatInline:c=>{s(),m(c)},formatBlock:c=>{s(),m("formatBlock",c)},insertList:c=>{s(),m(c==="ordered"?"insertOrderedList":"insertUnorderedList")},changeAlignment:c=>{s(),m(`justify${c.charAt(0).toUpperCase()+c.slice(1)}`)},indent:()=>{s(),m("indent")},outdent:()=>{s(),m("outdent")},insertLink:(c,T)=>{s(),T?m("insertHTML",`<a href="${c}">${T}</a>`):m("createLink",c)},insertImage:(c,T="")=>{var C;if(s(),m("insertImage",c),T){const d=(C=V.value)==null?void 0:C.querySelector("img:last-child");d&&(d.alt=T)}},insertTable:(c,T)=>{s();let C='<table style="border-collapse: collapse; width: 100%;">';for(let d=0;d<c;d++){C+="<tr>";for(let o=0;o<T;o++){const h=d===0?"th":"td";C+=`<${h} style="border: 1px solid #ccc; padding: 8px; text-align: left;"></${h}>`}C+="</tr>"}C+="</table><p><br></p>",m("insertHTML",C)},removeFormat:()=>{s(),m("removeFormat")},undo:()=>{if(S.value>0){S.value--;const c=i.value[S.value];V.value&&(V.value.innerHTML=c.html,c.selection&&g(c.selection))}},redo:()=>{if(S.value<i.value.length-1){S.value++;const c=i.value[S.value];V.value&&(V.value.innerHTML=c.html,c.selection&&g(c.selection))}},queryCommandState:c=>document.queryCommandState(c),initHistory:()=>{V.value&&s()},saveToHistory:s,canUndo:()=>S.value>0,canRedo:()=>S.value<i.value.length-1}}const $t={key:0,class:"editor-toolbar"},jt={class:"toolbar-group"},Ot=["disabled"],Rt=["innerHTML"],Ut=["disabled"],Bt=["innerHTML"],Pt={class:"toolbar-group"},zt={class:"toolbar-group"},Nt=["innerHTML"],At=["innerHTML"],Dt=["innerHTML"],qt=["innerHTML"],Ft={class:"toolbar-group"},Yt=["innerHTML"],Kt=["innerHTML"],Jt=["innerHTML"],Wt=["innerHTML"],Xt={class:"toolbar-group"},Gt=["innerHTML"],Zt=["innerHTML"],Qt={class:"toolbar-group"},en=["innerHTML"],tn=["innerHTML"],nn={class:"toolbar-group"},on=["innerHTML"],ln=["innerHTML"],sn={class:"toolbar-group"},an=["innerHTML"],rn={class:"toolbar-group"},dn=["innerHTML"],un={class:"toolbar-group"},cn={class:"toolbar-group",style:{"margin-left":"auto","border-right":"none"}},pn=["innerHTML"],mn=["innerHTML"],vn={key:1,class:"editor-toolbar"},fn={class:"toolbar-group",style:{"margin-left":"auto","border-right":"none"}},yn=["innerHTML"],bn=["innerHTML"],xn={class:"editor-container"},gn=oe({__name:"RichTextEditor",props:{modelValue:{},height:{},rows:{}},emits:["update:modelValue"],setup(V,{expose:i,emit:S}){const L=V,s=S,u=M(null),g=M(null),v=M(!1),_=M("rich"),m=M(!1),H=M(!1),I=M(!1),q=M(!1),z=M("left"),K=M(!1),O=M(!1),A=M(L.modelValue),J=()=>{var d;return((d=u.value)==null?void 0:d.getEditor())||null},b=Et(g);ne(()=>L.modelValue,d=>{A.value=d}),ne(A,d=>{s("update:modelValue",d)});const W=()=>{const d=/<\/?[a-z][\s\S]*>/i.test(String(A.value||""));_.value="rich"},F=()=>{const d=prompt("请输入链接地址：");if(d){const o=prompt("请输入链接文本（可选）：",d);b.insertLink(d,o||void 0)}},G=()=>{const d=prompt("请输入图片地址：");if(d){const o=prompt("请输入图片描述（可选）：")||"";b.insertImage(d,o)}},Z=()=>{const d=parseInt(prompt("请输入行数：","3")||"3",10),o=parseInt(prompt("请输入列数：","3")||"3",10);d>0&&o>0&&d<=20&&o<=20?b.insertTable(d,o):alert("请输入有效的行数和列数（1-20）")},Q=d=>{var o;(o=u.value)==null||o.insertVariable(d)},c=()=>{m.value=document.queryCommandState("bold"),H.value=document.queryCommandState("italic"),I.value=document.queryCommandState("underline"),q.value=document.queryCommandState("strikeThrough"),document.queryCommandState("justifyLeft")?z.value="left":document.queryCommandState("justifyCenter")?z.value="center":document.queryCommandState("justifyRight")?z.value="right":document.queryCommandState("justifyFull")&&(z.value="justify"),K.value=document.queryCommandState("insertUnorderedList"),O.value=document.queryCommandState("insertOrderedList")},T=()=>{_.value==="rich"&&c()},C=d=>{d.key==="Escape"&&v.value&&(v.value=!1),(d.ctrlKey||d.metaKey)&&d.shiftKey&&d.key==="S"&&(d.preventDefault(),_.value=_.value==="rich"?"code":"rich")};return ce(()=>{W(),setTimeout(()=>{g.value=J(),g.value&&b.initHistory()},100),document.addEventListener("keydown",C),document.addEventListener("selectionchange",T),c()}),be(()=>{document.removeEventListener("keydown",C),document.removeEventListener("selectionchange",T)}),i({focus:()=>{u.value&&u.value.focus()},getContent:()=>{var d;return((d=u.value)==null?void 0:d.getContent())||""},setContent:d=>{var o;return(o=u.value)==null?void 0:o.setContent(d)}}),(d,o)=>(E(),P("div",{class:N(["rich-text-editor",{fullscreen:v.value}])},[_.value==="rich"?(E(),P("div",$t,[t("div",jt,[t("button",{disabled:!p(b).canUndo(),onClick:o[0]||(o[0]=(...h)=>p(b).undo&&p(b).undo(...h)),title:"撤销 (Ctrl+Z)",class:N({disabled:!p(b).canUndo()})},[t("span",{innerHTML:p(Ce)()},null,8,Rt)],10,Ot),t("button",{disabled:!p(b).canRedo(),onClick:o[1]||(o[1]=(...h)=>p(b).redo&&p(b).redo(...h)),title:"重做 (Ctrl+Y)",class:N({disabled:!p(b).canRedo()})},[t("span",{innerHTML:p(we)()},null,8,Bt)],10,Ut)]),t("div",Pt,[t("select",{onChange:o[2]||(o[2]=h=>p(b).formatBlock(h.target.value))},[...o[22]||(o[22]=[Be('<option value="p" data-v-f44ea9dd>段落</option><option value="h1" data-v-f44ea9dd>标题 1</option><option value="h2" data-v-f44ea9dd>标题 2</option><option value="h3" data-v-f44ea9dd>标题 3</option><option value="blockquote" data-v-f44ea9dd>引用</option>',5)])],32)]),t("div",zt,[t("button",{onClick:o[3]||(o[3]=h=>p(b).formatInline("bold")),title:"加粗 (Ctrl+B)",class:N({active:m.value})},[t("span",{innerHTML:p(Qe)()},null,8,Nt)],2),t("button",{onClick:o[4]||(o[4]=h=>p(b).formatInline("italic")),title:"斜体 (Ctrl+I)",class:N({active:H.value})},[t("span",{innerHTML:p(et)()},null,8,At)],2),t("button",{onClick:o[5]||(o[5]=h=>p(b).formatInline("underline")),title:"下划线 (Ctrl+U)",class:N({active:I.value})},[t("span",{innerHTML:p(tt)()},null,8,Dt)],2),t("button",{onClick:o[6]||(o[6]=h=>p(b).formatInline("strikeThrough")),title:"删除线",class:N({active:q.value})},[t("span",{innerHTML:p(nt)()},null,8,qt)],2)]),t("div",Ft,[t("button",{onClick:o[7]||(o[7]=h=>p(b).changeAlignment("left")),title:"左对齐",class:N({active:z.value==="left"})},[t("span",{innerHTML:p(ot)()},null,8,Yt)],2),t("button",{onClick:o[8]||(o[8]=h=>p(b).changeAlignment("center")),title:"居中",class:N({active:z.value==="center"})},[t("span",{innerHTML:p(lt)()},null,8,Kt)],2),t("button",{onClick:o[9]||(o[9]=h=>p(b).changeAlignment("right")),title:"右对齐",class:N({active:z.value==="right"})},[t("span",{innerHTML:p(st)()},null,8,Jt)],2),t("button",{onClick:o[10]||(o[10]=h=>p(b).changeAlignment("justify")),title:"两端对齐",class:N({active:z.value==="justify"})},[t("span",{innerHTML:p(at)()},null,8,Wt)],2)]),t("div",Xt,[t("button",{onClick:o[11]||(o[11]=h=>p(b).insertList("unordered")),title:"无序列表",class:N({active:K.value})},[t("span",{innerHTML:p(it)()},null,8,Gt)],2),t("button",{onClick:o[12]||(o[12]=h=>p(b).insertList("ordered")),title:"有序列表",class:N({active:O.value})},[t("span",{innerHTML:p(rt)()},null,8,Zt)],2)]),t("div",Qt,[t("button",{onClick:o[13]||(o[13]=h=>p(b).outdent()),title:"减少缩进"},[t("span",{innerHTML:p(ut)()},null,8,en)]),t("button",{onClick:o[14]||(o[14]=h=>p(b).indent()),title:"增加缩进"},[t("span",{innerHTML:p(dt)()},null,8,tn)])]),t("div",nn,[t("button",{onClick:F,title:"插入链接"},[t("span",{innerHTML:p(ct)()},null,8,on)]),t("button",{onClick:G,title:"插入图片"},[t("span",{innerHTML:p(pt)()},null,8,ln)])]),t("div",sn,[t("button",{onClick:Z,title:"插入表格"},[t("span",{innerHTML:p(mt)()},null,8,an)])]),t("div",rn,[t("button",{onClick:o[15]||(o[15]=h=>p(b).removeFormat()),title:"清除格式"},[t("span",{innerHTML:p(Te)()},null,8,dn)])]),t("div",un,[l(It,{onInsert:Q})]),t("div",cn,[t("button",{onClick:o[16]||(o[16]=h=>_.value="code"),title:"切换到 HTML 模式",class:N({active:_.value==="code"})},[t("span",{innerHTML:p(ke)()},null,8,pn)],2),t("button",{onClick:o[17]||(o[17]=h=>v.value=!v.value),title:"全屏"},[t("span",{innerHTML:p(_e)()},null,8,mn)])])])):(E(),P("div",vn,[t("div",fn,[t("button",{onClick:o[18]||(o[18]=h=>_.value="rich"),title:"切换到可视化模式",class:N({active:_.value==="code"})},[t("span",{innerHTML:p(ke)()},null,8,yn)],2),t("button",{onClick:o[19]||(o[19]=h=>v.value=!v.value),title:"全屏"},[t("span",{innerHTML:p(_e)()},null,8,bn)])])])),t("div",xn,[_.value==="rich"?(E(),ee(gt,{key:0,ref_key:"contentRef",ref:u,modelValue:A.value,"onUpdate:modelValue":o[20]||(o[20]=h=>A.value=h),placeholder:"在此输入内容...","can-undo":p(b).canUndo(),"can-redo":p(b).canRedo(),onUndo:p(b).undo,onRedo:p(b).redo,onRemoveFormat:p(b).removeFormat},null,8,["modelValue","can-undo","can-redo","onUndo","onRedo","onRemoveFormat"])):(E(),ee(_t,{key:1,modelValue:A.value,"onUpdate:modelValue":o[21]||(o[21]=h=>A.value=h),rows:V.rows},null,8,["modelValue","rows"]))])],2))}}),hn=le(gn,[["__scopeId","data-v-f44ea9dd"]]),kn={class:"page"},_n={class:"page-header"},Cn={class:"page-header-actions"},wn={class:"test-row"},Tn={class:"page-header",style:{"margin-bottom":"12px"}},Mn={class:"template-toolbar"},Vn={class:"template-vars"},Sn={style:{"margin-top":"12px"}},Ln={class:"mock-data"},Hn={class:"test-row"},In={class:"preview-block"},En={class:"preview-subject"},$n={class:"preview-block"},jn=["srcdoc"],On={key:1,class:"preview-text"},Rn={class:"mock-data"},Un={__name:"Email",setup(V){const i=ve({smtp_host:"",smtp_port:"",smtp_user:"",smtp_pass:"",smtp_from:"",smtp_enabled:!1,email_enabled:!1,email_expire_enabled:!1,expire_reminder_days:7}),S=M([]),L=M(!1),s=ve({id:null,name:"",subject:"",body:"",enabled:!0}),u=M(""),g=M(""),v=M(!1),_=M(""),m=M(""),H=M(!1),I=M(null),q=[{title:"模板 ID",dataIndex:"id",key:"id"},{title:"名称",dataIndex:"name",key:"name"},{title:"主题",dataIndex:"subject",key:"subject"},{title:"启用",dataIndex:"enabled",key:"enabled"},{title:"操作",key:"action"}],z=[{key:"provision_success",label:"开通成功 (provision_success)",subject:"VPS Provisioned: Order {{.order.no}}",body:`<!DOCTYPE html>
<html>
<body style="margin:0; padding:24px; background:#f4f6fb; font-family: Arial, sans-serif; color:#1f2329;">
  <div style="max-width:640px; margin:0 auto;">
    <div style="font-size:12px; color:#6b7280;">Provision Notice</div>
    <div style="font-size:20px; font-weight:700;">VPS Provisioned</div>
    <div style="height:12px;"></div>
    <div style="background:#ffffff; border-radius:12px; box-shadow:0 8px 20px rgba(15,23,42,0.08); padding:24px;">
      <div style="display:inline-block; padding:6px 10px; background:#eef2ff; color:#4338ca; border-radius:999px; font-size:12px; font-weight:600;">Active</div>
      <h2 style="margin:12px 0 8px; font-size:18px;">Hi {{.user.username}},</h2>
      <p style="margin:0 0 12px;">Your VPS for order <strong>{{.order.no}}</strong> is now active.</p>
      <div style="background:#f8fafc; border-radius:10px; padding:12px;">
        <div style="font-size:12px; color:#6b7280;">Next step</div>
        <div style="font-size:14px; font-weight:600; padding-top:4px;">Log in to the console to manage your instance.</div>
      </div>
      <p style="margin:16px 0 0; font-size:13px; color:#6b7280;">If you have any questions, reply to this email.</p>
    </div>
    <div style="padding-top:12px; font-size:12px; color:#94a3b8;">This is an automated message.</div>
  </div>
</body>
</html>`},{key:"expire_reminder",label:"到期提醒 (expire_reminder)",subject:"VPS Expiration Reminder: {{.vps.name}}",body:`<!DOCTYPE html>
<html>
<body style="margin:0; padding:24px; background:#fff7ed; font-family: Arial, sans-serif; color:#1f2329;">
  <div style="max-width:640px; margin:0 auto;">
    <div style="font-size:12px; color:#9a3412;">Reminder</div>
    <div style="font-size:20px; font-weight:700;">VPS Expiration Alert</div>
    <div style="height:12px;"></div>
    <div style="background:#ffffff; border-radius:12px; box-shadow:0 8px 20px rgba(180,83,9,0.08); padding:24px;">
      <div style="display:inline-block; padding:6px 10px; background:#ffedd5; color:#9a3412; border-radius:999px; font-size:12px; font-weight:600;">Action Required</div>
      <h2 style="margin:12px 0 8px; font-size:18px;">Hi {{.user.username}},</h2>
      <p style="margin:0 0 12px;">Your VPS <strong>{{.vps.name}}</strong> will expire on <strong>{{.vps.expire_at}}</strong>.</p>
      <div style="background:#fff7ed; border-radius:10px; padding:12px;">
        <div style="font-size:12px; color:#9a3412;">Recommendation</div>
        <div style="font-size:14px; font-weight:600; padding-top:4px;">Renew early to avoid service interruption.</div>
      </div>
      <p style="margin:16px 0 0; font-size:13px; color:#9a3412;">If you have questions, contact support.</p>
    </div>
    <div style="padding-top:12px; font-size:12px; color:#c2410c;">This is an automated message.</div>
  </div>
</body>
</html>`},{key:"order_approved",label:"订单通过 (order_approved)",subject:"Order Approved: {{.order.no}}",body:`<!DOCTYPE html>
<html>
<body style="margin:0; padding:24px; background:#ecfeff; font-family: Arial, sans-serif; color:#1f2329;">
  <div style="max-width:640px; margin:0 auto;">
    <div style="font-size:12px; color:#0e7490;">Order Update</div>
    <div style="font-size:20px; font-weight:700;">Order Approved</div>
    <div style="height:12px;"></div>
    <div style="background:#ffffff; border-radius:12px; box-shadow:0 8px 20px rgba(14,116,144,0.08); padding:24px;">
      <div style="display:inline-block; padding:6px 10px; background:#cffafe; color:#0e7490; border-radius:999px; font-size:12px; font-weight:600;">Approved</div>
      <h2 style="margin:12px 0 8px; font-size:18px;">Hi {{.user.username}},</h2>
      <p style="margin:0 0 12px;">Your order <strong>{{.order.no}}</strong> has been approved.</p>
      <div style="background:#f0fdfa; border-radius:10px; padding:12px; font-size:14px;">
        {{.message}}
      </div>
      <p style="margin:16px 0 0; font-size:13px; color:#0e7490;">You will receive another email when provisioning is complete.</p>
    </div>
    <div style="padding-top:12px; font-size:12px; color:#0891b2;">This is an automated message.</div>
  </div>
</body>
</html>`},{key:"order_rejected",label:"订单驳回 (order_rejected)",subject:"Order Rejected: {{.order.no}}",body:`<!DOCTYPE html>
<html>
<body style="margin:0; padding:24px; background:#fef2f2; font-family: Arial, sans-serif; color:#1f2329;">
  <div style="max-width:640px; margin:0 auto;">
    <div style="font-size:12px; color:#b91c1c;">Order Update</div>
    <div style="font-size:20px; font-weight:700;">Order Rejected</div>
    <div style="height:12px;"></div>
    <div style="background:#ffffff; border-radius:12px; box-shadow:0 8px 20px rgba(185,28,28,0.08); padding:24px;">
      <div style="display:inline-block; padding:6px 10px; background:#fee2e2; color:#b91c1c; border-radius:999px; font-size:12px; font-weight:600;">Rejected</div>
      <h2 style="margin:12px 0 8px; font-size:18px;">Hi {{.user.username}},</h2>
      <p style="margin:0 0 12px;">Your order <strong>{{.order.no}}</strong> has been rejected.</p>
      <div style="background:#fef2f2; border-radius:10px; padding:12px; font-size:14px;">
        Reason: {{.message}}
      </div>
      <p style="margin:16px 0 0; font-size:13px; color:#b91c1c;">You can reply to this email if you need help.</p>
    </div>
    <div style="padding-top:12px; font-size:12px; color:#ef4444;">This is an automated message.</div>
  </div>
</body>
</html>`}],K=z.map(n=>({key:n.key,label:n.label})),O=ve({user:{id:1001,username:"demo_user",email:"demo@example.com",qq:"123456"},order:{no:"ORD-20240501-0001"},vps:{name:"vps-001",expire_at:"2024-12-31"},message:"This is a mock message.",now:""}),A=Pe(()=>JSON.stringify(O,null,2)),J=()=>{O.now=new Date().toISOString()},b=n=>/<\/?[a-z][\s\S]*>/i.test(String(n||"")),W=(n,e)=>e.split(".").reduce((k,y)=>k&&k[y]!==void 0?k[y]:void 0,n),F=n=>n?String(n).replace(/{{\s*\.([a-zA-Z0-9_.]+)\s*}}/g,(k,y)=>{const w=W(O,y);return w==null?"":String(w)}):"",G=()=>{const n=z.find(e=>e.key===I.value);if(!n){Y.warning("请选择默认模板");return}s.name||(s.name=n.key),s.subject=n.subject,s.body=n.body},Z=()=>{he.info({title:"编辑器使用帮助",width:600,content:`
      <div style="line-height: 1.8;">
        <h4>编辑模式切换</h4>
        <p>点击工具栏右上角的 <code>&lt;/&gt;</code> 按钮可在可视化模式和 HTML 源码模式之间切换。</p>

        <h4>插入模板变量</h4>
        <p>点击工具栏的 <code>插入变量</code> 按钮，从下拉菜单中选择要插入的变量（如 {{.user.username}}）。</p>

        <h4>模板变量保护</h4>
        <p>插入的变量会被自动保护，整体可删除但不可修改内容。变量会以渐变色背景显示。</p>

        <h4>快捷键</h4>
        <ul>
          <li><code>Ctrl+B</code> - 加粗</li>
          <li><code>Ctrl+I</code> - 斜体</li>
          <li><code>Ctrl+U</code> - 下划线</li>
          <li><code>Ctrl+Z</code> - 撤销</li>
          <li><code>Ctrl+Y</code> - 重做</li>
          <li><code>Ctrl+Shift+S</code> - 切换编辑模式</li>
          <li><code>Esc</code> - 退出全屏</li>
        </ul>

        <h4>右键菜单</h4>
        <p>在编辑器中右键可快速访问撤销、重做、剪切、复制、粘贴和清除格式等功能。</p>
      </div>
    `})},Q=()=>{J(),_.value=F(s.subject)||"(无主题)",m.value=F(s.body)||"(无内容)",H.value=b(m.value),v.value=!0},c=async()=>{if(!u.value){Y.error("请输入测试收件人");return}if(!s.body){Y.error("模板内容不能为空");return}J();const n=JSON.parse(JSON.stringify(O));await ye({to:u.value,subject:s.subject,body:s.body,variables:n,html:b(s.body)}),Y.success("已发送测试邮件")},T=async()=>{if(!g.value){Y.error("请输入接收人邮箱");return}J();const n=JSON.parse(JSON.stringify(O)),e=S.value.find(k=>k.enabled??k.Enabled);e!=null&&e.name||e!=null&&e.Name?await ye({to:g.value,template_name:e.name??e.Name,variables:n}):await ye({to:g.value,subject:"SMTP Test",body:"如果您收到此邮件，则说明邮箱成功配置！",variables:n,html:!1}),Y.success("测试邮件已发送")},C=async()=>{var te;const[n,e]=await Promise.all([Fe(),Ye()]),k=((te=n.data)==null?void 0:te.items)||[],y=new Map(k.map(X=>[X.key??X.Key,X.value??X.Value??X.ValueJSON])),w=e.data||{},R=w.host??y.get("smtp_host"),B=w.port??y.get("smtp_port"),D=w.user??y.get("smtp_user"),pe=w.pass??y.get("smtp_pass"),se=w.from??y.get("smtp_from");i.smtp_host=R||"",i.smtp_port=B||"",i.smtp_user=D||"",i.smtp_pass=pe||"",i.smtp_from=se||"";const ae=y.get("smtp_enabled")==="true"||y.get("smtp_enabled")===!0;i.smtp_enabled=w.enabled!==void 0&&w.enabled!==null?w.enabled:ae,i.email_enabled=y.get("email_enabled")==="true"||y.get("email_enabled")===!0,i.email_expire_enabled=y.get("email_expire_enabled")==="true"||y.get("email_expire_enabled")===!0,i.expire_reminder_days=Number(y.get("expire_reminder_days")||7)},d=async()=>{await ze({host:i.smtp_host,port:i.smtp_port,user:i.smtp_user,pass:i.smtp_pass,from:i.smtp_from,enabled:i.smtp_enabled}),await fe({key:"email_enabled",value:String(i.email_enabled)}),await fe({key:"email_expire_enabled",value:String(i.email_expire_enabled)}),await fe({key:"expire_reminder_days",value:String(i.expire_reminder_days)}),Y.success("已保存配置")},o=async()=>{var e;const n=await De();S.value=((e=n.data)==null?void 0:e.items)||[]},h=n=>{var e;console.log("[DEBUG] openTemplate 被调用",{record:n,timestamp:new Date().toISOString()}),n?(s.id=n.id??n.ID??null,s.name=n.name??n.Name??"",s.subject=n.subject??n.Subject??"",s.body=n.body??n.Body??n.content??n.Content??"",s.enabled=n.enabled??n.Enabled??!0):Object.assign(s,{id:null,name:"",subject:"",body:"",enabled:!0}),I.value=null,u.value="",console.log("[DEBUG] 准备打开 Modal",{templateOpen:L.value,bodyLength:(e=s.body)==null?void 0:e.length}),L.value=!0},r=async()=>{const n={name:s.name,subject:s.subject,body:s.body,enabled:s.enabled};s.id?await Ne(s.id,n):await Ae(n),Y.success("模板已保存"),L.value=!1,o()},x=n=>{he.confirm({title:"确认删除该模板?",onOk:async()=>{await qe(n.id),Y.success("已删除"),o()}})};return ce(()=>{C(),o()}),(n,e)=>{const k=j("t-button"),y=j("t-input"),w=j("t-form-item"),R=j("t-col"),B=j("t-row"),D=j("t-switch"),pe=j("t-input-number"),se=j("t-divider"),ae=j("t-form"),te=j("t-card"),X=j("cloud-tag"),me=j("t-space"),Me=j("cloud-table"),Ve=j("t-option"),Se=j("t-select"),Le=j("cloud-alert"),xe=j("t-collapse-panel"),He=j("t-collapse"),ge=j("t-dialog");return E(),P("div",kn,[t("div",_n,[e[19]||(e[19]=t("div",null,[t("div",{class:"page-title"},"邮件与模板"),t("div",{class:"subtle"},"SMTP 配置与模板管理")],-1)),t("div",Cn,[l(k,{theme:"primary",variant:"base",onClick:d},{default:a(()=>[...e[18]||(e[18]=[$("保存配置",-1)])]),_:1})])]),l(te,{class:"card"},{default:a(()=>[l(ae,{data:{},"label-align":"top"},{default:a(()=>[l(B,{gutter:12},{default:a(()=>[l(R,{xs:12,sm:6},{default:a(()=>[l(w,{label:"SMTP Host"},{default:a(()=>[l(y,{modelValue:i.smtp_host,"onUpdate:modelValue":e[0]||(e[0]=f=>i.smtp_host=f)},null,8,["modelValue"])]),_:1})]),_:1}),l(R,{xs:12,sm:6},{default:a(()=>[l(w,{label:"SMTP Port"},{default:a(()=>[l(y,{modelValue:i.smtp_port,"onUpdate:modelValue":e[1]||(e[1]=f=>i.smtp_port=f)},null,8,["modelValue"])]),_:1})]),_:1})]),_:1}),l(B,{gutter:12},{default:a(()=>[l(R,{xs:12,sm:6},{default:a(()=>[l(w,{label:"SMTP User"},{default:a(()=>[l(y,{modelValue:i.smtp_user,"onUpdate:modelValue":e[2]||(e[2]=f=>i.smtp_user=f)},null,8,["modelValue"])]),_:1})]),_:1}),l(R,{xs:12,sm:6},{default:a(()=>[l(w,{label:"SMTP Pass"},{default:a(()=>[l(y,{modelValue:i.smtp_pass,"onUpdate:modelValue":e[3]||(e[3]=f=>i.smtp_pass=f)},null,8,["modelValue"])]),_:1})]),_:1})]),_:1}),l(w,{label:"SMTP From"},{default:a(()=>[l(y,{modelValue:i.smtp_from,"onUpdate:modelValue":e[4]||(e[4]=f=>i.smtp_from=f)},null,8,["modelValue"])]),_:1}),l(B,{gutter:12},{default:a(()=>[l(R,{xs:12,sm:6},{default:a(()=>[l(w,{label:"启用 SMTP"},{default:a(()=>[l(D,{modelValue:i.smtp_enabled,"onUpdate:modelValue":e[5]||(e[5]=f=>i.smtp_enabled=f)},null,8,["modelValue"])]),_:1})]),_:1}),l(R,{xs:12,sm:6},{default:a(()=>[l(w,{label:"启用邮件"},{default:a(()=>[l(D,{modelValue:i.email_enabled,"onUpdate:modelValue":e[6]||(e[6]=f=>i.email_enabled=f)},null,8,["modelValue"])]),_:1})]),_:1})]),_:1}),l(B,{gutter:12},{default:a(()=>[l(R,{xs:12,sm:6},{default:a(()=>[l(w,{label:"到期提醒邮件"},{default:a(()=>[l(D,{modelValue:i.email_expire_enabled,"onUpdate:modelValue":e[7]||(e[7]=f=>i.email_expire_enabled=f)},null,8,["modelValue"])]),_:1})]),_:1}),l(R,{xs:12,sm:6},{default:a(()=>[l(w,{label:"到期提醒天数"},{default:a(()=>[l(pe,{theme:"normal",modelValue:i.expire_reminder_days,"onUpdate:modelValue":e[8]||(e[8]=f=>i.expire_reminder_days=f),min:1},null,8,["modelValue"])]),_:1})]),_:1})]),_:1}),l(se),l(w,{label:"SMTP 测试"},{default:a(()=>[t("div",wn,[l(y,{modelValue:g.value,"onUpdate:modelValue":e[9]||(e[9]=f=>g.value=f),placeholder:"接收人邮箱"},null,8,["modelValue"]),l(k,{theme:"primary",variant:"base",onClick:T},{default:a(()=>[...e[20]||(e[20]=[$("测试发送",-1)])]),_:1})]),e[21]||(e[21]=t("div",{class:"subtle",style:{"margin-top":"6px"}}," 未启用模板时将发送默认文案；如有启用模板，将优先发送列表中的第一个启用模板。 ",-1))]),_:1})]),_:1})]),_:1}),l(te,{class:"card",style:{"margin-top":"16px"}},{default:a(()=>[t("div",Tn,[e[23]||(e[23]=t("div",{class:"section-title"},"邮件模板",-1)),l(k,{theme:"primary",variant:"base",onClick:h},{default:a(()=>[...e[22]||(e[22]=[$("新增模板",-1)])]),_:1})]),l(Me,{columns:q,"data-source":S.value,"row-key":"id",pagination:!1},{bodyCell:a(({column:f,record:ie})=>[f.key==="enabled"?(E(),ee(X,{key:0,color:ie.enabled?"green":"red"},{default:a(()=>[$(U(ie.enabled?"启用":"停用"),1)]),_:2},1032,["color"])):f.key==="action"?(E(),ee(me,{key:1},{default:a(()=>[l(k,{theme:"default",variant:"outline",size:"small",onClick:Ie=>h(ie)},{default:a(()=>[...e[24]||(e[24]=[$("编辑",-1)])]),_:1},8,["onClick"]),l(k,{theme:"danger",variant:"outline",size:"small",onClick:Ie=>x(ie)},{default:a(()=>[...e[25]||(e[25]=[$("删除",-1)])]),_:1},8,["onClick"])]),_:2},1024)):re("",!0)]),_:1},8,["data-source"])]),_:1}),l(ge,{visible:L.value,"onUpdate:visible":e[16]||(e[16]=f=>L.value=f),header:"邮件模板",width:"80vw",style:{maxWidth:"1000px"},onConfirm:r},{default:a(()=>[l(ae,{data:{},"label-align":"top"},{default:a(()=>[t("div",Mn,[l(me,null,{default:a(()=>[l(Se,{modelValue:I.value,"onUpdate:modelValue":e[10]||(e[10]=f=>I.value=f),clearable:"",placeholder:"默认模板",style:{width:"220px"}},{default:a(()=>[(E(!0),P(de,null,ue(p(K),f=>(E(),ee(Ve,{key:f.key,value:f.key,label:f.label},{default:a(()=>[$(U(f.label),1)]),_:2},1032,["value","label"]))),128))]),_:1},8,["modelValue"]),l(k,{theme:"default",variant:"outline",onClick:G},{default:a(()=>[...e[26]||(e[26]=[$("填充默认",-1)])]),_:1})]),_:1}),l(me,null,{default:a(()=>[l(k,{theme:"default",variant:"outline",onClick:Q},{default:a(()=>[...e[27]||(e[27]=[$("预览",-1)])]),_:1}),l(k,{theme:"primary",variant:"text",size:"small",onClick:Z},{icon:a(()=>[...e[28]||(e[28]=[t("span",{style:{"font-size":"14px"}},"?",-1)])]),default:a(()=>[e[29]||(e[29]=$(" 帮助 ",-1))]),_:1})]),_:1})]),l(B,{gutter:12},{default:a(()=>[l(R,{xs:12,sm:8},{default:a(()=>[l(w,{label:"名称"},{default:a(()=>[l(y,{modelValue:s.name,"onUpdate:modelValue":e[11]||(e[11]=f=>s.name=f)},null,8,["modelValue"])]),_:1})]),_:1}),l(R,{xs:12,sm:4},{default:a(()=>[l(w,{label:"启用"},{default:a(()=>[l(D,{modelValue:s.enabled,"onUpdate:modelValue":e[12]||(e[12]=f=>s.enabled=f)},null,8,["modelValue"])]),_:1})]),_:1})]),_:1}),l(w,{label:"主题"},{default:a(()=>[l(y,{modelValue:s.subject,"onUpdate:modelValue":e[13]||(e[13]=f=>s.subject=f)},null,8,["modelValue"])]),_:1}),l(w,{label:"内容"},{default:a(()=>[e[30]||(e[30]=t("div",{class:"editor-hint"},[t("span",null,[$("提示：点击工具栏的 "),t("span",{style:{"font-family":"monospace",background:"#f0f0f0",padding:"2px 6px","border-radius":"3px"}},"</>"),$(" 按钮切换可视化/HTML 模式")])],-1)),l(hn,{modelValue:s.body,"onUpdate:modelValue":e[14]||(e[14]=f=>s.body=f),height:400},null,8,["modelValue"])]),_:1}),l(He,{borderless:""},{default:a(()=>[l(xe,{value:"vars",header:"模板变量与 Mock 数据"},{default:a(()=>[l(Le,{type:"info","show-icon":""},{message:a(()=>[...e[31]||(e[31]=[$("变量示例",-1)])]),description:a(()=>[t("div",Vn,[t("div",null,[e[32]||(e[32]=t("code",null,"{{ .user.id }}",-1)),$("："+U(O.user.id),1)]),t("div",null,[e[33]||(e[33]=t("code",null,"{{ .user.username }}",-1)),$("："+U(O.user.username),1)]),t("div",null,[e[34]||(e[34]=t("code",null,"{{ .user.email }}",-1)),$("："+U(O.user.email),1)]),t("div",null,[e[35]||(e[35]=t("code",null,"{{ .user.qq }}",-1)),$("："+U(O.user.qq),1)]),t("div",null,[e[36]||(e[36]=t("code",null,"{{ .order.no }}",-1)),$("："+U(O.order.no),1)]),t("div",null,[e[37]||(e[37]=t("code",null,"{{ .vps.name }}",-1)),$("："+U(O.vps.name),1)]),t("div",null,[e[38]||(e[38]=t("code",null,"{{ .vps.expire_at }}",-1)),$("："+U(O.vps.expire_at),1)]),t("div",null,[e[39]||(e[39]=t("code",null,"{{ .message }}",-1)),$("："+U(O.message),1)])])]),_:1}),t("div",Sn,[e[40]||(e[40]=t("div",{class:"subtle"},"渲染数据：",-1)),t("pre",Ln,U(A.value),1)])]),_:1}),l(xe,{value:"test",header:"模板测试"},{default:a(()=>[t("div",Hn,[l(y,{modelValue:u.value,"onUpdate:modelValue":e[15]||(e[15]=f=>u.value=f),placeholder:"test@example.com"},null,8,["modelValue"]),l(k,{theme:"primary",variant:"base",onClick:c},{default:a(()=>[...e[41]||(e[41]=[$("发送测试",-1)])]),_:1})]),e[42]||(e[42]=t("div",{class:"subtle",style:{"margin-top":"6px"}},"测试会使用上方模板内容 + mock 数据渲染变量",-1))]),_:1})]),_:1})]),_:1})]),_:1},8,["visible"]),l(ge,{visible:v.value,"onUpdate:visible":e[17]||(e[17]=f=>v.value=f),header:"模板预览",width:"80vw",style:{maxWidth:"760px"},footer:!1},{default:a(()=>[t("div",In,[e[43]||(e[43]=t("div",{class:"preview-title"},"主题",-1)),t("div",En,U(_.value),1)]),t("div",$n,[e[44]||(e[44]=t("div",{class:"preview-title"},"正文",-1)),H.value?(E(),P("iframe",{key:0,sandbox:"",class:"preview-body",srcdoc:m.value},null,8,jn)):(E(),P("pre",On,U(m.value),1))]),l(se),e[45]||(e[45]=t("div",{class:"preview-title"},"Mock 数据",-1)),t("pre",Rn,U(A.value),1)]),_:1},8,["visible"])])}}},Xn=le(Un,[["__scopeId","data-v-3d14cd5b"]]);export{Xn as default};
