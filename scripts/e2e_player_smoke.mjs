#!/usr/bin/env node
/**
 * AI股灵玩家端 CDP 冒烟脚本（无 npm 依赖，使用系统已有 chrome-headless-shell + Node 内置 WebSocket/fetch）。
 *
 * 默认只验证登录页：页面加载、外部 CSS/JS 资产 200、无内联 style/script、无控制台错误。
 *
 * 用法：
 *   node scripts/e2e_player_smoke.mjs [--url http://127.0.0.1:8800/]
 *                                     [--admin-url http://127.0.0.1:8900]
 *                                     [--full]
 *
 * --full 会通过注册表单创建随机测试账号，再清 Cookie 验证登录表单；仅可用于临时隔离实例，
 * 不要对生产数据库使用。如需指定 Chrome，可设置环境变量 CHROME_PATH。
 */

import { spawn } from 'node:child_process';
import fs from 'node:fs';
import fsp from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import process from 'node:process';

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

function parseArgs(argv) {
  const out = {
    url: process.env.PLAYER_URL || 'http://127.0.0.1:8800/',
    adminUrl: process.env.PLAYER_ADMIN_URL || '',
    full: false,
    timeoutMs: Number(process.env.SMOKE_TIMEOUT_MS || 45000),
  };
  for (let i = 0; i < argv.length; i++) {
    const a = argv[i];
    if (a === '--url') out.url = argv[++i] || out.url;
    else if (a === '--admin-url') out.adminUrl = argv[++i] || '';
    else if (a === '--full') out.full = true;
    else if (a === '--timeout') out.timeoutMs = Number(argv[++i] || out.timeoutMs);
    else if (a === '--help' || a === '-h') {
      console.log('用法: node scripts/e2e_player_smoke.mjs [--url URL] [--admin-url URL] [--full] [--timeout MS]');
      process.exit(0);
    } else {
      throw new Error('未知参数: ' + a);
    }
  }
  try {
    const u = new URL(out.url);
    if (!/^https?:$/.test(u.protocol)) throw new Error('仅支持 http/https');
  } catch (e) {
    throw new Error('无效的 --url: ' + out.url + ' (' + e.message + ')');
  }
  if (out.full && !/^(127\.0\.0\.1|localhost|\[::1\])$/i.test(new URL(out.url).hostname)) {
    throw new Error('--full 仅允许本机隔离实例，拒绝远程地址: ' + out.url);
  }
  return out;
}

function findChrome() {
  if (process.env.CHROME_PATH) {
    if (!fs.existsSync(process.env.CHROME_PATH)) throw new Error('CHROME_PATH 不存在: ' + process.env.CHROME_PATH);
    return process.env.CHROME_PATH;
  }
  const roots = [];
  if (process.platform === 'win32') {
    if (process.env.LOCALAPPDATA) roots.push(path.join(process.env.LOCALAPPDATA, 'ms-playwright'));
  } else if (process.platform === 'darwin') {
    roots.push(path.join(os.homedir(), 'Library', 'Caches', 'ms-playwright'));
  } else {
    roots.push(path.join(os.homedir(), '.cache', 'ms-playwright'));
  }
  const candidates = process.platform === 'win32'
    ? [
        ['chrome-headless-shell-win64', 'chrome-headless-shell.exe'],
        ['chrome-win', 'chrome.exe'],
      ]
    : [
        ['chrome-headless-shell-linux64', 'chrome-headless-shell'],
        ['chrome-linux', 'headless_shell'],
        ['chrome-linux', 'chrome'],
        ['chrome-mac', 'headless_shell'],
      ];
  for (const root of roots) {
    if (!fs.existsSync(root)) continue;
    let dirs = [];
    try {
      dirs = fs.readdirSync(root).filter((d) => /^chromium_headless_shell-|^chromium-/.test(d)).sort().reverse();
    } catch {
      continue;
    }
    for (const dir of dirs) {
      for (const rel of candidates) {
        const p = path.join(root, dir, ...rel);
        if (fs.existsSync(p)) return p;
      }
    }
  }
  throw new Error('找不到 chrome-headless-shell，请设置 CHROME_PATH');
}

class CDP {
  constructor(wsUrl) {
    this.wsUrl = wsUrl;
    this.nextId = 1;
    this.pending = new Map();
    this.handlers = new Map();
    this.ws = null;
    this.closed = false;
  }

  open() {
    return new Promise((resolve, reject) => {
      const ws = new WebSocket(this.wsUrl);
      this.ws = ws;
      const timer = setTimeout(() => reject(new Error('CDP WebSocket 连接超时')), 15000);
      ws.addEventListener('open', () => {
        clearTimeout(timer);
        resolve();
      });
      ws.addEventListener('error', () => {
        clearTimeout(timer);
        reject(new Error('CDP WebSocket 连接失败'));
      });
      ws.addEventListener('close', () => {
        this.closed = true;
        for (const p of this.pending.values()) {
          clearTimeout(p.timer);
          p.reject(new Error('CDP 连接已关闭'));
        }
        this.pending.clear();
      });
      ws.addEventListener('message', (ev) => this.onMessage(ev));
    });
  }

  on(method, fn) {
    if (!this.handlers.has(method)) this.handlers.set(method, new Set());
    this.handlers.get(method).add(fn);
    return () => this.handlers.get(method)?.delete(fn);
  }

  onMessage(ev) {
    let msg;
    try {
      const text = typeof ev.data === 'string' ? ev.data : Buffer.from(ev.data).toString('utf8');
      msg = JSON.parse(text);
    } catch {
      return;
    }
    if (msg.id) {
      const p = this.pending.get(msg.id);
      if (!p) return;
      this.pending.delete(msg.id);
      clearTimeout(p.timer);
      if (msg.error) p.reject(new Error(`${p.method}: ${msg.error.message || JSON.stringify(msg.error)}`));
      else p.resolve(msg.result);
      return;
    }
    if (msg.method) {
      const set = this.handlers.get(msg.method);
      if (!set) return;
      for (const fn of [...set]) {
        try {
          fn(msg.params || {});
        } catch {
          // 事件处理失败不应中断 CDP 消息循环。
        }
      }
    }
  }

  send(method, params = {}, timeoutMs = 20000) {
    if (this.closed || !this.ws || this.ws.readyState !== WebSocket.OPEN) {
      return Promise.reject(new Error('CDP 连接未就绪: ' + method));
    }
    const id = this.nextId++;
    return new Promise((resolve, reject) => {
      const timer = setTimeout(() => {
        this.pending.delete(id);
        reject(new Error(`CDP ${method} 超时`));
      }, timeoutMs);
      this.pending.set(id, { resolve, reject, timer, method });
      try {
        this.ws.send(JSON.stringify({ id, method, params }));
      } catch (e) {
        clearTimeout(timer);
        this.pending.delete(id);
        reject(e);
      }
    });
  }

  once(method, timeoutMs = 20000) {
    return new Promise((resolve, reject) => {
      const timer = setTimeout(() => {
        off();
        reject(new Error(`等待事件 ${method} 超时`));
      }, timeoutMs);
      const off = this.on(method, (params) => {
        clearTimeout(timer);
        off();
        resolve(params);
      });
    });
  }

  close() {
    try {
      this.ws?.close();
    } catch {
      // ignore
    }
  }
}

async function waitForDevToolsPort(userDataDir, timeoutMs) {
  const file = path.join(userDataDir, 'DevToolsActivePort');
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    try {
      const lines = (await fsp.readFile(file, 'utf8')).split(/\r?\n/);
      if (lines[0] && Number(lines[0]) > 0) return Number(lines[0]);
    } catch {
      // 尚未生成
    }
    await sleep(100);
  }
  throw new Error('等待 Chrome DevToolsActivePort 超时');
}

async function waitForTargets(port, timeoutMs) {
  const deadline = Date.now() + timeoutMs;
  let lastErr = null;
  while (Date.now() < deadline) {
    try {
      const res = await fetch(`http://127.0.0.1:${port}/json/list`);
      if (res.ok) {
        const list = await res.json();
        if (Array.isArray(list) && list.length > 0) return list;
      }
    } catch (e) {
      lastErr = e;
    }
    await sleep(150);
  }
  throw new Error('等待 Chrome 页面目标超时' + (lastErr ? ': ' + lastErr.message : ''));
}

async function main() {
  const opts = parseArgs(process.argv.slice(2));
  const base = new URL(opts.url);
  const origin = base.origin;
  const chromePath = findChrome();
  const userDataDir = await fsp.mkdtemp(path.join(os.tmpdir(), 'agl-player-smoke-'));
  let chrome = null;
  let cdp = null;
  let stderrTail = '';

  const failures = [];
  const consoleErrors = [];
  const pageExceptions = [];
  const assetFailures = [];
  const responses = [];
  const requestUrls = new Map();
  const allAssets = new Map(); // path -> {status, url}
  let requestIdsSeen = new Map();

  const fail = (msg) => {
    failures.push(msg);
    console.error('FAIL ' + msg);
  };
  const pass = (msg) => console.log('PASS ' + msg);

  const isAssetUrl = (rawUrl) => {
    try {
      const u = new URL(rawUrl, origin);
      return u.origin === origin && u.pathname.startsWith('/assets/player-');
    } catch {
      return false;
    }
  };
  const isFavicon = (rawUrl) => {
    try {
      return new URL(rawUrl, origin).pathname === '/favicon.ico';
    } catch {
      return false;
    }
  };

  try {
    const chromeArgs = [
      '--headless',
      '--disable-gpu',
      '--disable-background-networking',
      '--disable-component-update',
      '--disable-sync',
      '--no-first-run',
      '--no-default-browser-check',
      '--mute-audio',
      '--hide-scrollbars',
      '--remote-debugging-port=0',
      `--user-data-dir=${userDataDir}`,
      '--window-size=1280,900',
      'about:blank',
    ];
    if (typeof process.getuid === 'function' && process.getuid() === 0) chromeArgs.unshift('--no-sandbox');
    chrome = spawn(chromePath, chromeArgs, { stdio: ['ignore', 'ignore', 'pipe'] });
    chrome.stderr?.on('data', (chunk) => {
      stderrTail = (stderrTail + chunk.toString()).slice(-4000);
    });
    chrome.on('error', (err) => {
      stderrTail += '\nspawn error: ' + err.message;
    });

    const port = await waitForDevToolsPort(userDataDir, 20000);
    const targets = await waitForTargets(port, 15000);
    const target = targets.find((t) => t.type === 'page' && t.webSocketDebuggerUrl) || targets.find((t) => t.webSocketDebuggerUrl);
    if (!target) throw new Error('未找到可连接的页面目标');
    cdp = new CDP(target.webSocketDebuggerUrl);
    await cdp.open();
    await cdp.send('Page.enable');
    await cdp.send('Runtime.enable');
    await cdp.send('Network.enable');
    await cdp.send('Log.enable');

    cdp.on('Runtime.exceptionThrown', (p) => {
      const d = p.exceptionDetails || {};
      const text = d.exception?.description || d.text || 'unknown exception';
      pageExceptions.push(text);
    });
    cdp.on('Runtime.consoleAPICalled', (p) => {
      if (p.type === 'error' || p.type === 'assert') {
        const text = (p.args || []).map((a) => a.value ?? a.description ?? '').join(' ');
        consoleErrors.push(text || '(console.' + p.type + ')');
      }
    });
    cdp.on('Log.entryAdded', (p) => {
      const e = p.entry || {};
      if (e.level === 'error' && !isFavicon(e.url || '')) {
        consoleErrors.push(e.text || JSON.stringify(e));
      }
    });
    cdp.on('Network.requestWillBeSent', (p) => {
      requestUrls.set(p.requestId, p.request?.url || '');
    });
    cdp.on('Network.responseReceived', (p) => {
      const r = p.response || {};
      const url = r.url || '';
      const status = Number(r.status || 0);
      const entry = { url, status, mimeType: r.mimeType || '', type: p.type || '', at: Date.now() };
      responses.push(entry);
      if (isAssetUrl(url)) {
        const pth = new URL(url, origin).pathname;
        allAssets.set(pth, { status, url });
        if (status !== 200) assetFailures.push(`${pth} -> HTTP ${status}`);
      }
    });
    cdp.on('Network.loadingFailed', (p) => {
      const url = requestUrls.get(p.requestId) || '';
      if (isAssetUrl(url)) {
        assetFailures.push(`${new URL(url, origin).pathname} -> ${p.errorText || 'load failed'}`);
      }
    });

    const evalJS = async (expression, awaitPromise = true) => {
      const r = await cdp.send('Runtime.evaluate', {
        expression,
        returnByValue: true,
        awaitPromise,
        userGesture: true,
      });
      if (r.exceptionDetails) {
        const d = r.exceptionDetails;
        throw new Error(d.exception?.description || d.text || 'evaluate failed');
      }
      return r.result?.value;
    };

    const navigate = async (targetUrl) => {
      const loaded = cdp.once('Page.loadEventFired', Math.min(opts.timeoutMs, 30000));
      await cdp.send('Page.navigate', { url: targetUrl });
      await loaded;
    };

    const waitForJS = async (description, expression, timeoutMs = opts.timeoutMs) => {
      const deadline = Date.now() + timeoutMs;
      let lastErr = null;
      while (Date.now() < deadline) {
        try {
          const v = await evalJS(expression);
          if (v) return v;
        } catch (e) {
          lastErr = e;
        }
        await sleep(100);
      }
      let diag = '';
      try {
        diag = JSON.stringify(await evalJS(`(() => ({
          href: location.href, ready: document.readyState,
          gate: document.getElementById('gate')?.style.display,
          shell: document.getElementById('shell')?.className,
          rgMsg: document.getElementById('rgMsg')?.innerText,
          lgMsg: document.getElementById('lgMsg')?.innerText,
          toast: document.getElementById('toast')?.innerText
        }))()`));
      } catch {
        // ignore
      }
      throw new Error(`等待「${description}」超时${lastErr ? '（最后错误: ' + lastErr.message + '）' : ''} ${diag}`);
    };

    const waitForPredicate = async (description, fn, timeoutMs = opts.timeoutMs) => {
      const deadline = Date.now() + timeoutMs;
      while (Date.now() < deadline) {
        try {
          if (fn()) return;
        } catch {
          // ignore
        }
        await sleep(100);
      }
      throw new Error(`等待「${description}」超时`);
    };

    // ---------- 阶段 1：登录页加载 + 外部资产 ----------
    await navigate(opts.url);
    await waitForJS(
      '登录页基础脚本与 DOM 就绪',
      `document.readyState === 'complete' && !!document.getElementById('gate') && typeof window.PL === 'object' && typeof window.S === 'object' && typeof window.doLogin === 'function'`,
    );
    const loginDom = await evalJS(`(() => {
      const gate = document.getElementById('gate');
      const links = [...document.querySelectorAll('link[rel="stylesheet"]')].map((el) => el.getAttribute('href') || '');
      const scripts = [...document.querySelectorAll('script[src]')].map((el) => el.getAttribute('src') || '');
      const stylesheets = [...document.styleSheets].map((s) => s.href || '').filter(Boolean);
      return {
        title: document.title,
        logo: (document.querySelector('#gate .gate-logo h1')?.textContent || '').trim(),
        gateVisible: !!gate && getComputedStyle(gate).display !== 'none',
        inlineStyles: document.querySelectorAll('style').length,
        inlineScripts: [...document.querySelectorAll('script')].filter((el) => !el.getAttribute('src')).length,
        linkAssets: links.filter((h) => h.startsWith('/assets/player-')),
        scriptAssets: scripts.filter((s) => s.startsWith('/assets/player-')),
        stylesheetAssets: stylesheets.filter((h) => h.includes('/assets/player-')),
        hasLoginInputs: !!document.getElementById('lgUser') && !!document.getElementById('lgPass'),
        plOK: typeof window.PL === 'object',
        mainOK: typeof window.S === 'object' && typeof window.doLogin === 'function' && typeof window.doRegister === 'function',
        uikitOK: window.__uiTableFitInit === true,
      };
    })()`);
    if (!/AI股灵/.test(loginDom.title) || !loginDom.logo.includes('AI股灵')) fail('登录页标题/Logo 异常: ' + JSON.stringify({ title: loginDom.title, logo: loginDom.logo }));
    else pass('登录页标题与 Logo 正常');
    if (!loginDom.gateVisible || !loginDom.hasLoginInputs) fail('登录表单不可见或缺少账号/密码输入框');
    else pass('登录表单可见');
    if (!loginDom.plOK || !loginDom.mainOK || !loginDom.uikitOK) fail('外部脚本未按顺序生效: ' + JSON.stringify({ plOK: loginDom.plOK, mainOK: loginDom.mainOK, uikitOK: loginDom.uikitOK }));
    else pass('页面加载器、主脚本与 UIKIT 外部脚本均已生效');
    if (loginDom.inlineStyles !== 0 || loginDom.inlineScripts !== 0) fail(`页面仍存在内联资源: style=${loginDom.inlineStyles} script=${loginDom.inlineScripts}`);
    else pass('页面无内联 style/script 块');
    if (loginDom.linkAssets.length < 1 || loginDom.scriptAssets.length < 3) fail(`外部资产引用数量不足: css=${loginDom.linkAssets.length} js=${loginDom.scriptAssets.length}`);
    else pass(`外部资产引用: CSS ${loginDom.linkAssets.length} 个, JS ${loginDom.scriptAssets.length} 个`);
    if (loginDom.stylesheetAssets.length < 1) fail('样式表未从外部资产加载');
    else pass('外部样式表已生效');

    const expectedAssets = [...loginDom.linkAssets, ...loginDom.scriptAssets].map((u) => new URL(u, origin).pathname);
    await waitForPredicate('外部资产响应全部 200', () => expectedAssets.every((p) => allAssets.get(p)?.status === 200), 15000);
    if (assetFailures.length) fail('外部资产加载失败: ' + assetFailures.join('; '));
    else pass(`外部资产全部 200: ${expectedAssets.join(', ')}`);

    if (opts.adminUrl) {
      const adminProbe = new URL(expectedAssets[0], opts.adminUrl).toString();
      try {
        const res = await fetch(adminProbe, { redirect: 'manual' });
        const ct = (res.headers.get('content-type') || '').toLowerCase();
        if (res.status === 200 && (/javascript|text\/css/.test(ct))) {
          fail(`管理端端口不应暴露静态资产: ${adminProbe} -> 200 ${ct}`);
        } else {
          pass(`管理端端口未暴露静态资产 (status=${res.status})`);
        }
      } catch (e) {
        // 管理端端口不可达不视为失败，只记录提示。
        console.log('INFO 管理端端口探测未完成: ' + e.message);
      }
    }

    // 读取响应头确认页面缓存策略与 CSP 仍生效。
    const pageRes = await fetch(opts.url);
    const csp = pageRes.headers.get('content-security-policy') || '';
    if (!/script-src 'self' 'unsafe-inline'/.test(csp) || !/style-src 'self' 'unsafe-inline'/.test(csp)) {
      fail('页面 CSP 缺少预期的 script/style 指令: ' + csp);
    } else if (!/object-src 'none'/.test(csp) || !/base-uri 'self'/.test(csp) || !/form-action 'self'/.test(csp)) {
      fail('页面 CSP 缺少 object-src 收敛: ' + csp);
    } else {
      pass('页面 CSP 保持功能兼容并包含 object-src/base-uri/form-action 收敛');
    }

    if (consoleErrors.length || pageExceptions.length) {
      fail('登录页存在控制台错误: ' + JSON.stringify({ consoleErrors, pageExceptions }));
    } else {
      pass('登录页无控制台错误、无未捕获异常');
    }

    // ---------- 阶段 2（可选）：隔离实例注册 + 退出 Cookie 后登录 ----------
    if (opts.full) {
      const suffix = Date.now().toString(36).slice(-6);
      const user = 'smoke' + suffix;
      const password = 'SmokePass123!';
      const nick = '冒烟测试' + suffix;
      const regStart = responses.length;
      let regErr = null;
      try {
        await evalJS(`(() => {
          const tabs = document.querySelectorAll('#gate .tabs button');
          if (tabs.length < 2) throw new Error('缺少登录/注册页签');
          tabs[1].click();
          const set = (id, v) => {
            const el = document.getElementById(id);
            if (!el) throw new Error('缺少输入框 ' + id);
            el.value = v;
            el.dispatchEvent(new Event('input', { bubbles: true }));
          };
          set('rgUser', ${JSON.stringify(user)});
          set('rgPass', ${JSON.stringify(password)});
          set('rgPass2', ${JSON.stringify(password)});
          set('rgNick', ${JSON.stringify(nick)});
          const btn = [...document.querySelectorAll('#gateReg button')].find((b) => (b.getAttribute('onclick') || '').includes('doRegister'));
          if (!btn) throw new Error('缺少注册按钮');
          btn.click();
          return true;
        })()`);
        await waitForJS(
          '注册后进入主界面',
          `document.getElementById('shell')?.classList.contains('on') && window.S && S.me && S.me.user && S.me.user.username === ${JSON.stringify(user)}`,
          opts.timeoutMs,
        );
        await waitForPredicate(
          '注册接口与首页聚合接口返回 200',
          () => {
            const slice = responses.slice(regStart);
            return slice.some((r) => r.url.includes('/api/register') && r.status === 200) &&
              slice.some((r) => r.url.includes('/api/home') && r.status === 200);
          },
          opts.timeoutMs,
        );
        pass(`隔离实例注册成功: /api/register 200, /api/home 200, 用户=${user}`);
      } catch (e) {
        regErr = e;
        fail('注册流程失败: ' + e.message);
      }
      if (!regErr) {
        // 清 Cookie 后重新加载，验证登录表单与 /api/login。
        const loginStart = responses.length;
        await cdp.send('Network.clearBrowserCookies');
        await navigate(opts.url);
        await waitForJS(
          '清 Cookie 后回到登录页',
          `document.readyState === 'complete' && !!document.getElementById('gate') && getComputedStyle(document.getElementById('gate')).display !== 'none' && !!document.getElementById('lgUser') && typeof window.doLogin === 'function'`,
        );
        await evalJS(`(() => {
          const u = document.getElementById('lgUser');
          const p = document.getElementById('lgPass');
          if (!u || !p) throw new Error('缺少登录输入框');
          u.value = ${JSON.stringify(user)};
          p.value = ${JSON.stringify(password)};
          const btn = [...document.querySelectorAll('#gateLogin button')].find((b) => (b.getAttribute('onclick') || '').includes('doLogin'));
          if (!btn) throw new Error('缺少登录按钮');
          btn.click();
          return true;
        })()`);
        await waitForJS(
          '登录后进入主界面',
          `document.getElementById('shell')?.classList.contains('on') && window.S && S.me && S.me.user && S.me.user.username === ${JSON.stringify(user)}`,
          opts.timeoutMs,
        );
        await waitForPredicate(
          '登录接口与首页聚合接口返回 200',
          () => {
            const slice = responses.slice(loginStart);
            return slice.some((r) => r.url.includes('/api/login') && r.status === 200) &&
              slice.some((r) => r.url.includes('/api/home') && r.status === 200);
          },
          opts.timeoutMs,
        );
        pass(`登录表单登录成功: /api/login 200, /api/home 200, 用户=${user}`);

        // 阶段 3：决策模式三选一（风险风格）与设置页同步。
        try {
          await evalJS(`(() => { go('ai'); return true; })()`);
          await waitForJS(
            '决策模式页加载',
            `document.getElementById('s-ai')?.classList.contains('on') && !!document.getElementById('aiRiskSeg') && !!document.getElementById('aiRiskHint')`,
          );
          const riskDom = await evalJS(`(() => {
            const btns = [...document.querySelectorAll('#aiRiskSeg button')];
            return {
              labels: btns.map((b) => (b.textContent || '').trim()),
              keys: btns.map((b) => b.dataset.r || ''),
              active: btns.filter((b) => b.classList.contains('on')).map((b) => b.dataset.r || ''),
              execTabs: [...document.querySelectorAll('#aiModeTabs .ai-mode-tab')].map((b) => (b.textContent || '').replace(/\\s+/g, ' ').trim()),
            };
          })()`);
          if (riskDom.labels.join(',') !== '风险模式,平衡模式,稳重模式' || riskDom.keys.join(',') !== 'aggressive,balanced,conservative') {
            fail('风险风格三选一按钮异常: ' + JSON.stringify(riskDom));
          } else if (riskDom.active.join(',') !== 'balanced') {
            fail('新用户默认风险风格应为平衡模式: ' + JSON.stringify(riskDom.active));
          } else if (riskDom.execTabs.length !== 2 || !riskDom.execTabs.some((t) => t.includes('AI 建议')) || !riskDom.execTabs.some((t) => t.includes('AI 自主'))) {
            fail('执行方式 AI建议/AI自主 未保留: ' + JSON.stringify(riskDom.execTabs));
          } else {
            pass('决策模式页包含风险模式/平衡模式/稳重模式三选一，且保留 AI建议/AI自主执行方式');
          }

          await evalJS(`(() => { document.querySelector('#aiRiskSeg button[data-r="conservative"]').click(); return true; })()`);
          await waitForJS(
            '切换为稳重模式并即时保存',
            `window.S && S.riskSaved === 'conservative' && S.me && S.me.user && S.me.user.risk_level === 'conservative' && document.querySelector('#aiRiskSeg button[data-r="conservative"]')?.classList.contains('on')`,
          );
          const stableHint = await evalJS(`(document.getElementById('aiRiskHint')?.innerText || '').trim()`);
          if (!/以稳为主|稳重模式/.test(stableHint) || !stableHint.includes('ST')) {
            fail('稳重模式说明未更新: ' + stableHint);
          } else {
            pass('切换稳重模式即时保存并更新说明: ' + stableHint);
          }

          await evalJS(`(() => { go('settings'); return true; })()`);
          await waitForJS(
            '设置页风险风格同步',
            `document.getElementById('s-settings')?.classList.contains('on') && document.querySelector('#riskSeg button[data-r="conservative"]')?.classList.contains('on') && !!document.getElementById('profileModeSeg')`,
          );
          const settingsDom = await evalJS(`(() => {
            const btns = [...document.querySelectorAll('#riskSeg button')];
            const labels = [...document.querySelectorAll('#set-profile .field > label')].map((x) => (x.textContent || '').trim());
            return {
              labels: btns.map((b) => (b.textContent || '').trim()),
              active: btns.filter((b) => b.classList.contains('on')).map((b) => b.dataset.r || ''),
              fieldLabels: labels,
              oldRiskText: /风险偏好/.test(document.getElementById('set-profile')?.innerText || ''),
              execButtons: [...document.querySelectorAll('#profileModeSeg button')].map((b) => (b.textContent || '').trim()),
            };
          })()`);
          if (settingsDom.labels.join(',') !== '风险模式,平衡模式,稳重模式' || settingsDom.active.join(',') !== 'conservative') {
            fail('设置页风险风格未同步: ' + JSON.stringify(settingsDom));
          } else if (!settingsDom.fieldLabels.includes('执行方式') || settingsDom.oldRiskText) {
            fail('设置页仍使用旧“风险偏好/决策模式”标签: ' + JSON.stringify(settingsDom));
          } else if (settingsDom.execButtons.join(',') !== 'AI建议,AI自主') {
            fail('设置页执行方式按钮异常: ' + JSON.stringify(settingsDom.execButtons));
          } else {
            pass('设置页风险风格与 AI 决策页同步，旧标签已收敛');
          }

          await evalJS(`(() => { go('ai'); return true; })()`);
          await waitForJS(
            '切回决策模式页',
            `document.getElementById('s-ai')?.classList.contains('on') && !!document.querySelector('#aiRiskSeg button[data-r="aggressive"]')`,
          );
          await evalJS(`(() => { document.querySelector('#aiRiskSeg button[data-r="aggressive"]').click(); return true; })()`);
          await waitForJS(
            '风险模式二次确认弹窗',
            `document.getElementById('aglModal')?.classList.contains('on') && /切换到「风险模式」/.test(document.getElementById('aglModalCard')?.innerText || '')`,
          );
          const confirmText = await evalJS(`(document.getElementById('aglModalCard')?.innerText || '').replace(/\\s+/g, ' ').trim()`);
          await evalJS(`(() => { const b = document.querySelector('#aglModal .modal-actions button.primary'); if (!b) throw new Error('缺少确认切换按钮'); b.click(); return true; })()`);
          await waitForJS(
            '确认后切换为风险模式',
            `window.S && S.riskSaved === 'aggressive' && S.me && S.me.user && S.me.user.risk_level === 'aggressive' && document.querySelector('#aiRiskSeg button[data-r="aggressive"]')?.classList.contains('on')`,
          );
          if (!/可接受一定风险|波动与回撤可能加大/.test(confirmText)) {
            fail('风险模式确认弹窗缺少风险说明: ' + confirmText);
          } else {
            pass('风险模式切换有二次确认，确认后保存生效到后端');
          }
          await sleep(300);
        } catch (e) {
          fail('风险风格交互失败: ' + e.message);
        }
      }

      if (opts.full) {
        // 阶段 4：AI 模型配置页不得预置任何大模型默认值；显式填写才保存。
        try {
          await evalJS(`(() => { go('settings'); return true; })()`);
          await waitForJS(
            '设置页加载 AI 模型入口',
            `document.getElementById('s-settings')?.classList.contains('on') && typeof setSettingTab === 'function'`,
          );
          await evalJS(`(() => { setSettingTab('llm'); return true; })()`);
          await waitForJS(
            'AI 模型配置页显示',
            `document.getElementById('set-llm')?.classList.contains('on') && !!document.getElementById('llmBase')`,
          );
          const llmLayout = await evalJS(`(() => {
            const s = document.getElementById('llmChoice')?.getBoundingClientRect();
            const b = document.getElementById('llmChoiceSave')?.getBoundingClientRect();
            return {
              tabSelect: !!document.getElementById('llmTabSelect'),
              tabAdd: !!document.getElementById('llmTabAdd'),
              selectBlock: !!document.getElementById('llmSelectBlock'),
              addBlock: !!document.getElementById('llmAddBlock'),
              ownSelect: !!document.getElementById('llmOwnSelect'),
              modelSelect: !!document.getElementById('llmChoice') && document.getElementById('llmChoice').tagName === 'SELECT',
              selectOn: document.getElementById('llmSelectBlock')?.classList.contains('on') === true,
              addOn: document.getElementById('llmAddBlock')?.classList.contains('on') === true,
              buttonBelow: !!(s && b && b.top >= s.bottom - 1),
              overflow: document.documentElement.scrollWidth > window.innerWidth + 1,
            };
          })()`);
          if (!llmLayout.tabSelect || !llmLayout.tabAdd || !llmLayout.selectBlock || !llmLayout.addBlock || !llmLayout.ownSelect || !llmLayout.modelSelect || !llmLayout.selectOn || llmLayout.addOn || !llmLayout.buttonBelow || llmLayout.overflow) {
            fail('AI 模型没有按 Tab 分块布局或出现横向溢出: ' + JSON.stringify(llmLayout));
          } else {
            pass('AI 模型按 Tab 分为“选择大模型 / 新增大模型”两个子容器');
          }
          const llmDom = await evalJS(`(() => {
            const pane = document.getElementById('set-llm');
            const html = pane?.innerHTML || '';
            const llm = (window.S && S.me && S.me.llm) || {};
            const models = Array.isArray(llm.models) ? llm.models : [];
            const personalModels = Array.isArray(llm.personal_models) ? llm.personal_models : [];
            const leaked = models.some(m => m && (Object.prototype.hasOwnProperty.call(m, 'base_url') || Object.prototype.hasOwnProperty.call(m, 'api_key') || Object.prototype.hasOwnProperty.call(m, 'model_deep') || Object.prototype.hasOwnProperty.call(m, 'provider')));
            return {
              provider: document.getElementById('llmProvider')?.value || '',
              model: document.getElementById('llmModel')?.value || '',
              base: document.getElementById('llmBase')?.value || '',
              budget: document.getElementById('llmBudget')?.value || '',
              web: !!document.getElementById('llmWeb')?.checked,
              key: document.getElementById('llmKey')?.value || '',
              keyPlaceholder: document.getElementById('llmKey')?.placeholder || '',
              modelPlaceholder: document.getElementById('llmModel')?.placeholder || '',
              choice: document.getElementById('llmChoice')?.value ?? null,
              selectedModelID: typeof llm.selected_model_id === 'string' ? llm.selected_model_id : '',
              platformModels: models.map(m => String(m && m.id || '')).filter(Boolean),
              personalModels: personalModels.map(m => ({id:Number(m && m.id || 0), name:String(m && m.name || '')})),
              defaultModelID: String(llm.default_model_id || ''),
              platformEnabled: llm.platform_enabled !== false,
              platformInternalLeak: leaked,
              hardcoded: /gpt-4o|deepseek-chat|api\\.openai\\.com|sk-\\.\\.\\./i.test(html),
              allow: !!llm.allow_override,
            };
          })()`);
          if (llmDom.provider !== '' || llmDom.model !== '' || llmDom.base !== '' || llmDom.budget !== '' || llmDom.web || llmDom.key) {
            fail('新用户 AI 模型页存在预置默认值: ' + JSON.stringify(llmDom));
          } else if (llmDom.personalModels.length) {
            fail('新用户不应存在已保存的个人模型: ' + JSON.stringify(llmDom));
          } else if (llmDom.hardcoded) {
            fail('AI 模型页仍含写死的大模型配置示例: ' + JSON.stringify(llmDom));
          } else {
            pass('AI 模型页无预置服务商/模型/地址/预算/Key/联网默认值');
          }
          if (llmDom.platformInternalLeak) {
            fail('平台模型列表泄露了内部配置字段: ' + JSON.stringify(llmDom));
          } else if (llmDom.platformModels.length && llmDom.selectedModelID === '' && llmDom.choice !== '') {
            fail('未选择模型时下拉不应预选具体平台模型: ' + JSON.stringify(llmDom));
          } else {
            pass('平台模型列表仅含展示信息，未泄露地址/协议/内部模型名/密钥');
          }
          if (llmDom.platformModels.length) {
            const target = llmDom.platformModels[llmDom.platformModels.length - 1];
            await evalJS(`(() => { const s=document.getElementById('llmChoice'); s.value=${JSON.stringify(target)}; onLLMChoiceChange(); return true; })()`);
            await evalJS(`saveLLMChoice()`);
            await waitForJS(
              '玩家选择平台模型生效',
              `window.S && S.me && S.me.llm && S.me.llm.selected_model_id === ${JSON.stringify(target)} && S.me.llm.active_model_id === ${JSON.stringify(target)}`,
            );
            pass(`玩家可自由选择平台模型并生效: ${target}`);
            if (llmDom.defaultModelID) {
              await evalJS(`(() => { const s=document.getElementById('llmChoice'); s.value=''; onLLMChoiceChange(); return true; })()`);
              await evalJS(`saveLLMChoice()`);
              await waitForJS(
                '玩家切回平台默认模型生效',
                `window.S && S.me && S.me.llm && S.me.llm.selected_model_id === '' && S.me.llm.active_source === 'platform'`,
              );
              pass('玩家可切回平台默认模型');
            }
          }
          if (llmDom.allow) {
            await evalJS(`(() => { llmTab('add'); return true; })()`);
            await evalJS(`(() => {
              const add = document.getElementById('llmOwnNew');
              if (add) add.click();
              document.getElementById('llmProvider').value = 'openai-compat';
              document.getElementById('llmBase').value = 'https://llm.example/v1';
              document.getElementById('llmModel').value = 'smoke-model';
              document.getElementById('llmBudget').value = '2.5';
              document.getElementById('llmKey').value = 'smoke-key';
              document.getElementById('llmWeb').checked = true;
              return true;
            })()`);
            await evalJS(`saveLLM()`);
            await waitForJS(
              '第一个个人模型保存并生效',
              `window.S && S.me && S.me.llm && Array.isArray(S.me.llm.personal_models) && S.me.llm.personal_models.length === 1 && S.me.llm.personal_models[0].model_deep === 'smoke-model' && S.me.llm.personal_models[0].provider === 'openai-compat' && S.me.llm.personal_models[0].base_url === 'https://llm.example/v1' && S.me.llm.personal_models[0].daily_budget === 2.5 && S.me.llm.personal_models[0].web_search === true && String(S.me.llm.selected_model_id || '').indexOf('self:') === 0`,
            );
            const firstID = await evalJS(`(() => { const m=(S.me.llm.personal_models||[])[0]||{}; return Number(m.id)||0; })()`);
            await evalJS(`(() => {
              const add = document.getElementById('llmOwnNew');
              if (add) add.click();
              document.getElementById('llmProvider').value = 'anthropic';
              document.getElementById('llmBase').value = 'https://llm.example/v2';
              document.getElementById('llmModel').value = 'smoke-model-2';
              document.getElementById('llmBudget').value = '3';
              document.getElementById('llmKey').value = 'smoke-key-2';
              document.getElementById('llmWeb').checked = false;
              return true;
            })()`);
            await evalJS(`saveLLM()`);
            await waitForJS(
              '第二个个人模型保存并生效',
              `window.S && S.me && S.me.llm && Array.isArray(S.me.llm.personal_models) && S.me.llm.personal_models.length === 2 && S.me.llm.personal_models.some(function(m){return m.model_deep === 'smoke-model-2'}) && String(S.me.llm.selected_model_id || '').indexOf('self:') === 0 && String(S.me.llm.selected_model_id) !== ${JSON.stringify('self:' + firstID)}`,
            );
            await evalJS(`(() => { const s=document.getElementById('llmOwnSelect'); s.value=${JSON.stringify('self:' + firstID)}; onLLMOwnSelect(s.value); return true; })()`);
            await waitForJS('从下拉选择已保存模型回填表单', `document.getElementById('llmModel')?.value === 'smoke-model' && document.getElementById('llmName')?.value === 'smoke-model'`);
            pass('从「我的模型」下拉框选择已保存模型后可回填其配置');
            await evalJS(`(() => {
              llmTab('select');
              const s=document.getElementById('llmChoice');
              s.value=${JSON.stringify('self:' + firstID)};
              onLLMChoiceChange();
              return true;
            })()`);
            await evalJS(`saveLLMChoice()`);
            await waitForJS(
              '切换个人模型生效',
              `window.S && S.me && S.me.llm && S.me.llm.selected_model_id === ${JSON.stringify('self:' + firstID)} && S.me.llm.active_model_id === ${JSON.stringify('self:' + firstID)}`,
            );
            pass('玩家可添加多个个人模型、下拉切换并持久化');
            // 删除第二个模型，验证列表可管理且删除后保留第一个。
            // 通过 API 删除第二个模型，避免依赖具体 UI 控件实现；同时验证选择回退。
            const secondID = Number((await evalJS(`(() => { const m=(S.me.llm.personal_models||[]).filter(function(x){return x.model_deep === 'smoke-model-2'})[0]||{}; return Number(m.id)||0; })()`)));
            if (secondID) {
              await evalJS(`(async () => { const r=await fetch('/api/me/llm/personal?id=' + ${secondID}, {method:'DELETE'}); if(!r.ok) throw new Error('delete failed '+r.status); await loadMe(); return true; })()`);
              await waitForJS(
                '删除个人模型后列表与选择回退',
                `window.S && S.me && S.me.llm && S.me.llm.personal_models.length === 1 && S.me.llm.selected_model_id === ${JSON.stringify('self:' + firstID)}`,
              );
            }
            pass('删除个人模型后保留其余模型与选择');

            // 刷新页面后，「我的模型」表单必须回到空白状态；只有从列表选择后才回填。
            await evalJS(`(() => { location.reload(); return true; })()`).catch(() => {});
            await sleep(1800);
            await waitForJS('刷新后重新进入应用', `!!window.S && !!S.me && !!document.getElementById('s-home')`);
            await evalJS(`(() => { go('settings'); setSettingTab('llm'); return true; })()`);
  await waitForJS('刷新后 AI 模型设置页显示', `document.getElementById('set-llm')?.classList.contains('on') && !!document.getElementById('llmOwnSelect') && !!document.getElementById('llmFormTitle')`);
            await evalJS(`(() => { llmTab('add'); return true; })()`);
            const blankForm = await evalJS(`(() => ({
              ownSelect: document.getElementById('llmOwnSelect')?.value ?? null,
              ownOptions: document.querySelectorAll('#llmOwnSelect option').length,
              formTitle: document.getElementById('llmFormTitle')?.innerText || '',
              name: document.getElementById('llmName')?.value || '',
              provider: document.getElementById('llmProvider')?.value || '',
              model: document.getElementById('llmModel')?.value || '',
              base: document.getElementById('llmBase')?.value || '',
              budget: document.getElementById('llmBudget')?.value || '',
              key: document.getElementById('llmKey')?.value || '',
              hasSavedModel: (S.me.llm.personal_models || []).length > 0,
            }))()`);
            if (!blankForm.hasSavedModel) {
              fail('刷新后应仍存在已保存的个人模型');
            } else if (blankForm.ownSelect !== '' || blankForm.ownOptions < 2 || blankForm.formTitle !== '新增我的大模型' || blankForm.name || blankForm.provider || blankForm.model || blankForm.base || blankForm.budget || blankForm.key) {
              fail('我的模型表单默认不应回填已保存模型数据: ' + JSON.stringify(blankForm));
            } else {
              pass('我的模型表单默认空白，未选择列表项时不回填数据');
            }
          }
        } catch (e) {
          let debug = '';
          try {
            debug = await evalJS(
              `JSON.stringify({llm:(window.S&&S.me&&S.me.llm)||null,toast:(document.querySelector('#toast')||{}).innerText||''})`,
            );
          } catch {
            // ignore debug failure
          }
          fail('AI 模型配置页交互失败: ' + e.message + ' debug=' + debug);
        }
      }

      if (consoleErrors.length || pageExceptions.length) {
        const failedResponses = responses.filter((r) => r.status >= 400).map((r) => ({ status: r.status, url: r.url, type: r.type }));
        fail('全流程存在控制台错误: ' + JSON.stringify({ consoleErrors, pageExceptions, failedResponses }));
      } else {
        pass('全流程无控制台错误、无未捕获异常');
      }
    }
  } catch (e) {
    fail('冒烟执行异常: ' + (e?.stack || e?.message || String(e)));
  } finally {
    try {
      cdp?.close();
    } catch {
      // ignore
    }
    if (chrome) {
      try {
        chrome.kill();
      } catch {
        // ignore
      }
      await sleep(200);
    }
    try {
      await fsp.rm(userDataDir, { recursive: true, force: true });
    } catch {
      // ignore
    }
    if (failures.length && stderrTail.trim()) {
      console.error('--- Chrome stderr (tail) ---\n' + stderrTail.trim());
    }
  }

  if (failures.length) {
    console.error(`\nFAILED: ${failures.length} 项检查未通过`);
    process.exit(1);
  }
  console.log('\nPASS: 玩家端 CDP 冒烟通过');
  process.exit(0);
}

main().catch((e) => {
  console.error('FAIL 未捕获错误: ' + (e?.stack || e?.message || String(e)));
  process.exit(1);
});
