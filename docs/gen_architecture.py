# -*- coding: utf-8 -*-
from pathlib import Path
from xml.sax.saxutils import escape

OUT = Path(__file__).with_name("architecture.svg")


def t(s: str) -> str:
    return escape(s, {"\"": "&quot;"})


def text(x, y, s, size=14, fill="#0f172a", weight="400", family="sans"):
    fam = (
        "Segoe UI, Microsoft YaHei, PingFang SC, sans-serif"
        if family == "sans"
        else "Consolas, Cascadia Mono, monospace"
    )
    return (
        f'<text x="{x}" y="{y}" font-size="{size}" font-weight="{weight}" '
        f'fill="{fill}" font-family="{fam}">{t(s)}</text>'
    )


def rect(x, y, w, h, fill, stroke, sw=2, rx=14):
    return (
        f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="{rx}" '
        f'fill="{fill}" stroke="{stroke}" stroke-width="{sw}"/>'
    )


def arrow(x1, y1, x2, y2):
    return (
        f'<line x1="{x1}" y1="{y1}" x2="{x2}" y2="{y2}" '
        f'stroke="#334155" stroke-width="2.5" marker-end="url(#arrow)"/>'
    )


dirs = [
    ("web/", "不是 Go 包", "页面：登录、列表、增删改"),
    ("cmd/demo/", "package main", "组装零件，注册路由，启动服务"),
    ("internal/config/", "package config", "Load() 读端口和 SQLITE_PATH"),
    ("internal/middleware/", "package middleware", "RequireToken 校验 Bearer"),
    ("internal/models/", "package models", "Todo / LoginRequest"),
    ("internal/database/", "package database", "SQLite 文件：查 / 改 / 删"),
    ("internal/services/", "package services", "TodoService + AuthService"),
    ("internal/handlers/", "package handlers", "API + 静态页面"),
    ("pkg/response/", "package response", "统一 JSON"),
]
colors = ["#fecdd3", "#ddd6fe", "#fdba74", "#67e8f9", "#e9d5ff", "#fed7aa", "#fde047", "#86efac", "#fbcfe8"]

body = [
    '<?xml version="1.0" encoding="UTF-8"?>',
    '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1480 1400" width="1480" height="1400">',
    "<title>" + t("demo-go-rebuild 最小架构") + "</title>",
    """<defs>
    <marker id="arrow" viewBox="0 0 10 7" refX="9" refY="3.5" markerWidth="10" markerHeight="7" orient="auto">
      <polygon points="0 0, 10 3.5, 0 7" fill="#334155"/>
    </marker>
  </defs>""",
    '<rect width="1480" height="1400" fill="#f8fafc"/>',
    '<rect x="0" y="0" width="1480" height="88" fill="#0f172a"/>',
    text(40, 38, "demo-go-rebuild  ·  最小架构（第 5 版）", 26, "#ffffff", "700"),
    text(
        40,
        66,
        "第 5 版把待办写入 SQLite。页面和接口没变；重启后再登录，列表还在。token 仍在内存。",
        14,
        "#cbd5e1",
    ),
    text(40, 122, "database 从内存切片换成了文件。handlers / 页面这一层都不用改。", 16, "#334155", "700"),
    rect(40, 150, 1400, 280, "#eef2ff", "#6366f1", 2, 18),
    text(60, 184, "一次请求怎么走", 18, "#1e1b4b", "700"),
    rect(56, 210, 150, 90, "#fb7185", "#be123c", 1.5, 12),
    text(70, 246, "页面 web/", 15, "#0f172a", "700"),
    text(70, 270, "登录后带 token", 12, "#334155"),
    rect(246, 210, 160, 90, "#c4b5fd", "#6d28d9", 1.5, 12),
    text(260, 246, "cmd/demo", 15, "#0f172a", "700"),
    text(260, 270, "入口 + 路由", 12, "#334155"),
    rect(446, 210, 190, 90, "#67e8f9", "#0e7490", 1.5, 12),
    text(460, 246, "middleware", 15, "#0f172a", "700"),
    text(460, 270, "第 3 版新增这一层", 12, "#334155"),
    rect(676, 210, 180, 90, "#86efac", "#15803d", 1.5, 12),
    text(690, 246, "handlers", 15, "#0f172a", "700"),
    text(690, 270, "接参数、调 service", 12, "#334155"),
    rect(896, 210, 180, 90, "#fde047", "#a16207", 1.5, 12),
    text(910, 246, "services", 15, "#0f172a", "700"),
    text(910, 270, "Todo / Auth 规则", 12, "#334155"),
    rect(1116, 210, 280, 90, "#fdba74", "#c2410c", 1.5, 12),
    text(1130, 246, "database / token 表", 15, "#0f172a", "700"),
    text(1130, 270, "Todo 在 SQLite；token 仍在内存", 12, "#334155"),
    arrow(206, 255, 246, 255),
    arrow(406, 255, 446, 255),
    arrow(636, 255, 676, 255),
    arrow(856, 255, 896, 255),
    arrow(1076, 255, 1116, 255),
    rect(56, 320, 300, 86, "#e9d5ff", "#7c3aed", 1.5, 12),
    text(72, 350, "config  （启动时读一次）", 14, "#0f172a", "700"),
    text(72, 374, "端口 + SQLite 文件路径", 12, "#475569"),
    rect(376, 320, 300, 86, "#fbcfe8", "#be185d", 1.5, 12),
    text(392, 350, "pkg/response", 14, "#0f172a", "700"),
    text(392, 374, "多了 401 Unauthorized", 12, "#475569"),
    rect(696, 320, 300, 86, "#ddd6fe", "#6d28d9", 1.5, 12),
    text(712, 350, "models", 14, "#0f172a", "700"),
    text(712, 374, "Todo + LoginRequest", 12, "#475569"),
    text(1020, 354, "登录成功才发 token。Todo 接口先过中间件。", 13, "#475569"),
    text(1020, 376, "对照正式项目：AuthMiddleware。", 13, "#475569"),
    text(40, 466, "目录（一个目录 = 一个包）", 18, "#0f172a", "700"),
]

x0, y0 = 40, 486
for i, (path, pkg, desc) in enumerate(dirs):
    x = x0 + (i % 4) * 360
    y = y0 + (i // 4) * 120
    body.append(rect(x, y, 340, 104, colors[i], "#cbd5e1", 1.2, 12))
    body.append(text(x + 16, y + 32, path, 15, "#0f172a", "700", "mono"))
    body.append(text(x + 16, y + 56, pkg, 13, "#475569", "400", "mono"))
    body.append(text(x + 16, y + 82, desc, 13, "#334155"))

body.extend(
    [
        text(40, 870, "页面：粉=第4版。接口颜色同前：绿1 蓝2 橙3。第5版只换存储。", 18, "#0f172a", "700"),
        rect(40, 890, 440, 88, "#ffffff", "#e11d48", 2, 12),
        text(56, 924, "GET /   GET /app.js   GET /style.css", 15, "#0f172a", "700", "mono"),
        text(56, 956, "第 4 版页面，公开，不含业务数据", 13, "#475569"),
        rect(500, 890, 440, 88, "#ffffff", "#22c55e", 2, 12),
        text(516, 924, "GET  /api/v1/health", 15, "#0f172a", "700", "mono"),
        text(516, 956, "公开，不用登录", 13, "#475569"),
        rect(960, 890, 480, 88, "#ffffff", "#f97316", 2, 12),
        text(976, 924, "POST /api/v1/auth/login", 15, "#0f172a", "700", "mono"),
        text(976, 956, "页面登录后把 token 存 localStorage", 13, "#475569"),
        rect(40, 994, 440, 88, "#ffffff", "#22c55e", 2, 12),
        text(56, 1028, "GET/POST /api/v1/todos", 15, "#0f172a", "700", "mono"),
        text(56, 1060, "页面列表和添加", 13, "#475569"),
        rect(500, 994, 440, 88, "#ffffff", "#2563eb", 2, 12),
        text(516, 1028, "PATCH /todos/{id}", 15, "#0f172a", "700", "mono"),
        text(516, 1060, "页面勾选完成", 13, "#475569"),
        rect(960, 994, 480, 88, "#ffffff", "#2563eb", 2, 12),
        text(976, 1028, "DELETE /todos/{id}", 15, "#0f172a", "700", "mono"),
        text(976, 1060, "页面删除", 13, "#475569"),
        rect(40, 1102, 1400, 120, "#fff7ed", "#fb923c", 1.5, 12),
        text(56, 1136, "第 5 版请求：页面 → cmd/demo → middleware → handlers → services → SQLite", 15, "#0f172a", "700"),
        text(
            56,
            1168,
            "快照：step-1 列表创建；step-2 CRUD；step-3 登录；step-4 页面；step-5 待办落盘。token 重启仍会丢。",
            13,
            "#475569",
        ),
        text(
            56,
            1196,
            "必须在 demo-go-rebuild 目录运行 go run ./cmd/demo。账号 demo / 123456。数据库文件是 ./demo.db。",
            13,
            "#475569",
        ),
        "</svg>",
    ]
)

svg = "\n".join(body) + "\n"
if "\x00" in svg:
    raise SystemExit("nul")
OUT.write_text(svg, encoding="utf-8", newline="\n")
print("wrote", OUT, OUT.stat().st_size)
