"""受限产物查询和文本预览 API。"""

from __future__ import annotations

from dataclasses import asdict
from pathlib import Path

from fastapi import APIRouter, HTTPException, Query, Request
from fastapi.responses import PlainTextResponse

from llm_lab.console.artifacts import ArtifactIndexer

router = APIRouter()
_PREVIEW_KINDS = {"json", "jsonl", "csv", "text", "log", "yaml", "markdown"}


def indexer_for(request: Request) -> ArtifactIndexer:
    runtime = request.app.state.console_runtime
    root = runtime.settings.project_root
    return ArtifactIndexer(
        runtime.repository.database,
        {"checkpoints": root / "checkpoints", "runs": root / "runs"},
    )


def payload(record) -> dict:
    value = asdict(record)
    value["name"] = record.name
    return value


# 说明：scan/读文件/子进程校验都是同步阻塞操作，端点用 def（而非 async def）
# 让 FastAPI 把它们放进线程池执行——否则一次大目录扫描会把整个事件循环
# 卡住：wS 消息、遥测、其他请求全部停摆。


@router.get("/artifacts")
def list_artifacts(request: Request):
    indexer = indexer_for(request)
    indexer.scan()
    return {"items": [payload(record) for record in indexer.list()]}


@router.get("/artifacts/{artifact_id}/content")
def artifact_content(
    artifact_id: str,
    request: Request,
    limit: int = Query(default=262144, ge=1, le=1048576),
):
    indexer = indexer_for(request)
    try:
        record = indexer.get(artifact_id)
    except KeyError as exc:
        raise HTTPException(status_code=404, detail="产物不存在") from exc
    if not indexer.is_allowed(record):
        raise HTTPException(status_code=404, detail="产物不存在")
    if record.kind not in _PREVIEW_KINDS:
        raise HTTPException(status_code=415, detail="该产物类型不允许在线预览")
    path = Path(record.canonical_path)
    # 只读预览窗口这 limit 字节,而不是 read_bytes()[:limit] 整读再切片
    # (预览一个 GB 级 checkpoint/jsonl 会把整个文件载入内存)
    try:
        with path.open("rb") as handle:
            data = handle.read(limit)
    except FileNotFoundError as exc:
        raise HTTPException(status_code=404, detail="产物已被删除或移动") from exc
    return PlainTextResponse(data.decode("utf-8", errors="replace"))
