# V1 Compatibility Notes

> 🌐 Language / 语言: [简体中文](COMPATIBILITY.md) · **English**

- **Tutorial version**: `1.0.31` (`docs/v1/VERSION`), 49 chapters (display numbers 01–49), 59 site build entries (57 HTML pages + search index + redirect page).
- **Shared code version**: `1.26.133` (`pyproject.toml` / `llm_lab.__version__`).
- **Sites**: Chinese tutorial `docs/v1/site/`, English tutorial `docs/v1/site/en/`; engineering course `docs/build/site/` and `docs/build/site/en/`.
- **Language switching**: The tutorial site, engineering-course site, and console support switching between Chinese and English at any time; the preference is written to the browser's `localStorage["llm-lab.lang"]` (Chinese by default); all reader-facing documentation provides a same-directory `*.en.md` English version with a switch link at the top; the tutorial diagram set (`docs/diagrams/` / `docs/diagrams-en/`), the engineering-course diagram set and favicon are provided in paired Chinese and English versions; CLI/lab/experiment output, auto-generated exercise tables/maps, release logs (CHANGELOG/HISTORY), and the LICENSE text remain in Chinese or the official original.
- **Light / dark themes**: The tutorial site, engineering-course site, and console all support light and dark themes; the tutorial and engineering-course sites share `localStorage["minillm-theme"]` and the `?theme=dark|light` parameter, pages, interactive demos, chart runtimes, and external SVG diagrams all switch with the theme, and scrollbars use a unified 8px dark track with a theme-gradient rounded thumb.
- **Content boundary**: V1 is the current main tutorial track, including the tutorial, elective simulation labs, and V1-only pages; production code lives in the same `llm_lab/`, `core/`, `pipeline/`, and `labs/` packages and is shared by the tutorial and the engineering course.
- **Unimplemented production capabilities**: DDP/FSDP/ZeRO, vision encoders, RLVR/PPO training; V1 provides only reading electives and CPU simulation labs.
- **Verification commands**:
  - `uv run python docs/v1/build.py`
  - `uv run python -m pytest -q tests/test_v1_tutorial.py tests/test_v1_quality.py tests/test_v1_assets.py tests/test_v1_experiments.py`
- **Version rules**: The V1 tutorial version (`docs/v1/VERSION`) is independent of the shared code version (`pyproject.toml`); code versions are managed by `scripts/bump_code_version.py`, and the tutorial version is incremented separately according to the tutorial release rules.

V1 copies such as `diagrams/` are kept in sync with the shared source `docs/diagrams/` by the V1 asset-consistency tests (except the learning map).
