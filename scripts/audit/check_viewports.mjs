#!/usr/bin/env node
/* 三视角与 reduced-motion 验收：用 Edge/Chrome DevTools Protocol。
 *
 * 检查 360 / 768 / 1280 三档视口下每个站点页面是否产生横向滚动；
 * 另在 reduced-motion 下打开代表性图表页，确认媒体查询生效并留存截图。
 *
 * 用法：
 *   node scripts/audit/check_viewports.mjs --pages ch2,ch3 --widths 360,768,1280 --shots
 *   node scripts/audit/check_viewports.mjs
 */

import http from "node:http";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { spawn } from "node:child_process";

const ROOT = path.resolve(import.meta.dirname, "..", "..");
const SITE = path.join(ROOT, "docs", "v1", "site");
const REPORT = path.join(ROOT, "docs", "v1", "plans", "2026-12-03-v1-viewport-report.json");
const SHOT_DIR = path.join(ROOT, "docs", "v1", "plans", "screenshots");
const EDGE_CANDIDATES = [
  process.env.EDGE_PATH,
  "C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe",
  "C:\\Program Files\\Microsoft\\Edge\\Application\\msedge.exe",
  "C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe",
].filter(Boolean);

const args = process.argv.slice(2);
function argValue(name, fallback) {
  const index = args.indexOf(name);
  return index >= 0 && args[index + 1] ? args[index + 1] : fallback;
}
const widths = argValue("--widths", "360,768,1280").split(",").map((value) => Number(value.trim()));
const pageArg = argValue("--pages", "");
const pages = pageArg
  ? pageArg.split(",").map((value) => value.trim()).filter(Boolean).map((value) => value.endsWith(".html") ? value : `${value}.html`)
  : fs.readdirSync(SITE).filter((name) => name.endsWith(".html")).sort();
const wantShots = args.includes("--shots");
const reducedPages = argValue("--reduced", "ch2,ch3").split(",").map((value) => value.trim());

const MIME = {
  ".html": "text/html; charset=utf-8",
  ".css": "text/css; charset=utf-8",
  ".js": "text/javascript; charset=utf-8",
  ".mjs": "text/javascript; charset=utf-8",
  ".json": "application/json; charset=utf-8",
  ".svg": "image/svg+xml",
  ".png": "image/png",
  ".jpg": "image/jpeg",
  ".woff2": "font/woff2",
  ".woff": "font/woff",
  ".ttf": "font/ttf",
  ".map": "application/json",
};

function serve() {
  const server = http.createServer((request, response) => {
    const pathname = decodeURIComponent(new URL(request.url, "http://127.0.0.1").pathname);
    const relative = pathname === "/" ? "index.html" : pathname.replace(/^\/+/, "");
    const file = path.resolve(SITE, relative);
    if (!file.startsWith(SITE + path.sep) || !fs.existsSync(file) || !fs.statSync(file).isFile()) {
      response.writeHead(404);
      response.end("not found");
      return;
    }
    response.writeHead(200, { "content-type": MIME[path.extname(file).toLowerCase()] || "application/octet-stream" });
    fs.createReadStream(file).pipe(response);
  });
  return new Promise((resolve) => {
    server.listen(0, "127.0.0.1", () => resolve({ server, port: server.address().port }));
  });
}

function findBrowser() {
  const found = EDGE_CANDIDATES.find((candidate) => fs.existsSync(candidate));
  if (!found) throw new Error("找不到 Edge/Chrome，可用 EDGE_PATH 指定路径");
  return found;
}

async function waitForPort(userDataDir, timeout = 20000) {
  const portFile = path.join(userDataDir, "DevToolsActivePort");
  const start = Date.now();
  while (Date.now() - start < timeout) {
    if (fs.existsSync(portFile)) {
      const [port, browserPath] = fs.readFileSync(portFile, "utf8").trim().split(/\r?\n/);
      if (port && browserPath) return { port: Number(port), browserPath };
    }
    await new Promise((resolve) => setTimeout(resolve, 100));
  }
  throw new Error("浏览器没有在超时前打开 DevTools 端口");
}

class CDP {
  constructor(socket) {
    this.socket = socket;
    this.nextId = 1;
    this.pending = new Map();
    this.listeners = new Map();
    socket.addEventListener("message", (event) => {
      const message = JSON.parse(event.data);
      if (message.id && this.pending.has(message.id)) {
        const { resolve, reject } = this.pending.get(message.id);
        this.pending.delete(message.id);
        if (message.error) reject(new Error(message.error.message));
        else resolve(message.result);
        return;
      }
      if (message.method && this.listeners.has(message.method)) {
        for (const listener of this.listeners.get(message.method)) listener(message.params, message.sessionId);
      }
    });
  }
  send(method, params = {}, sessionId) {
    const id = this.nextId++;
    return new Promise((resolve, reject) => {
      this.pending.set(id, { resolve, reject });
      const message = { id, method, params };
      if (sessionId) message.sessionId = sessionId;
      this.socket.send(JSON.stringify(message));
    });
  }
  on(method, listener) {
    if (!this.listeners.has(method)) this.listeners.set(method, new Set());
    this.listeners.get(method).add(listener);
    return () => this.listeners.get(method).delete(listener);
  }
}

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

async function evaluate(client, sessionId, expression, awaitPromise = false) {
  const result = await client.send(
    "Runtime.evaluate",
    { expression, awaitPromise, returnByValue: true, userGesture: true },
    sessionId,
  );
  if (result.exceptionDetails) throw new Error(result.exceptionDetails.text || "页面脚本执行失败");
  return result.result?.value;
}

async function waitReady(client, sessionId) {
  const expression = `new Promise(function (resolve) {
    if (document.readyState === 'complete') resolve(true);
    else window.addEventListener('load', function () { resolve(true); }, { once: true });
  })`;
  for (let attempt = 0; attempt < 30; attempt += 1) {
    try {
      await evaluate(client, sessionId, expression, true);
      return;
    } catch {
      await sleep(100);
    }
  }
  throw new Error("页面加载超时");
}

async function inspectViewport(client, sessionId) {
  return evaluate(client, sessionId, `(() => {
    const viewport = window.innerWidth;
    const doc = document.documentElement;
    const body = document.body;
    const offenders = [];
    document.querySelectorAll('body *').forEach((element) => {
      const style = getComputedStyle(element);
      if (style.display === 'none' || style.visibility === 'hidden') return;
      const rect = element.getBoundingClientRect();
      if (rect.width <= 0 || rect.height <= 0) return;
      if (rect.right <= viewport + 1) return;
      if (rect.left < 0) return;
      offenders.push({
        tag: element.tagName.toLowerCase(),
        cls: String(element.className || '').slice(0, 80),
        right: Math.round(rect.right),
        width: Math.round(rect.width),
      });
    });
    return {
      viewport,
      scrollWidth: Math.max(doc.scrollWidth, body ? body.scrollWidth : 0),
      clientWidth: doc.clientWidth,
      overflow: Math.max(doc.scrollWidth, body ? body.scrollWidth : 0) > viewport + 1,
      offenders: offenders.slice(0, 8),
    };
  })()`);
}

async function capture(client, sessionId, filename) {
  const result = await client.send("Page.captureScreenshot", { format: "png", captureBeyondViewport: false }, sessionId);
  fs.mkdirSync(path.dirname(filename), { recursive: true });
  fs.writeFileSync(filename, Buffer.from(result.data, "base64"));
}

async function main() {
  if (!fs.existsSync(SITE)) throw new Error(`站点目录不存在：${SITE}`);
  const { server, port } = await serve();
  const browserPath = findBrowser();
  const userDataDir = fs.mkdtempSync(path.join(os.tmpdir(), "llm-lab-viewport-"));
  const browser = spawn(browserPath, [
    "--headless=new",
    "--disable-gpu",
    "--no-first-run",
    "--no-default-browser-check",
    "--remote-debugging-port=0",
    `--user-data-dir=${userDataDir}`,
    "about:blank",
  ], { stdio: "ignore" });

  try {
    const { port: debugPort, browserPath: wsPath } = await waitForPort(userDataDir);
    const socket = new WebSocket(`ws://127.0.0.1:${debugPort}${wsPath}`);
    await new Promise((resolve, reject) => {
      socket.addEventListener("open", resolve, { once: true });
      socket.addEventListener("error", reject, { once: true });
    });
    const client = new CDP(socket);
    const { targetId } = await client.send("Target.createTarget", { url: "about:blank" });
    const { sessionId } = await client.send("Target.attachToTarget", { targetId, flatten: true });
    await client.send("Page.enable", {}, sessionId);
    await client.send("Runtime.enable", {}, sessionId);

    const results = [];
    const failures = [];
    for (const width of widths) {
      await client.send(
        "Emulation.setDeviceMetricsOverride",
        { width, height: width <= 768 ? 900 : 900, deviceScaleFactor: 1, mobile: false },
        sessionId,
      );
      await client.send("Emulation.setEmulatedMedia", { features: [] }, sessionId);
      for (const page of pages) {
        const url = `http://127.0.0.1:${port}/${page}`;
        await client.send("Page.navigate", { url }, sessionId);
        await waitReady(client, sessionId);
        const check = await inspectViewport(client, sessionId);
        results.push({ width, page, ...check });
        if (args.includes("--debug") && check.overflow) {
          const chain = await evaluate(client, sessionId, `(() => {
            const node = document.querySelector('pre code');
            const out = [];
            let current = node;
            while (current && current !== document.documentElement) {
              const rect = current.getBoundingClientRect();
              const style = getComputedStyle(current);
              out.push({
                tag: current.tagName.toLowerCase(),
                cls: String(current.className || '').slice(0, 60),
                width: Math.round(rect.width),
                right: Math.round(rect.right),
                scrollWidth: current.scrollWidth,
                clientWidth: current.clientWidth,
                overflowX: style.overflowX,
                display: style.display,
                minWidth: style.minWidth,
                contain: style.contain
              });
              current = current.parentElement;
            }
            return out;
          })()`);
          const bad = await evaluate(client, sessionId, `(() => {
            return [...document.querySelectorAll('.chapter-main *')]
              .map((element) => {
                const rect = element.getBoundingClientRect();
                return {
                  tag: element.tagName.toLowerCase(),
                  cls: String(element.className || '').slice(0, 60),
                  text: (element.textContent || '').trim().slice(0, 40),
                  right: Math.round(rect.right),
                  width: Math.round(rect.width)
                };
              })
              .filter((item) => item.right > 330)
              .slice(0, 20);
          })()`);
          console.error(JSON.stringify({ page, width, bad }, null, 2));
        }
        if (check.overflow) {
          failures.push({ width, page, scrollWidth: check.scrollWidth, offenders: check.offenders });
        }
        if (wantShots && ["index.html", "ch0.html", "ch1.html", "ch2.html", "ch3.html"].includes(page)) {
          await capture(client, sessionId, path.join(SHOT_DIR, `${width}-${page.replace(/\.html$/, "")}.png`));
        }
      }
    }

    const reduced = [];
    await client.send(
      "Emulation.setDeviceMetricsOverride",
      { width: 1280, height: 900, deviceScaleFactor: 1, mobile: false },
      sessionId,
    );
    await client.send(
      "Emulation.setEmulatedMedia",
      { features: [{ name: "prefers-reduced-motion", value: "reduce" }] },
      sessionId,
    );
    for (const name of reducedPages) {
      const page = name.endsWith(".html") ? name : `${name}.html`;
      await client.send("Page.navigate", { url: `http://127.0.0.1:${port}/${page}` }, sessionId);
      await waitReady(client, sessionId);
      const state = await evaluate(client, sessionId, `(() => ({
        reduced: matchMedia('(prefers-reduced-motion: reduce)').matches,
        charts: document.querySelectorAll('[data-chart]').length,
        stages: document.querySelectorAll('.chart-stage').length,
        runningAnimations: document.getAnimations().filter((item) => item.playState === 'running').length
      }))()`);
      reduced.push({ page, ...state });
      if (wantShots) {
        await capture(client, sessionId, path.join(SHOT_DIR, `reduced-1280-${page.replace(/\.html$/, "")}.png`));
      }
      if (!state.reduced) failures.push({ page, reducedMotion: "媒体查询未生效" });
    }

    const report = {
      generatedAt: new Date().toISOString(),
      browser: browserPath,
      site: SITE,
      pages: pages.length,
      widths,
      failures,
      results,
      reduced,
    };
    fs.mkdirSync(path.dirname(REPORT), { recursive: true });
    fs.writeFileSync(REPORT, `${JSON.stringify(report, null, 2)}\n`, "utf8");
    console.log(`OK: ${pages.length} 页 × ${widths.length} 档视口，横向溢出 ${failures.length} 处；报告 ${REPORT}`);
    if (failures.length) {
      for (const failure of failures.slice(0, 20)) console.error(JSON.stringify(failure));
      process.exitCode = 1;
    }
  } finally {
    browser.kill();
    await sleep(500);
    server.close();
    try {
      fs.rmSync(userDataDir, { recursive: true, force: true, maxRetries: 8, retryDelay: 200 });
    } catch {
      /* Edge 退出时可能还持有缓存文件；报告已写完，不因清理失败误报。 */
    }
  }
}

main().catch((error) => {
  console.error(error.stack || error.message);
  process.exitCode = 1;
});
