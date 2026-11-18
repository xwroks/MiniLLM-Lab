"""同步文档：方案 §9.2h、QUALITY、README。"""

from __future__ import annotations

import pathlib

ROOT = pathlib.Path(__file__).resolve().parents[2]


def patch(path: pathlib.Path, old: str, new: str) -> None:
    text = path.read_text(encoding="utf-8")
    assert text.count(old) == 1, f"{path.name}: 未命中"
    path.write_text(text.replace(old, new, 1), encoding="utf-8")
    print(f"{path.name}: 已更新")


# ---------- 方案文档 ----------
patch(
    ROOT / "docs" / "dev" / "plans" / "2026-11-17-tutorial-visuals-audit.md",
    "### 9.3 新增图清单与动画语义",
    """### 9.2h 九期：全量图表的版面与美术审查（G1–G8）

**问题**：之前的审查只覆盖「图在不在、文案对不对、动画合不合规」，
没有管**版面本身好不好看**——框太小、挤在一起、箭头太短看不见、
文字压在框边上、图例被画布截断。这些问题读源码看不出来，必须画出来看。

**做法**：新增两个脚本 + 一套门禁。

| 脚本 | 作用 |
|---|---|
| `scripts/audit/check_geometry.py` | G1–G8 版面规则（可单独运行，也可被 `check_figures.py` 调用） |
| `scripts/audit/normalize_layout.py` | 版面规整器：统一框高/框宽/间距，并带**自检回滚** |
| `scripts/audit/render_sheet.py` | 用 Chrome 无头把 97 张图全部渲染成 PNG，供目视核查 |
| `scripts/audit/rebuild_diagrams.py` | 从干净基线重建图集并重放全部改动（可复现） |

**门禁规则**：

| 规则 | 内容 |
|---|---|
| G1 | 字号 ≥ 12px（缩放到 1024px 容器后仍可读） |
| G2 | **横向**流程箭头 ≥ 60px；竖向层间连接符 ≥ 20px；短箭头必须有文字标注 |
| G3 | 内容框宽 ≥ 90px；高度按行数定（单行 30px、多行 44px）；标签芯片与网格单元豁免 |
| G4 | 同排相邻框间距 ≥ 16px；密集标签条（逐位置对齐的序列）豁免 |
| G5 | 箭头方向与虚线流动方向一致（`marker-start` + `.flow` 是矛盾组合） |
| G6 | 内容铺满画布（覆盖率 ≥ 45%），且不越界；图标尺寸豁免 |
| G7 | 两个内容框不得压盖（重叠 > 35% 报错）；标注框（`fill="none"`）豁免 |
| G8 | 文字不得贴在框边上（锚点距框边 ≤ 6px 且纵向在框内） |

**规整器的三个坑**（都踩过并修掉了）：

1. **矩阵网格不能加宽**——网格单元是热力图的小方块，加宽会撑破画布；
   只能整体平移或等比缩放。
2. **重叠框必须联动**——高亮覆盖层（`class="hit"`）与底框完全重叠时，
   若各自独立移动会与底框错位；按「重叠分组」处理，且文字只平移一次
   （否则同一段文字会被平移两次）。
3. **行分组不能用「有任何重叠」**——居中的说明框会把左右两侧的小标签
   拉进同一排，导致重排后整张图错位；改用垂直中心对齐判定，
   且不同面板的框不并排。

另加**自检回滚**：规整后比较「越界 + 压盖」计数，变差就还原该文件。

**逐图渲染核查（97 张）发现的真实缺陷**：

| 图 | 缺陷 | 修法 |
|---|---|---|
| `xor-hidden-layer.svg` | 左栏说明文字跑到右栏，与右栏文字**叠印**；右栏只有一条线、缺 4 个点与区域（图文不匹配） | 重画右栏：两条线（横+纵）切出对角两片绿色区域，正好罩住两个绿点；左栏说明下移到左栏底部 |
| `attention-mask.svg` | 第三栏「交叉注意力」框与「K、V」标签**重叠**；E/D 列与框挤在 276px 内 | E/D 列收窄外移，框恢复 88px，「K、V」「Q」移到各自箭头正上方 |
| `attention-weights.svg` | 权重标签「马路 0.33」压在「它」框边 | 标签右移 16px，与框脱开 |
| `gradient-accumulation.svg` | 「错误：…」标签是深红字压在红条上，**对比度不足** | 改白字 |
| `dpo-beta.svg` | 图例「β = 0.1：学得快，易偏离参考模型」被画布右边缘**截断** | 三条图例统一右对齐到曲线终点 x=930 |
| `agent-stop-conditions.svg` | 「step n / max m」徽标压在「③ 执行工具」框顶边、离「④」只有 2px | 徽标上移左移，脱开两个框 |
| `platform-layers.svg` | 三层之间的连接箭头只有 12px，几乎看不见 | 层间距 12px → 20px |
| `agent-stop-conditions` / `design-serving-admission` / `rag-chunk-recall` | 引用了**不存在的 marker `#a1`** → 箭头静默消失 | 补上 marker 定义（F14 门禁守住） |
| `capstone-loop` / `quantization-flow` / `rag-flow` / `safety-layers` + 工程课 3 张 | 使用**旧配色**（`#6366f1` / `#64748b`） | 统一到当前设计系统（F15 门禁守住） |
| 全部 9 张 | 存在 10px / 11px 的**小于 12px 字号** | 统一提到 12px（G1 守住） |
| `design-serving-admission` | 底部说明条**超出 viewBox** | 画布高度 520 → 540 |

**最终**：几何审查 0 问题（97 张图全过），`check_figures.py` 全部通过。

### 9.3 新增图清单与动画语义""",
)

# ---------- QUALITY ----------
patch(
    ROOT / "docs" / "v1" / "QUALITY.md",
    "- F13 除「连接线虚线流动」外，不允许无限循环动画",
    """- F13 除「连接线虚线流动」外，不允许无限循环动画
- F14 SVG 内部引用（`url(#id)`）必须都有定义，否则箭头会静默消失
- F15 图集不得使用旧配色
- G1–G8 版面规则（字号 ≥12px、横向流程箭头 ≥60px、框尺寸与间距下限、
  箭头方向与虚线一致、画布不越界不空旷、框不压盖、文字不贴框边）""",
)

# ---------- README ----------
patch(
    ROOT / "docs" / "v1" / "README.md",
    "   是否存在除「连接线虚线流动」以外的无限循环动画）；",
    """   是否存在除「连接线虚线流动」以外的无限循环动画、
   内部引用是否断链、是否用了旧配色、以及版面规则
   （字号 / 箭头长度 / 框尺寸 / 间距 / 压盖 / 越界））；""",
)
