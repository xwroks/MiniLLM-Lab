"""生产前端静态资源与 SPA 回退。"""

from __future__ import annotations

from pathlib import Path

from fastapi import FastAPI, HTTPException
from fastapi.responses import FileResponse
from fastapi.staticfiles import StaticFiles


STATIC_ROOT = Path(__file__).with_name("static")


def mount_console_assets(app: FastAPI, static_root: Path = STATIC_ROOT) -> None:
    index = static_root / "index.html"
    assets = static_root / "assets"
    if assets.exists():
        app.mount(
            "/assets",
            StaticFiles(directory=assets, check_dir=True),
            name="console-assets",
        )

    @app.get("/{spa_path:path}", include_in_schema=False)
    async def spa_fallback(spa_path: str):
        if spa_path.startswith(("api/", "ws/")):
            raise HTTPException(status_code=404, detail="Not Found")
        candidate = (static_root / spa_path).resolve(strict=False)
        root = static_root.resolve(strict=False)
        if candidate != root and root in candidate.parents and candidate.is_file():
            return FileResponse(candidate)
        if not index.exists():
            raise HTTPException(status_code=503, detail="控制台前端尚未构建")
        return FileResponse(index, headers={"Cache-Control": "no-cache"})

