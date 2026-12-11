#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""P5 工具公共库：HTTP 调用、临时账号、进程内存、统计与报告输出。

只读为主；不接管浏览器、不截屏；不写入生产数据库。
"""
import ctypes
import ctypes.wintypes
import json
import os
import subprocess
import time
import urllib.error
import urllib.request
import http.cookiejar

BASE = "http://127.0.0.1:8800"
ADMIN = "http://127.0.0.1:8900"
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))


def make_op():
    return urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()))


def call(op, base, path, method="GET", body=None, timeout=30):
    """返回 (status, payload, elapsed_ms)。payload 解析失败时返回原始文本。"""
    data = None if body is None else json.dumps(body).encode()
    req = urllib.request.Request(base + path, data=data, method=method)
    if data is not None:
        req.add_header("Content-Type", "application/json")
    t0 = time.perf_counter()
    try:
        with op.open(req, timeout=timeout) as r:
            raw = r.read().decode("utf-8", "replace")
            status = r.status
    except urllib.error.HTTPError as e:
        raw = e.read().decode("utf-8", "replace")
        status = e.code
    except Exception as e:  # 网络错误
        return 0, {"error": str(e)}, (time.perf_counter() - t0) * 1000
    ms = (time.perf_counter() - t0) * 1000
    try:
        return status, json.loads(raw) if raw else {}, ms
    except Exception:
        return status, {"raw": raw[:500]}, ms


def register_temp_user(op, prefix, password="QaP5!2026", fund=100000):
    user = "%s_%d" % (prefix, int(time.time()))
    st, d, _ = call(op, BASE, "/api/register", "POST",
                    {"username": user, "password": password, "nickname": prefix})
    uid = d.get("user_id")
    if not uid:
        raise RuntimeError("注册临时账号失败: %s %s" % (st, d))
    if fund:
        call(op, BASE, "/api/fund", "POST", {"amount": fund})
    return user, uid, password


def admin_login(op, user="admin", password="sherry"):
    st, d, _ = call(op, ADMIN, "/api/admin/login", "POST", {"username": user, "password": password})
    if st != 200 or not d.get("ok", True):
        raise RuntimeError("管理员登录失败: %s %s" % (st, d))
    return d


def purge_user(admin_op, uid, username, password="sherry", reason="P5 自动化临时账号"):
    call(admin_op, ADMIN, "/api/admin/users", "POST",
         {"user_id": uid, "action": "delete", "mode": "soft", "confirm_username": username, "reason": reason})
    st, d, _ = call(admin_op, ADMIN, "/api/admin/users", "POST",
                    {"user_id": uid, "action": "delete", "mode": "purge", "confirm_username": username,
                     "reason": reason, "password": password})
    return st, d


def percentiles(values, ps=(50, 90, 95, 99)):
    if not values:
        return {("p%d" % p): 0.0 for p in ps}
    s = sorted(values)
    out = {}
    for p in ps:
        idx = min(len(s) - 1, max(0, int(round(p / 100.0 * (len(s) - 1)))))
        out["p%d" % p] = round(s[idx], 2)
    return out


def find_pids(image="web2_v"):
    """用 tasklist 查找服务进程 PID（不依赖 psutil）。"""
    try:
        out = subprocess.run(["tasklist", "/FO", "CSV", "/NH"], capture_output=True, text=True, timeout=20).stdout
    except Exception:
        return []
    pids = []
    for line in out.splitlines():
        parts = [p.strip('"') for p in line.split('","')]
        if len(parts) >= 2 and parts[0].lower().startswith(image):
            try:
                pids.append(int(parts[1]))
            except ValueError:
                pass
    return pids


class _PMC(ctypes.Structure):
    _fields_ = [
        ("cb", ctypes.wintypes.DWORD),
        ("PageFaultCount", ctypes.wintypes.DWORD),
        ("PeakWorkingSetSize", ctypes.c_size_t),
        ("WorkingSetSize", ctypes.c_size_t),
        ("QuotaPeakPagedPoolUsage", ctypes.c_size_t),
        ("QuotaPagedPoolUsage", ctypes.c_size_t),
        ("QuotaPeakNonPagedPoolUsage", ctypes.c_size_t),
        ("QuotaNonPagedPoolUsage", ctypes.c_size_t),
        ("PagefileUsage", ctypes.c_size_t),
        ("PeakPagefileUsage", ctypes.c_size_t),
    ]


def proc_memory_mb(pid):
    """读取进程工作集内存（MB）；失败返回 None。"""
    try:
        k32 = ctypes.WinDLL("kernel32", use_last_error=True)
        psapi = ctypes.WinDLL("psapi", use_last_error=True)
        h = k32.OpenProcess(0x0410, False, pid)
        if not h:
            return None
        pmc = _PMC()
        pmc.cb = ctypes.sizeof(_PMC)
        ok = psapi.GetProcessMemoryInfo(h, ctypes.byref(pmc), pmc.cb)
        k32.CloseHandle(h)
        if not ok:
            return None
        return round(pmc.WorkingSetSize / 1048576.0, 1)
    except Exception:
        return None


def db_size_mb(path=None):
    p = path or os.path.join(ROOT, "data", "aiguling.db")
    try:
        return round(os.path.getsize(p) / 1048576.0, 2)
    except Exception:
        return None


def ensure_dir(path):
    os.makedirs(path, exist_ok=True)
    return path


def write_json(path, obj):
    with open(path, "w", encoding="utf-8") as f:
        json.dump(obj, f, ensure_ascii=False, indent=2)


def write_md(path, lines):
    with open(path, "w", encoding="utf-8") as f:
        f.write("\n".join(lines) + "\n")
