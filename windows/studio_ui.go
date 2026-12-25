package main

import (
	"image"
	"image/png"
	"math"
	"net/http"
)

func (s *StudioServer) renderStageImageRGBA(scale float64, anim *Animator, guide bool) *image.RGBA {
	w := int(math.Round(CanvasW * scale))
	h := int(math.Round(CanvasH * scale))
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	RenderFrame(dst, scale, anim, s.Model.Current(), s.Model.Store, guide)
	return dst
}

func (s *StudioServer) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(studioHTML))
}

const studioHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Moe AI Cursor · 角色工坊</title>
<style>
:root { --accent: #3B82F6; --accent-soft: rgba(59,130,246,0.14); --bg: #F1F4FA; --card: #FFFFFF; }
* { box-sizing: border-box; user-select: none; }
body { margin: 0; font-family: "Microsoft YaHei UI", "PingFang SC", system-ui, sans-serif; background: var(--bg); color: #1E2430; font-size: 13px; overflow-x: hidden; }
.topbar { display: flex; align-items: center; gap: 12px; padding: 14px 22px 10px; }
.avatar { width: 38px; height: 38px; border-radius: 10px; object-fit: cover; box-shadow: 0 2px 6px rgba(0,0,0,0.10); }
.title-row { display: flex; align-items: center; gap: 8px; }
.app-title { font-size: 17px; font-weight: 700; }
.badge { font-size: 11.5px; font-weight: 600; padding: 2px 10px; border-radius: 999px; background: var(--accent-soft); color: var(--accent); }
.subtitle { font-size: 11.5px; color: #6B7280; margin-top: 2px; }
.spacer { flex: 1; }
.pill { border: 1px solid rgba(0,0,0,0.08); background: var(--card); color: #1E2430; padding: 0 12px; height: 28px; border-radius: 999px; font-size: 12px; font-weight: 500; cursor: pointer; transition: all .14s; display: inline-flex; align-items: center; gap: 5px; }
.pill:hover { background: #F8FAFC; border-color: var(--accent); }
.pill.on { background: var(--accent); color: #fff; border-color: var(--accent); font-weight: 600; }
.main { display: grid; grid-template-columns: 1fr 348px; gap: 18px; padding: 0 22px; }
.stage-box { position: relative; height: 336px; border-radius: 18px; background: linear-gradient(180deg, #FFFFFF 0%, var(--accent-soft) 100%); border: 1px solid rgba(0,0,0,0.06); display: flex; align-items: center; justify-content: center; overflow: hidden; cursor: ew-resize; }
.stage-img { width: 384px; height: 352px; object-fit: contain; pointer-events: none; }
.stage-tools { position: absolute; right: 12px; bottom: 10px; display: flex; align-items: center; gap: 8px; font-size: 11px; color: #6B7280; }
.acts { display: flex; flex-wrap: wrap; justify-content: center; gap: 6px; margin-top: 10px; }
.panel { display: flex; flex-direction: column; gap: 10px; }
.tabs { display: grid; grid-template-columns: 1fr 1fr 1fr; background: rgba(0,0,0,0.06); padding: 3px; border-radius: 10px; }
.tab { text-align: center; padding: 5px 0; border-radius: 8px; font-size: 12px; font-weight: 600; cursor: pointer; color: #4B5563; }
.tab.on { background: #fff; color: #111827; box-shadow: 0 1px 3px rgba(0,0,0,0.08); }
.card { background: var(--card); border-radius: 14px; border: 1px solid rgba(0,0,0,0.06); padding: 14px; height: 392px; overflow-y: auto; }
.row { display: flex; align-items: center; justify-content: space-between; gap: 8px; margin-bottom: 9px; }
.row label { color: #374151; white-space: nowrap; }
input[type="text"], select { flex: 1; padding: 5px 8px; border: 1px solid #D1D5DB; border-radius: 7px; font-size: 12.5px; font-family: inherit; user-select: text; }
input[type="range"] { flex: 1; accent-color: var(--accent); }
input[type="color"] { border: none; width: 34px; height: 24px; border-radius: 6px; cursor: pointer; background: none; }
.sec { font-weight: 700; font-size: 12px; margin: 12px 0 7px; color: #111827; }
.hint { font-size: 11px; color: #6B7280; line-height: 1.45; margin: 4px 0 8px; }
.toast { font-size: 11.5px; color: var(--accent); font-weight: 600; margin: 4px 0; }
.gallery-wrap { padding: 12px 22px 16px; }
.gallery-head { display: flex; align-items: center; gap: 8px; margin-bottom: 8px; }
.gallery { display: flex; gap: 9px; overflow-x: auto; padding-bottom: 6px; }
.g-item { flex: 0 0 auto; width: 108px; background: var(--card); border: 1px solid rgba(0,0,0,0.07); border-radius: 12px; padding: 7px 5px; text-align: center; cursor: pointer; transition: all .14s; }
.g-item.on { border: 2px solid var(--accent); background: var(--accent-soft); }
.g-item img { width: 68px; height: 68px; border-radius: 14px; object-fit: contain; }
.g-name { font-size: 11px; font-weight: 600; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; margin-top: 4px; }
hr { border: none; border-top: 1px solid #EEF0F5; margin: 10px 0; }
</style>
</head>
<body>
<div class="topbar">
  <img id="topAvatar" class="avatar" src="/api/thumb/deepseek-maid" alt="">
  <div>
    <div class="title-row">
      <span class="app-title">Moe AI Cursor</span>
      <span id="curBadge" class="badge">DeepSeek · 蓝鲸女仆</span>
    </div>
    <div id="curSub" class="subtitle">蓝色大肥鱼 · 贪吃嘴硬高效率</div>
  </div>
  <div class="spacer"></div>
  <button id="btnProp" class="pill" onclick="doAction('toss_prop')">投喂 / 扔出道具</button>
  <label class="pill" style="cursor:pointer">
    <input id="chkEnabled" type="checkbox" style="accent-color:var(--accent)" onchange="patchSettings({enabled:this.checked})">
    <span id="lblEnabled">已开启</span>
  </label>
</div>

<div class="main">
  <div>
    <div id="stageBox" class="stage-box">
      <img id="stageImg" class="stage-img" alt="stage">
      <div class="stage-tools">
        <span>左右拖动体验 16 方向追视</span>
        <button id="btnGuide" class="pill" onclick="toggleGuide()">追视罗盘</button>
      </div>
    </div>
    <div id="actsBar" class="acts"></div>
  </div>

  <div class="panel">
    <div class="tabs">
      <div class="tab on" onclick="setTab(0)">角色工坊</div>
      <div class="tab" onclick="setTab(1)">指针设置</div>
      <div class="tab" onclick="setTab(2)">关于与署名</div>
    </div>

    <div id="tab0" class="card">
      <div class="row"><label>角色名称</label><input id="inName" type="text" onchange="patchStyle({name:this.value})"></div>
      <div class="row"><label>个性签名</label><input id="inSub" type="text" onchange="patchStyle({subtitle:this.value})"></div>
      <div id="builtinHint" class="hint">提示：修改任意参数会自动另存为你的专属副本，不会破坏内置预设。</div>
      <div class="row"><label>渲染模式</label>
        <select id="selKind" onchange="patchStyle({kind:this.value})">
          <option value="spritePack">动态 AI 娘图集</option>
          <option value="picture">自定义图片贴纸</option>
        </select>
      </div>
      <div id="packControls">
        <div class="row"><label><input id="chkGaze" type="checkbox" onchange="patchStyle({gazeTracking:this.checked})"> 启用 16 方向鼠标追视</label></div>
        <div style="display:flex;gap:6px;flex-wrap:wrap;margin-bottom:6px">
          <button class="pill" onclick="document.getElementById('dirInput').click()">导入角色文件夹…</button>
          <button class="pill" onclick="document.getElementById('zipInput').click()">导入图集/ZIP…</button>
          <button class="pill" onclick="doAction('scan_codex')">扫描 .codex/pets</button>
        </div>
      </div>
      <div id="picControls" style="display:none;margin-bottom:8px">
        <button class="pill" onclick="document.getElementById('stickerInput').click()">选择透明 PNG / WebP 立绘…</button>
      </div>
      <div id="toastMsg" class="toast"></div>

      <div class="sec">体型与二次元贴纸描边</div>
      <div class="row"><label>体型缩放</label><input id="rngScale" type="range" min="0.75" max="1.35" step="0.02" oninput="patchStyle({characterScale:parseFloat(this.value)})"></div>
      <div class="row"><label>描边颜色</label><input id="colOutline" type="color" onchange="patchStyle({outline:this.value})"></div>
      <div class="row"><label>描边粗细</label><input id="rngOutline" type="range" min="0" max="1.8" step="0.05" oninput="patchStyle({outlineWidth:parseFloat(this.value)})"></div>

      <div class="sec">互动道具与音色</div>
      <div class="row"><label>桌面投掷物</label><select id="selProp" onchange="patchStyle({prop:this.value})"></select></div>
      <div class="row"><label>说话音色</label><select id="selVoice" onchange="patchStyle({voice:this.value})"></select></div>
      <div class="row"><label>主题主色</label><input id="colAcc1" type="color" onchange="patchStyle({accent:this.value})"></div>
      <div class="row"><label>光效副色</label><input id="colAcc2" type="color" onchange="patchStyle({accent2:this.value})"></div>

      <div class="sec">漫画气泡台词</div>
      <div class="row"><label>自定义台词</label><input id="inWord" type="text" placeholder="留空则随机角色语录" onchange="patchStyle({word:this.value})"></div>
      <div class="row">
        <span id="phraseCount" class="hint"></span>
        <button class="pill" onclick="playAct('meow')">试听一句气泡台词</button>
      </div>
    </div>

    <div id="tab1" class="card" style="display:none">
      <div class="row"><label>指针大小</label><input id="rngSize" type="range" min="40" max="150" step="1" oninput="patchSettings({size:parseFloat(this.value)})"></div>
      <div class="row"><label>不透明度</label><input id="rngOpacity" type="range" min="0.3" max="1.0" step="0.02" oninput="patchSettings({opacity:parseFloat(this.value)})"></div>
      <hr>
      <div class="row"><label><input id="chkHidePtr" type="checkbox" onchange="patchSettings({hidePointer:this.checked})"> 隐藏系统默认箭头 (OCR_NORMAL)</label></div>
      <div class="row"><label><input id="chkDot" type="checkbox" onchange="patchSettings({showDot:this.checked})"> 显示主题色精准点击准星圆点</label></div>
      <div class="hint">Windows 文本输入 I-Beam、超链接手型与窗口缩放光标会自动原样保留；退出或异常时自动调用 SPI_SETCURSORS 恢复系统光标。</div>
      <div class="row"><label><input id="chkTyping" type="checkbox" onchange="patchSettings({hideTyping:this.checked})"> 键盘打字时自动渐隐避让</label></div>
      <div class="row"><label><input id="chkNaps" type="checkbox" onchange="patchSettings({naps:this.checked})"> 长时间离开时自动打瞌睡</label></div>
      <hr>
      <div class="row"><label><input id="chkSounds" type="checkbox" onchange="patchSettings({sounds:this.checked})"> 启用软萌交互音效</label></div>
      <div class="row"><label>音效音量</label><input id="rngVol" type="range" min="0.05" max="1.0" step="0.05" onchange="patchSettings({soundVolume:parseFloat(this.value)});doAction('play_sound','meow')"></div>
      <hr>
      <div class="row"><label><input id="chkLogin" type="checkbox" onchange="patchSettings({launchAtLogin:this.checked})"> 登录 Windows 时自动后台启动</label></div>
      <hr>
      <div class="sec">全局快捷键</div>
      <div class="hint"><b>Ctrl + Alt + Shift + M</b>：在任意软件或全屏窗口中随时一键开启 / 暂停指针替换（并立即恢复默认箭头）。</div>
    </div>

    <div id="tab2" class="card" style="display:none">
      <div class="sec">关于 Moe AI Cursor (Windows 原生版)</div>
      <div class="hint">基于 <b>brocketdesign/cat-cursor</b> 改造，使用 Win32 分层窗口和 GDI 渲染。上游代码的许可范围仍待确认。</div>
      <hr>
      <div class="sec">独立隔离 · 互不干扰</div>
      <div class="hint">• 独立配置目录：%APPDATA%\Moe AI Cursor<br>• 独立全局热键：Ctrl + Alt + Shift + M<br>• 仅替换标准箭头 OCR_NORMAL，绝不污染系统注册表主题。</div>
      <hr>
      <div class="sec">角色设定与图集致谢</div>
      <div class="hint">• 指针物理灵感上游：brocketdesign/cat-cursor<br>• AI 娘原设致谢：上善无形（溟月）、ZipZipPipe（蓝鲸女仆、白发龙娘等）及 GenderSwapAI 图鉴<br>• 内置 8 款 Q 版图集与语录：fywdy/chatgpt-chibi-pets (CC BY-NC 4.0)<br>• 举「区/凶」牌图集：Chih-Kai-Wang/deepseek-girl-codex-pet (MIT)<br>• 支持一键导入 Codex Pet v2/v1 与 Petdex 开源角色包。</div>
      <hr>
      <div class="hint">角色均为非官方同人作品，与各品牌无关联。素材许可和署名见程序目录下的 CREDITS.md 和 ThirdPartyNotices。</div>
    </div>
  </div>
</div>

<div class="gallery-wrap">
  <div class="gallery-head">
    <b id="galTitle">AI 娘角色库</b>
    <div class="spacer"></div>
    <button class="pill" onclick="document.getElementById('dirInput').click()">导入开源角色包…</button>
    <button class="pill" onclick="doAction('random')">随机特调</button>
    <button class="pill" onclick="doAction('duplicate')">复制当前</button>
    <button id="btnDel" class="pill" style="display:none;color:#DC2626" onclick="doAction('delete')">删除</button>
  </div>
  <div id="gallery" class="gallery"></div>
</div>

<input id="dirInput" type="file" webkitdirectory directory multiple style="display:none" onchange="uploadFiles(this.files,'pack')">
<input id="zipInput" type="file" accept=".webp,.png,.json,.zip" multiple style="display:none" onchange="uploadFiles(this.files,'pack')">
<input id="stickerInput" type="file" accept=".png,.webp,.gif,.jpg,.jpeg" style="display:none" onchange="uploadFiles(this.files,'sticker')">

<script>
let STATE = null, curAct = 'idle', actT = 0, heading = -2.3, idleSec = 2.0, showGuide = false, talkSeed = 0;
let dragging = false, lastX = 0, busyImg = false;

async function api(url, body) {
  const r = await fetch(url, body ? {method:'POST', headers:{'Content-Type':'application/json'}, body:JSON.stringify(body)} : {});
  const d = await r.json();
  applyState(d);
}

function applyState(d) {
  STATE = d;
  const c = d.current, s = d.settings;
  document.documentElement.style.setProperty('--accent', '#' + c.accent);
  document.documentElement.style.setProperty('--accent-soft', '#' + c.accent + '24');
  document.getElementById('topAvatar').src = '/api/thumb/' + encodeURIComponent(c.id) + '?v=' + c.outlineWidth;
  document.getElementById('curBadge').textContent = c.name;
  document.getElementById('curSub').textContent = c.subtitle;
  const propObj = d.props.find(p => p.id === c.prop);
  document.getElementById('btnProp').textContent = '投喂 / 扔出 ' + (propObj ? propObj.label : '');
  document.getElementById('chkEnabled').checked = s.enabled;
  document.getElementById('lblEnabled').textContent = s.enabled ? '已开启' : '已暂停';

  document.getElementById('inName').value = c.name;
  document.getElementById('inSub').value = c.subtitle;
  document.getElementById('builtinHint').style.display = d.isBuiltin ? 'block' : 'none';
  document.getElementById('btnDel').style.display = d.isBuiltin ? 'none' : 'inline-flex';
  document.getElementById('selKind').value = c.kind;
  document.getElementById('packControls').style.display = c.kind === 'spritePack' ? 'block' : 'none';
  document.getElementById('picControls').style.display = c.kind === 'picture' ? 'block' : 'none';
  document.getElementById('chkGaze').checked = c.gazeTracking;
  document.getElementById('rngScale').value = c.characterScale;
  document.getElementById('colOutline').value = '#' + c.outline;
  document.getElementById('rngOutline').value = c.outlineWidth;
  document.getElementById('colAcc1').value = '#' + c.accent;
  document.getElementById('colAcc2').value = '#' + c.accent2;
  document.getElementById('inWord').value = c.word || '';
  document.getElementById('phraseCount').textContent = '内置语录 ' + (c.phrases ? c.phrases.length : 0) + ' 条';
  if (d.message) document.getElementById('toastMsg').textContent = d.message;

  const selProp = document.getElementById('selProp');
  if (!selProp.options.length) d.props.forEach(p => selProp.add(new Option(p.label, p.id)));
  selProp.value = c.prop;
  const selVoice = document.getElementById('selVoice');
  if (!selVoice.options.length) d.voices.forEach(v => selVoice.add(new Option(v.label, v.id)));
  selVoice.value = c.voice;

  document.getElementById('rngSize').value = s.size;
  document.getElementById('rngOpacity').value = s.opacity;
  document.getElementById('chkHidePtr').checked = s.hidePointer;
  document.getElementById('chkDot').checked = s.showDot;
  document.getElementById('chkTyping').checked = s.hideTyping;
  document.getElementById('chkNaps').checked = s.naps;
  document.getElementById('chkSounds').checked = s.sounds;
  document.getElementById('rngVol').value = s.soundVolume;
  document.getElementById('chkLogin').checked = d.launchAtLogin;

  const actsBar = document.getElementById('actsBar');
  actsBar.innerHTML = '';
  d.acts.forEach(a => {
    const b = document.createElement('button');
    b.className = 'pill' + (curAct === a.id ? ' on' : '');
    b.textContent = a.label;
    b.onclick = () => playAct(a.id);
    actsBar.appendChild(b);
  });

  document.getElementById('galTitle').textContent = 'AI 娘角色库（' + d.styles.length + '）';
  const gal = document.getElementById('gallery');
  gal.innerHTML = '';
  d.styles.forEach(st => {
    const div = document.createElement('div');
    div.className = 'g-item' + (st.id === c.id ? ' on' : '');
    div.onclick = () => api('/api/select', {id: st.id});
    div.innerHTML = '<img src="/api/thumb/' + encodeURIComponent(st.id) + '"><div class="g-name">' + st.name + '</div>';
    gal.appendChild(div);
  });
}

function playAct(id) {
  curAct = id; actT = 0;
  if (id === 'gaze') idleSec = 0.1;
  if (id === 'meow' || id === 'purr') talkSeed++;
  api('/api/action', {action:'play_sound', act:id});
}
function patchSettings(p) { api('/api/settings', p); }
function patchStyle(p) { api('/api/style', p); }
function doAction(a, act) { api('/api/action', {action:a, act:act||''}); }
function toggleGuide() { showGuide = !showGuide; document.getElementById('btnGuide').classList.toggle('on', showGuide); }
function setTab(n) {
  document.querySelectorAll('.tab').forEach((el,i) => el.classList.toggle('on', i===n));
  [0,1,2].forEach(i => document.getElementById('tab'+i).style.display = i===n ? 'block' : 'none');
}

async function uploadFiles(fileList, mode) {
  if (!fileList || !fileList.length) return;
  const fd = new FormData();
  fd.append('mode', mode);
  const rel = fileList[0].webkitRelativePath || '';
  if (rel.includes('/')) fd.append('folderName', rel.split('/')[0]);
  for (const f of fileList) fd.append('files', f, f.name);
  const r = await fetch('/api/import', {method:'POST', body:fd});
  applyState(await r.json());
}

const sb = document.getElementById('stageBox');
sb.addEventListener('pointerdown', e => { dragging = true; lastX = e.clientX; sb.setPointerCapture(e.pointerId); });
sb.addEventListener('pointermove', e => {
  if (!dragging) return;
  heading -= (e.clientX - lastX) * 0.018;
  lastX = e.clientX;
  idleSec = 0;
});
sb.addEventListener('pointerup', () => dragging = false);

setInterval(() => {
  actT += 0.065;
  idleSec += 0.065;
  if (curAct === 'gaze') { heading -= 0.13; idleSec = 0.1; }
  if (busyImg) return;
  busyImg = true;
  const img = document.getElementById('stageImg');
  const next = new Image();
  next.onload = () => { img.src = next.src; busyImg = false; };
  next.onerror = () => { busyImg = false; };
  next.src = '/api/stage_png?act=' + curAct + '&t=' + actT.toFixed(2) + '&h=' + heading.toFixed(3) + '&idle=' + idleSec.toFixed(2) + '&guide=' + (showGuide?1:0) + '&seed=' + talkSeed;
}, 65);

api('/api/state');
</script>
</body>
</html>
`

func (s *StudioServer) writeStagePNG(w http.ResponseWriter, anim *Animator, guide bool) {
	img := s.renderStageImageRGBA(1.5, anim, guide)
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_ = png.Encode(w, img)
}
