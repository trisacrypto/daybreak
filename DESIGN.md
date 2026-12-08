# Design System (DashKit)

This app is styled with the **DashKit** Bootstrap 5 theme shipped as compiled assets in
this repo (`theme.bundle.css` + `libs.bundles.css` + `theme.bundle.js` +
`vendor.bundle.js`). Those files provide styles and behavior only — **not** usage
guidance.

This document is the source of truth for how to compose UI. Follow it exactly.
Do not invent component looks by stacking Bootstrap utilities when a theme
class already exists.

The non compiled DashKit source can be found at https://github.com/rotationalio/dashkit. Available components are listed at https://dashkit.goodthemes.co/docs/components.html.

## Assets in this repo

| Asset                                        | Role                                                                                |
|----------------------------------------------|-------------------------------------------------------------------------------------|
| `pkg/web/static/css/theme.bundle.css`        | Compiled theme. Confirms a class is available. Does **not** define markup patterns. |
| `pkg/web/static/css/libs.bundle.css`         | Compiled vendor library styles. Prefer DashKit styles over vendor where possible.   |
| `pkg/web/static/js/dashkit/theme.bundle.js`  | Minified theme JS (Bootstrap, sidebar, optional plugins).                           |
| `pkg/web/static/js/dashkit/vendor.bundle.js` | Compiled vendor libraries (Draggable, DropZone, Flatpickr, Quill, Choices, etc.)    |
| `pkg/web/static/css/style.css`               | Daybreak-local extensions. Prefer adding shared chrome here over one-off utilities. |

If a class is not listed here, do not assume a utility combo is an acceptable
substitute. Prefer an existing listed variant, or ask before introducing a new
pattern.

## Core rules

1. **Predetermined variants only** for badges, buttons, alerts, stats, tabs, and
   progress sizes listed below.
2. **No restyling with utilities.** Do not fake theme variants using
   `border-*`, `bg-*-subtle`, `text-*`, `rounded-*`, opacity, or inline styles.
3. **Semantic theme colors only:** prefer `primary`, `secondary`, `success`,
   `danger`, `warning`, `info`. `light` / `dark` exist in Bootstrap/AppStack but
   are rarely the right choice for product chrome — `light` especially can look
   too close to page/card surfaces. No hard-coded hex for component chrome.
4. **Utilities are for layout/spacing** (`d-flex`, `mb-3`, `col-*`, `text-end`),
   not for reinventing component appearance.
5. **Icons:** use **Feather** (`fe`).
6. **Responsive layouts required.** Use Bootstrap breakpoints so UI reflows from
   narrow mobile through desktop (for example `col-12 col-sm-6 col-xl` for
   metric tiles). Do not ship desktop-only grids that merely squeeze on small
   screens.
7. **Accessibility:** prefer semantic HTML; add ARIA only when the native
   element does not already expose the right role or name. See the frontend
   style rule for the standing checklist.
8. **Fit, don’t force.** Prefer predetermined variants in this document first.
   If nothing close exists, Bootstrap utilities/components may be used for
   layout and reasonable composition. Do not break these rules (fake component
   variants, Lucide in HTMX, ignore a11y/responsive, one-off CSS) just to
   pixel-match a mock. Ask before inventing a new recurring visual variant.
