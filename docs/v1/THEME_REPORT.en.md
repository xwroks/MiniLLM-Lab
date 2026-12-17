# V1 Tutorial Light/Dark Theme Rework Report

> 🌐 Language / 语言: [简体中文](THEME_REPORT.md) · **English**

- Tutorial version: 1.0.23 (code version 1.26.129)
- Site output: `docs/v1/site/`, 58 files, including 56 HTML pages
- Interactive demos: `docs/v1/demos/`, 11
- Acceptance date: 2026-12-07
- Code baseline: `d042109` (theme changes in the working tree)

## 1. Scope

This work covered all 56 HTML pages and 11 interactive demos of the V1 tutorial main track, including:

- the home page, 49 chapter pages, the Basics volume, Elective topics, Quick reference, the Objective–exercise matrix, Checkpoints, the search page, and the exercise index;
- sidebars, navigation, cards, callouts, tables, code blocks, collapsible answers, the footer, back-to-top, and the chapter map;
- 2D/3D charts, static SVG figures, chart animations, the replay button, tooltips, and data tables;
- 11 standalone demos such as attention, gradient, residual, xor-boundary, and vector-3d;
- 1440px desktop and 390px mobile layouts.

The independent engineering course `docs/build/site/` is a separate site, not part of this V1 tutorial main track, and was not included in the theme work.

## 2. Implementation

### 2.1 Single Theme Source

- `html[data-theme="dark"]` is the only dark-mode switch; all colors are read from semantic tokens in `theme.css`;
- `:root` defines light tokens, and `html[data-theme="dark"]` overrides them with dark tokens;
- `color-scheme: light / dark` is set alongside so scrollbars and form controls follow the theme.

### 2.2 Pages and Theme Toggle

- `build.py` inlines theme initialization before the stylesheet to avoid a white flash on first paint;
- Theme read order: URL `?theme=dark|light` → `localStorage["minillm-theme"]` → `prefers-color-scheme`;
- Desktop: a theme button in the sidebar brand area;
- Mobile: a fixed theme button in the top bar, so the theme can still be switched when the sidebar is closed;
- A click writes to localStorage and dispatches an `llmlab:themechange` event;
- The redirect page, all site pages, and the 11 demos share the same theme state.

### 2.3 Components and Content

- The sidebar active item, cards, tables, hands-on, path-overview, callout, figure, think-box, back-to-top, menu button, and other components all switched to tokens;
- Code blocks keep a dark reading surface, while borders, title bars, and copy buttons follow the theme;
- In dark mode, external SVGs and static figures use a targeted filter that applies only to figures and does not affect ordinary photos;
- Print styles hide the theme toggle buttons.

### 2.4 Charts, SVGs, and Animations

- All of `runtime.css` moved to `--chart-*` tokens;
- 2D/3D backends read canvas, grid, and axis colors from CSS variables;
- `runtime.js` listens for theme events and calls `setTheme()` on mounted charts to redraw, without restarting timelines or adding a persistent animation loop;
- Demo SVGs are colored through inline CSS variables, avoiding color distortion from filters;
- `vector-3d` switches its scene background, label background, and cosine-similarity color with the theme.

### 2.5 Mobile Fixes

- Below 620px, the "Chapter map" changes from a fixed overlay to an in-flow card so it does not cover the body text;
- At 390px, the theme button is fixed at the top right and does not cover the "Table of contents" entry;
- All pages have no horizontal overflow at 390px.

## 3. Regression Results

| Check | Result |
| --- | --- |
| Site build | 58 files, v1.0.23, build succeeded |
| Full Python test suite | **847 passed, 35 skipped, 1 warning** |
| Site integrity targeted tests | **52 passed** |
| Chart JavaScript tests | **37 passed** |
| Automated theme audit | **268 checks, 0 problems** |
| Ruff | Full repository passed |
| `git diff --check` | Passed |

Theme audit scope: 56 site pages + 11 demos = 67 pages; each page was checked under 4 configurations (1440px dark, 1440px light, 390px dark, 390px light), for 268 checks in total. Checks included:

- whether `data-theme` takes effect as expected;
- whether the body is still white in dark mode, or whether white-background elements remain;
- whether there is horizontal overflow at 390px;
- whether each page has a working theme toggle button;
- screenshot spot checks of key pages (home page, chapter 1 family tree, chapter 13 chart, attention demo, mobile home page).

## 4. Visual Acceptance

The following pages were spot-checked, and both light and dark themes were confirmed to work:

- Home page: sidebar, path cards, notice bar, version/license footer;
- Chapter 1: borders, text, and arrows of the inline family-tree SVG;
- Chapter 13: 2D chart axes, ticks, title, bars, legend, and replay button;
- attention demo: heatmap, token buttons, Query bar chart, and explanatory text;
- 390px mobile: top-bar theme button, home page cards, chapter body, and demo heatmap.

## 5. Conclusion

The pages, components, charts, SVGs, animations, and interactive demos of the V1 tutorial main track now have light/dark theme coverage. The full test suite, chart tests, automated theme audit, and mobile checks all pass, and no unresolved theme-related issues were found.

In the same version (1.0.23), the site-wide "Math translator" heading was also unified to "Concept explained"; all 49 chapter pages and the Basics volume took effect, with 0 old labels remaining; the three-layer explanation structure and collapse interaction stayed unchanged. This item was rerun separately: all 67 HTML pages were scanned, 59 targeted tests passed, and the full pytest run had 847 passed.
