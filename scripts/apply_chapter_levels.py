"""给 49 章补齐学习负担元数据（一次性迁移，可重复执行）。

四个字段的设计口径：
- math_level: 0 生活直觉 / 1 四则与百分比 / 2 坐标、向量、矩阵 / 3 梯度、概率、矩阵运算
- code_level: 0 不写代码 / 1 复制命令 / 2 读改 Python / 3 读多文件工程代码
- visual_min: 本章至少应有的视觉数（全站底线 3；基础卷 6）
- practice_min: 本章至少应有的练习数（基础卷 1；主线 3）
"""

from __future__ import annotations

import re
from pathlib import Path

CONTENT = Path(__file__).resolve().parents[1] / "docs" / "v2" / "content"

# id: (math_level, code_level, visual_min, practice_min)
LEVELS = {
    "basics": (2, 1, 6, 1),
    "ch0": (0, 0, 3, 3),
    "ch1": (0, 1, 3, 3),
    "ch2": (2, 1, 3, 3),
    "ch3": (2, 2, 3, 3),
    "ch4": (3, 2, 3, 3),
    "ch5": (3, 1, 3, 3),
    "ch6": (2, 2, 3, 3),
    "ch7": (2, 1, 3, 3),
    "ch8": (3, 2, 3, 3),
    "ch9": (3, 2, 3, 3),
    "ch10": (2, 3, 3, 3),
    "ch10b": (1, 1, 3, 3),
    "ch11": (2, 2, 3, 3),
    "ch12": (2, 2, 3, 3),
    "ch12b": (2, 3, 3, 3),
    "ch13": (3, 2, 3, 3),
    "ch14": (3, 2, 3, 3),
    "ch15": (3, 3, 3, 3),
    "ch16": (1, 2, 3, 3),
    "ch17": (2, 3, 3, 3),
    "ch17b": (2, 3, 3, 3),
    "ch18": (3, 3, 3, 3),
    "ch18b": (3, 1, 3, 3),
    "ch19": (2, 3, 3, 3),
    "ch20": (3, 2, 3, 3),
    "ch21": (2, 3, 3, 3),
    "ch22": (3, 2, 3, 3),
    "ch23": (3, 2, 3, 3),
    "ch24": (2, 0, 3, 3),
    "ch25": (2, 0, 3, 3),
    "ch26": (3, 2, 3, 3),
    "ch27": (3, 2, 3, 3),
    "ch28": (2, 3, 3, 3),
    "ch29": (1, 2, 3, 3),
    "ch30": (1, 1, 3, 3),
    "ch31": (3, 2, 3, 3),
    "ch32": (3, 2, 3, 3),
    "ch33": (2, 3, 3, 3),
    "ch34": (1, 1, 3, 3),
    "ch35": (1, 3, 3, 3),
    "ch36": (1, 3, 3, 3),
    "ch37": (2, 3, 3, 3),
    "ch38": (3, 3, 3, 3),
    "ch39": (1, 3, 3, 3),
    "ch40": (3, 2, 3, 3),
    "ch41": (2, 3, 3, 3),
    "ch42": (1, 3, 3, 3),
    "ch43": (2, 3, 3, 3),
}

KEYS = ("math_level", "code_level", "visual_min", "practice_min")


def main() -> int:
    missing = []
    for path in sorted(CONTENT.glob("*.md")):
        key = path.stem
        values = LEVELS.get(key)
        if values is None:
            missing.append(key)
            continue
        text = path.read_text(encoding="utf-8")
        head, body = text.split("---", 2)[1], text.split("---", 2)[2]
        lines = [
            line for line in head.splitlines() if not re.match(rf"^(?:{'|'.join(KEYS)}):", line)
        ]
        try:
            path_index = next(i for i, line in enumerate(lines) if line.startswith("path:"))
        except StopIteration as exc:
            raise SystemExit(f"{path.name}: front matter 缺少 path:") from exc
        extra = [f"{name}: {value}" for name, value in zip(KEYS, values, strict=True)]
        lines[path_index + 1 : path_index + 1] = extra
        path.write_text("---" + "\n".join(lines) + "---" + body, encoding="utf-8")
    if missing:
        raise SystemExit("缺少元数据映射: " + ", ".join(missing))
    print(f"OK: {len(LEVELS)} 章已补齐 {', '.join(KEYS)}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
