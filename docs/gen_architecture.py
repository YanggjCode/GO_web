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
    ("cmd/demo/", "package main", "组装零件，注册路由，启动服务"),
    ("internal/config/", "package config", "Load() 读端口"),
    ("internal/models/", "package models", "Todo 结构体"),
    ("internal/database/", "package database", "内存列表：查 / 改 / 删"),
    ("internal/services/", "package services", "List / Get / Create / Update / Delete"),
    ("internal/handlers/", "package handlers", "Health 与五条 Todo 接口"),
    ("pkg/response/", "package response", "Success / Created / NotFound"),
]
colors = ["#ddd6fe", "#fdba74", "#e9d5ff", "#fed7aa", "#fde047", "#86efac", "#fbcfe8"]

body = [
    '<?xml version="1.0" encoding="UTF-8"?>',
    '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1480 1120" width="1480" height="1120">',
    "<title>" + t("demo-go-rebuild 最小架构") + "</title>",
    """<defs>
    <marker id="arrow" viewBox="0 0 10 7" refX="9" refY="3.5" markerWidth="10" markerHeight="7" orient="auto">
      <polygon points="0 0, 10 3.5, 0 7" fill="#334155"/>
    </marker>
  </defs>""",
    '<rect width="1480" height="1120" fill="#f8fafc"/>',
    '<rect x="0" y="0" width="1480" height="88" fill="#0f172a"/>',
    text(40, 38, "demo-go-rebuild  ·  最小架构（第 2 版）", 26, "#ffffff", "700"),
    text(
        40,
        66,
        "同一条请求线。第 1 版能列表和创建；第 2 版补上按编号查询、修改、删除。",
        14,
        "#cbd5e1",
    ),
    text(40, 122, "目标：一个 Todo 小服务。先看懂图，再写代码。", 16, "#334155", "700"),
    rect(40, 150, 1400, 280, "#eef2ff", "#6366f1", 2, 18),
    text(60, 184, "一次请求怎么走（先记住这一条）", 18, "#1e1b4b", "700"),
    rect(70, 210, 170, 90, "#fb7185", "#be123c", 1.5, 12),
    text(86, 246, "调用方", 15, "#0f172a", "700"),
    text(86, 270, "curl / 浏览器", 12, "#334155"),
    rect(300, 210, 200, 90, "#c4b5fd", "#6d28d9", 1.5, 12),
    text(316, 246, "cmd/demo", 15, "#0f172a", "700"),
    text(316, 270, "入口 + 路由", 12, "#334155"),
    rect(560, 210, 200, 90, "#86efac", "#15803d", 1.5, 12),
    text(576, 246, "handlers", 15, "#0f172a", "700"),
    text(576, 270, "接参数、调 service", 12, "#334155"),
    rect(820, 210, 200, 90, "#fde047", "#a16207", 1.5, 12),
    text(836, 246, "services", 15, "#0f172a", "700"),
    text(836, 270, "空标题 400，没有则 404", 12, "#334155"),
    rect(1080, 210, 200, 90, "#fdba74", "#c2410c", 1.5, 12),
    text(1096, 246, "database", 15, "#0f172a", "700"),
    text(1096, 270, "内存列表，按 id 查改删", 12, "#334155"),
    arrow(240, 255, 300, 255),
    arrow(500, 255, 560, 255),
    arrow(760, 255, 820, 255),
    arrow(1020, 255, 1080, 255),
    rect(70, 320, 300, 86, "#e9d5ff", "#7c3aed", 1.5, 12),
    text(86, 350, "config  （启动时读一次）", 14, "#0f172a", "700"),
    text(86, 374, "端口从配置来，不写死在 main", 12, "#475569"),
    rect(400, 320, 300, 86, "#fbcfe8", "#be185d", 1.5, 12),
    text(416, 350, "pkg/response  （写 JSON）", 14, "#0f172a", "700"),
    text(416, 374, "统一 {code, message, data}", 12, "#475569"),
    rect(730, 320, 300, 86, "#ddd6fe", "#6d28d9", 1.5, 12),
    text(746, 350, "models  （数据长什么样）", 14, "#0f172a", "700"),
    text(746, 374, "Todo / CreateTodoRequest", 12, "#475569"),
    text(1060, 354, "database 读写的就是 models", 13, "#475569"),
    text(1060, 376, "handler 用 response 把结果送回去", 13, "#475569"),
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
        text(40, 750, "接口：绿框是第 1 版，蓝框是第 2 版", 18, "#0f172a", "700"),
        rect(40, 770, 440, 88, "#ffffff", "#22c55e", 2, 12),
        text(56, 804, "GET  /api/v1/health", 15, "#0f172a", "700", "mono"),
        text(56, 836, "探活，证明进程起来了", 13, "#475569"),
        rect(500, 770, 440, 88, "#ffffff", "#22c55e", 2, 12),
        text(516, 804, "GET  /api/v1/todos", 15, "#0f172a", "700", "mono"),
        text(516, 836, "列出全部 Todo", 13, "#475569"),
        rect(960, 770, 480, 88, "#ffffff", "#22c55e", 2, 12),
        text(976, 804, "POST /api/v1/todos", 15, "#0f172a", "700", "mono"),
        text(976, 836, "创建一条，标题不能为空", 13, "#475569"),
        rect(40, 874, 440, 88, "#ffffff", "#2563eb", 2, 12),
        text(56, 908, "GET  /api/v1/todos/{id}", 15, "#0f172a", "700", "mono"),
        text(56, 940, "按编号取一条，没有则 404", 13, "#475569"),
        rect(500, 874, 440, 88, "#ffffff", "#2563eb", 2, 12),
        text(516, 908, "PATCH /api/v1/todos/{id}", 15, "#0f172a", "700", "mono"),
        text(516, 940, "改标题或完成状态", 13, "#475569"),
        rect(960, 874, 480, 88, "#ffffff", "#2563eb", 2, 12),
        text(976, 908, "DELETE /api/v1/todos/{id}", 15, "#0f172a", "700", "mono"),
        text(976, 940, "按编号删除，没有则 404", 13, "#475569"),
        rect(40, 982, 1400, 100, "#fff7ed", "#fb923c", 1.5, 12),
        text(56, 1016, "第 2 版已落地。请求仍走：调用方 → cmd/demo → handlers → services → database → models", 15, "#0f172a", "700"),
        text(
            56,
            1048,
            "存储仍是内存，重启后数据清空。不做登录、Postgres、前端。第 1 版代码在标签 step-1。",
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
