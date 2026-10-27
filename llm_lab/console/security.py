"""仅本机控制台的会话与路径安全边界。"""

from __future__ import annotations

import hmac
import secrets
from collections.abc import Mapping
from pathlib import Path


class InvalidSession(PermissionError):
    """请求未通过本地会话校验。"""


class PathOutsideRoots(ValueError):
    """路径不在允许的项目根目录内。"""


class SessionGuard:
    def __init__(
        self,
        token: str,
        *,
        allowed_origins: set[str],
        allowed_hosts: set[str],
    ):
        if len(token) < 12:
            raise ValueError("会话令牌长度不足")
        self._token = token
        self.allowed_origins = frozenset(allowed_origins)
        self.allowed_hosts = frozenset(allowed_hosts)

    @classmethod
    def create(
        cls,
        *,
        allowed_origins: set[str],
        allowed_hosts: set[str],
    ) -> SessionGuard:
        return cls(
            secrets.token_urlsafe(32),
            allowed_origins=allowed_origins,
            allowed_hosts=allowed_hosts,
        )

    @property
    def token(self) -> str:
        return self._token

    def validate(
        self,
        token: str | None,
        origin: str | None,
        host: str | None,
        *,
        require_origin: bool = True,
    ) -> None:
        if token is None or not hmac.compare_digest(token, self._token):
            raise InvalidSession("无效控制台会话")
        if require_origin and origin not in self.allowed_origins:
            raise InvalidSession("请求 Origin 不受信任")
        if origin is not None and origin not in self.allowed_origins:
            raise InvalidSession("请求 Origin 不受信任")
        if host not in self.allowed_hosts:
            raise InvalidSession("请求 Host 不受信任")


class PathPolicy:
    def __init__(self, roots: Mapping[str, str | Path]):
        self._roots = {
            alias: Path(root).resolve(strict=False)
            for alias, root in roots.items()
        }

    def resolve_allowed(self, alias: str, relative_path: str | Path) -> Path:
        try:
            root = self._roots[alias]
        except KeyError as exc:
            raise PathOutsideRoots(f"未知路径别名: {alias}") from exc
        candidate = (root / Path(relative_path)).resolve(strict=False)
        if candidate != root and root not in candidate.parents:
            raise PathOutsideRoots(f"路径超出允许根目录: {alias}")
        return candidate
