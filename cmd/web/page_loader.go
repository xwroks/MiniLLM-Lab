package main

// pageLoaderCSS 是「先取数、后显示」的加载遮罩样式，随 uiKitCSS 注入两端页面。
// 约束：只做遮罩与动画，不改变页面原有布局；不使用外部依赖。
const pageLoaderCSS = `
/* ===== 页面数据加载遮罩（先取数后显示） ===== */
html.pl-boot{background:#05080f}
html.pl-boot body>*:not(#plMask){visibility:hidden}
#plMask{position:fixed;inset:0;z-index:2147483000;display:none;place-items:center;
  background:radial-gradient(1000px 640px at 50% 8%,rgba(55,226,255,.10),transparent 65%),#05080f}
#plMask.on{display:grid}
#plMask .pl-card{display:flex;flex-direction:column;align-items:center;gap:14px;padding:34px 42px;border-radius:18px;
  background:linear-gradient(180deg,rgba(18,31,52,.94),rgba(8,15,26,.97));border:1px solid rgba(86,140,210,.28);
  box-shadow:0 26px 90px rgba(0,0,0,.65),0 0 60px rgba(55,226,255,.05);
  font-family:"Microsoft YaHei","PingFang SC",Arial,sans-serif}
#plMask .pl-spin{width:46px;height:46px;border-radius:50%;border:3px solid rgba(55,226,255,.16);
  border-top-color:#37e2ff;border-right-color:rgba(55,226,255,.55);animation:plSpin .9s linear infinite}
@keyframes plSpin{to{transform:rotate(360deg)}}
#plMask .pl-title{font-size:15px;letter-spacing:.5px;color:#e9f1ff}
#plMask .pl-sub{max-width:320px;font-size:12px;line-height:1.6;text-align:center;color:#8ca3bd}
#plMask .pl-btn{display:none;margin-top:6px;height:34px;padding:0 22px;border-radius:9px;cursor:pointer;
  border:1px solid rgba(55,226,255,.45);background:rgba(55,226,255,.12);color:#37e2ff;font-size:13px}
#plMask.err .pl-btn{display:inline-block}
#plMask.err .pl-spin{animation:none;border-color:rgba(255,107,122,.35);border-top-color:#ff6b7a}
#plMask.err .pl-title{color:#ffb3bd}
`

// pageLoaderJS 在页面头部最早执行：立刻隐藏内容、建立遮罩，并给所有 GET 请求
// 加「失败重试（最多 3 次，200/400/800ms 退避）」，等请求安静后再放行 UI。
// 各页面在初始数据加载完成后调用 PL.end()/PL.reveal()，切换页面时用 PL.begin()+PL.end()。
// PL.begin(false) 只平衡 hold，不弹全屏遮罩；用于本地渲染、无需远程取数的页面。
const pageLoaderJS = `
(function(){
  var d = document.documentElement;
  d.classList.add('pl-boot');
  var S = {inflight:0, last:Date.now(), ok:0, fail:0, hold:0, built:false, revealed:false, watch:0};
  function now(){ return Date.now(); }
  function mask(){ return document.getElementById('plMask'); }
  function build(){
    if(S.built) return;
    var b = document.body;
    if(!b) return;
    var el = document.createElement('div');
    el.id = 'plMask';
    el.innerHTML = '<div class="pl-card"><div class="pl-spin"></div>' +
      '<div class="pl-title" id="plTitle">正在获取数据…</div>' +
      '<div class="pl-sub" id="plMsg">数据加载完成后自动进入</div>' +
      '<button type="button" class="pl-btn" id="plRetry">重新获取</button></div>';
    b.appendChild(el);
    var btn = el.querySelector('#plRetry');
    if(btn) btn.onclick = function(){ location.reload(); };
    S.built = true;
  }
  function show(){
    if(S.revealed && S.hold <= 0) return;
    build();
    var m = mask();
    if(m) m.classList.add('on');
  }
  function hide(){
    var m = mask();
    if(m){ m.classList.remove('on'); m.classList.remove('err'); }
    var t = document.getElementById('plTitle');
    if(t) t.innerText = '正在获取数据…';
  }
  function settle(){
    if(!S.revealed){
      S.revealed = true;
      d.classList.remove('pl-boot');
    }
    hide();
  }
  function quiet(ms){ return S.inflight <= 0 && (now() - S.last) >= ms; }
  function finish(){
    if(S.hold > 0) return;
    clearInterval(S.watch);
    var t0 = now();
    S.watch = setInterval(function(){
      if(quiet(500) || (now() - t0) > 6000){
        clearInterval(S.watch);
        settle();
      }
    }, 100);
  }
  function begin(gate){
    gate = gate !== false;
    S.hold++;
    clearInterval(S.watch);
    if(gate && S.revealed) show();
  }
  function end(){
    if(S.hold > 0) S.hold--;
    if(S.hold > 0) return;
    finish();
  }
  function reveal(){
    S.hold = 0;
    clearInterval(S.watch);
    settle();
  }
  function fail(msg){
    show();
    var m = mask();
    if(!m) return;
    m.classList.add('err');
    var t = document.getElementById('plTitle');
    if(t) t.innerText = '数据获取失败';
    var s = document.getElementById('plMsg');
    if(s) s.innerText = msg ? String(msg) : '已自动重试仍失败，请检查网络后重新获取';
  }
  function wait(ms){ return new Promise(function(r){ setTimeout(r, ms); }); }
  function endReq(){
    S.inflight--;
    if(S.inflight < 0) S.inflight = 0;
    S.last = now();
  }
  var of = window.fetch;
  if(of){
    window.fetch = function(input, init){
      init = init || {};
      // 低优先级数据（机会榜、首页市场脉冲）不阻塞首屏遮罩。
      if(init.plIgnore){ return of.call(window, input, init); }
      var method = (init.method || 'GET').toUpperCase();
      var canRetry = (method === 'GET' || method === 'HEAD');
      var attempt = 0;
      S.inflight++;
      S.last = now();
      function once(){
        attempt++;
        return of.call(window, input, init).then(function(resp){
          if(resp && resp.status >= 500 && canRetry && attempt < 3){
            return wait(200 * attempt).then(once);
          }
          if(resp){ if(resp.status >= 400) S.fail++; else S.ok++; }
          return resp;
        }).catch(function(err){
          if(canRetry && attempt < 3){
            return wait(200 * attempt).then(once);
          }
          throw err;
        });
      }
      return once().then(function(r){ endReq(); return r; }, function(e){ endReq(); throw e; });
    };
  }
  if(document.body) show();
  else document.addEventListener('DOMContentLoaded', function(){ show(); });
  // 兜底：页面若忘记调用 end，25 秒后强制放行，避免永久白屏。
  setTimeout(function(){ if(!S.revealed){ S.hold = 0; finish(); } }, 25000);
  window.PL = {begin:begin, end:end, reveal:reveal, fail:fail, quiet:quiet};
})();
`
