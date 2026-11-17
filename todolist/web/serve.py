#!/usr/bin/env python3
"""TodoList 前端开发服务器。

作用：
  1. 托管 web/ 下的静态页面；
  2. 把 /api/* 反向代理到后端（默认 http://127.0.0.1:8888）。

为什么要代理：后端使用 HttpOnly Cookie + Session 鉴权，并且没有开启 CORS，
页面和接口必须同源才能带上 Cookie。这个脚本只做转发，不修改后端任何代码。

用法：
  python web/serve.py                    # http://127.0.0.1:3000
  python web/serve.py --port 8080        # 换端口
  python web/serve.py --backend http://127.0.0.1:9000
"""

from __future__ import annotations

import argparse
import json
import os
import sys
import urllib.error
import urllib.request
from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer

ROOT = os.path.dirname(os.path.abspath(__file__))
BACKEND = "http://127.0.0.1:8888"

# 这些头由本服务器自己处理，不再转发
HOP_BY_HOP = {
    "connection",
    "keep-alive",
    "proxy-authenticate",
    "proxy-authorization",
    "te",
    "trailers",
    "transfer-encoding",
    "upgrade",
    "content-length",
}

FORWARD_REQUEST_HEADERS = ("Content-Type", "Accept", "Cookie", "User-Agent")


class Handler(SimpleHTTPRequestHandler):
    backend = BACKEND
    server_version = "TodoListWeb/1.0"
    protocol_version = "HTTP/1.1"

    def do_GET(self):
        self._route()

    def do_HEAD(self):
        self._route()

    def do_POST(self):
        self._route()

    def do_PUT(self):
        self._route()

    def do_DELETE(self):
        self._route()

    def do_PATCH(self):
        self._route()

    # ---------- 路由 ----------

    def _route(self):
        if self.path == "/api" or self.path.startswith("/api/"):
            self._proxy()
            return
        if self.command == "GET":
            super().do_GET()
        elif self.command == "HEAD":
            super().do_HEAD()
        else:
            self._send_json(405, {"error": "静态资源只支持 GET / HEAD"})

    # ---------- 反向代理 ----------

    def _proxy(self):
        try:
            length = int(self.headers.get("Content-Length") or 0)
        except ValueError:
            length = 0
        body = self.rfile.read(length) if length > 0 else None

        url = self.backend + self.path
        request = urllib.request.Request(url, data=body, method=self.command)
        for name in FORWARD_REQUEST_HEADERS:
            value = self.headers.get(name)
            if value:
                request.add_header(name, value)

        try:
            with urllib.request.urlopen(request, timeout=20) as upstream:
                self._relay(upstream)
        except urllib.error.HTTPError as exc:
            # 4xx / 5xx 也需要把响应体交给页面
            try:
                self._relay(exc)
            finally:
                exc.close()
        except (urllib.error.URLError, TimeoutError, OSError) as exc:
            reason = getattr(exc, "reason", exc)
            self._send_json(
                502,
                {
                    "error": "无法连接后端服务",
                    "detail": f"{self.backend} -> {reason}",
                    "hint": "请确认后端已启动，且 --backend 参数指向正确地址",
                },
            )

    def _relay(self, upstream):
        data = upstream.read() if self.command != "HEAD" else b""
        self.send_response(upstream.status)
        for name, value in upstream.getheaders():
            lower = name.lower()
            if lower in HOP_BY_HOP:
                continue
            if lower in ("content-type", "set-cookie"):
                self.send_header(name, value)
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        if data:
            self.wfile.write(data)

    def _send_json(self, status, payload):
        body = json.dumps(payload, ensure_ascii=False).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json; charset=utf-8")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        if self.command != "HEAD":
            self.wfile.write(body)

    # ---------- 其它 ----------

    def end_headers(self):
        # 开发阶段避免浏览器缓存旧页面
        self.send_header("Cache-Control", "no-store")
        super().end_headers()

    def log_message(self, fmt, *args):
        sys.stderr.write("[web] %s - %s\n" % (self.address_string(), fmt % args))


def check_backend(backend: str) -> bool:
    try:
        with urllib.request.urlopen(f"{backend}/api/users/me", timeout=3) as response:
            return response.status in (200, 401)
    except urllib.error.HTTPError as exc:
        return exc.code in (200, 401)
    except Exception:
        return False


def main() -> int:
    parser = argparse.ArgumentParser(description="TodoList 前端静态服务器（带 /api 反向代理）")
    parser.add_argument("--port", type=int, default=3000, help="页面端口，默认 3000")
    parser.add_argument("--backend", default=BACKEND, help="后端地址，默认 http://127.0.0.1:8888")
    args = parser.parse_args()

    Handler.backend = args.backend.rstrip("/")
    handler = partial(Handler, directory=ROOT)

    try:
        httpd = ThreadingHTTPServer(("127.0.0.1", args.port), handler)
    except OSError as exc:
        print(f"端口 {args.port} 启动失败：{exc}", file=sys.stderr)
        print("可以换一个端口，例如：python web/serve.py --port 8080", file=sys.stderr)
        return 1

    httpd.daemon_threads = True
    ready = check_backend(Handler.backend)

    print("=" * 58)
    print("  TodoList 前端已启动")
    print(f"  页面地址：http://127.0.0.1:{args.port}")
    print(f"  接口代理：/api/*  ->  {Handler.backend}")
    print(f"  后端状态：{'已连接' if ready else '未连接（页面仍可打开，但接口会返回 502）'}")
    print("  停止服务：Ctrl + C")
    print("=" * 58)

    try:
        httpd.serve_forever()
    except KeyboardInterrupt:
        print("\n已停止。")
    finally:
        httpd.server_close()
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
