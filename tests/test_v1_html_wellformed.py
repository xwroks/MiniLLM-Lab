"""生成的站点 HTML 必须结构完整。

章节正文允许写受控 HTML，所以很容易在正文里写出“伪标签”——
比如教学文档里直接写 `<bos>` 当特殊 token 的名字，浏览器会把它当成
一个未闭合的标签，吞掉后面整段文字。这类错误不会让构建失败，
只会让读者看到的页面悄悄坏掉，所以在这里用解析器逐个页面检查。
"""

from __future__ import annotations

import importlib.util
from html.parser import HTMLParser
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[1]
BUILD_PATH = ROOT / "docs" / "v1" / "build.py"

VOID_ELEMENTS = {
    "area",
    "base",
    "br",
    "col",
    "embed",
    "hr",
    "img",
    "input",
    "link",
    "meta",
    "param",
    "source",
    "track",
    "wbr",
}


def load_build():
    spec = importlib.util.spec_from_file_location("v1_build_html_check", BUILD_PATH)
    assert spec and spec.loader
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


class StructureChecker(HTMLParser):
    def __init__(self) -> None:
        super().__init__(convert_charrefs=True)
        self.stack: list[tuple[str, int]] = []
        self.errors: list[str] = []
        self.ids: dict[str, int] = {}

    def handle_starttag(self, tag: str, attrs) -> None:
        if tag not in VOID_ELEMENTS:
            self.stack.append((tag, self.getpos()[0]))
        for name, value in attrs:
            if name == "id" and value:
                self.ids[value] = self.ids.get(value, 0) + 1

    def handle_endtag(self, tag: str) -> None:
        if tag in VOID_ELEMENTS:
            return
        if not self.stack:
            self.errors.append(f"第 {self.getpos()[0]} 行多出 </{tag}>")
            return
        opened, line = self.stack.pop()
        if opened != tag:
            self.errors.append(
                f"标签不匹配：<{opened}>（第 {line} 行）被 </{tag}>（第 {self.getpos()[0]} 行）关闭"
            )

    def finish(self) -> None:
        for tag, line in self.stack:
            self.errors.append(f"第 {line} 行的 <{tag}> 没有闭合")


def check_page(path: Path) -> list[str]:
    checker = StructureChecker()
    checker.feed(path.read_text(encoding="utf-8"))
    checker.finish()
    problems = list(checker.errors)
    duplicates = {key for key, count in checker.ids.items() if count > 1}
    if duplicates:
        problems.append(f"重复的 id: {sorted(duplicates)[:5]}")
    return problems


@pytest.fixture(scope="module")
def built_site(tmp_path_factory) -> Path:
    build = load_build()
    site = tmp_path_factory.mktemp("html") / "site"
    build.build_site(out_dir=site)
    return site


@pytest.mark.parametrize("page", sorted((ROOT / "docs" / "v1" / "site").glob("*.html")))
def test_committed_pages_are_well_formed(page: Path):
    problems = check_page(page)
    assert problems == [], f"{page.name} 的 HTML 结构有问题: {problems}"


def test_built_pages_are_well_formed(built_site: Path):
    pages = sorted(built_site.glob("*.html"))
    assert pages, "构建没有产出任何页面"
    broken = {page.name: problems for page in pages if (problems := check_page(page))}
    assert broken == {}, f"以下页面 HTML 结构损坏: {broken}"
