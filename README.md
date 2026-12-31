# Chroma UI

Reusable themes for server-rendered Go applications, initially extracted from
[vdradmin-go](https://github.com/githubixx/vdradmin-go).

The library embeds 55 themes, a validated theme catalog, shared component CSS,
configurable navigation templates, and optional JavaScript helpers. Applications
retain their own content, routes, layouts, authorization, and theme selection.

## Gallery

The standalone showcase using `crt-starfield-1`:

![Memory Desk showcase using the CRT Starfield 1 theme](screenshots/crt-starfield-1.png)

See [GALLERY.md](GALLERY.md) for screenshots of the bundled themes.

## Installation

Requires Go 1.26 or newer. Import path: `github.com/githubixx/chroma-ui`,
package name: `chromaui`.

To add the latest available Go module version:

```sh
go get github.com/githubixx/chroma-ui@latest
```

For reproducible updates, select an exact published version or pushed commit
hash instead of `latest`, and review the resulting `go.mod` and `go.sum`.

## Release readiness

Before tagging, run the standalone checks in [Validation](#validation), review
the documentation and public API, and commit the intended release contents.
Tag that exact commit and push it explicitly; never move an existing release
tag to different contents.

Go module version tags require a leading `v`, for example `v0.1.0`. See the [Go module version rules](https://go.dev/ref/mod#versions).

A branch merge or GitHub Release is not required for Go to fetch a pushed
revision. CI validates the library but does not commit, tag, push, or publish;
there is no automated publishing workflow. After pushing the chosen tag or
commit, verify it resolves through Go with workspaces disabled before updating
consumers. A successful local workspace build is not a substitute.

## Standalone showcase

```sh
go run ./examples/showcase -addr 127.0.0.1:18764 -assets-prefix /demo/skin
```

Open <http://127.0.0.1:18764/>. Switch between **Memory Desk** and **Mail Console** to see application-owned branding, menus, active links, display badges, action labels, text icons, and inline SVG buttons using the same shared components. These are presentation examples. Demo action buttons do not modify data.

Try all themes and System mode, mobile widths, and the native-select toggle.
The showcase embeds its page and shared assets into its binary; it does not
need another application checkout or working-directory-relative asset files.

## Foundation API

```go
catalog, err := chromaui.NewCatalog(nil)
if err != nil {
    return err
}

mux := http.NewServeMux()
mux.Handle("/ui/", http.StripPrefix("/ui", catalog.Handler(logger)))
```

This exposes shared assets including `/ui/fonts/`, `/ui/themes/<id>/theme.css`, and each theme's
`assets/` files.
Render the selected ID on the document root:

```html
<html data-theme="light">
<head>
  <link rel="stylesheet" href="/ui/css/base.css">
  <!-- Application layout stylesheet goes here. -->
  <link rel="stylesheet" href="/ui/themes/light/theme.css">
  <!-- Optional, narrowly scoped application compatibility styles go last. -->
  <script src="/ui/js/theme.js"></script>
  <script defer src="/ui/js/menu.js"></script>
  <!-- Optional: omit this script to retain native selects. -->
  <script defer src="/ui/js/select.js"></script>
</head>
```

Theme styles define presentation variables, including `--font-sans`,
`--font-display`, `--primary-color`, `--bg-color`, `--bg-image`,
`--surface-color`, `--text-color`, `--text-muted`, `--border-color`, `--shadow`,
`--radius`, and `--spacing`. `--surface-color` can contain a gradient: use it
with `background`, not `background-color`.

Keep stylesheet ordering **shared foundation → application layout → selected
theme → application compatibility adjustments**. For System mode, omit the
`data-theme` attribute and selected-theme link; the shared stylesheet follows
`prefers-color-scheme` and updates when the OS preference changes.

Applications own theme selection, persistence, routes, authorization, domain
layout, and all navigation/button content. `system` is a selection mode, not a
catalog theme. An explicit server-rendered theme is never replaced by the
bootstrap. `data-theme-default` optionally supplies an explicit server fallback;
if used, include that theme's stylesheet too. Omitted or `system` defaults
leave `data-theme` unset. The helpers never persist a selection in cookies or
local storage. The bundled themes use locally served fonts and do not request
Google Fonts at runtime.

Catalog metadata includes `Theme.Bundled`, which identifies the selected source
after whole-theme overrides are applied. Applications can use it to gate
built-in-theme-specific compatibility rules without applying them to a local
replacement with the same ID. This value is assigned by the catalog, not YAML.

### Bundled themes

| ID | Visual family |
| --- | --- |
| `light` | Light neutral surfaces |
| `dark` | Dark neutral surfaces |
| `astro-visor-1` | Retro-futuristic helmet visor HUD theme with deep petrol-teal glass panels, glowing amber-coral bezel accents, and fixed exoplanet horizon artwork |
| `aurora-glass-1` | Aurora artwork, glass panels, and framed controls |
| `cartoon-1` | Rounded, colorful panels and Fredoka typography |
| `fitness` | High-energy colors and textured surfaces |
| `funny-raccoon-1` | Vintage monochrome screenprint with a laughing raccoon selfie, UFO, and ink-and-paper panels |
| `glas-1` | Light glass surfaces |
| `glas-2` | Midnight indigo glass surfaces with magenta-violet and cyan highlights |
| `glas-3` | Dark smoked charcoal glass surfaces with crisp silver specular rims and turquoise-cyan accents |
| `gold-1` | Gold accents and polished surfaces |
| `golden-moon` | Lunar artwork and SVG button treatments |
| `golden-orbit-1` | Cosmic obsidian-and-gold bitmap canvas, 9-slice HUD frames, translucent smoked panels, and brushed-amber controls |
| `hacker-1` | Petrol-teal grid, Share Tech Mono typography, photorealistic server-room artwork, and looping terminal streams |
| `leather-style-red-1` | Cinematic fashion artwork, glossy red patent surfaces, and chrome frames |
| `leather-style-black-1` | Natural-color fashion artwork, glossy black patent surfaces, and chrome frames |
| `lighting-1` | Luminous panels and electric accents |
| `luxury-1` | Glossy panels and pill controls |
| `mantle-1` | Charcoal panels, gradient accents, and serif headings |
| `matrix-1` | Glossy obsidian-and-emerald digital rain bitmap theme with two-layer animated cascading code, cyber-noir backdrop artwork, 9-slice HUD frames, and lacquered glass controls |
| `metal-1` | Metallic gradients and panel flares |
| `noir-observatory-1` | Dark monochrome planetarium exhibition theme with deep matte obsidian surfaces, warm ivory accents, italic serif display headings, and fixed eclipse starfield artwork |
| `orbital-amber-1` | Curved copper CRT telemetry theme with obsidian glass surfaces, subtle scanlines, and glowing amber phosphor accents |
| `orbital-amber-2` | Retro-futuristic orbital star-map theme with slate-navy telemetry panels, cream-gold accents, mint-cyan highlights, and striped amber controls |
| `raumpatrouille-1` | 1960s black-and-white sci-fi glossy bitmap theme with spaceship Orion artwork, chrome 9-slice frames, lacquered glass panels, and Michroma display typography |
| `raumpatrouille-2` | Matte 1960s monochrome TV console with Michroma headings and a grainy starfield. A silver Orion fades in low in the sky and banks overhead, revealing its underside through 40 Blender-rendered views. The six-second flyby repeats every 30 seconds unless reduced motion is requested. Load `theme.js` in the page head to keep the flyby synchronized across page loads. |
| `retro-arcade` | Pixel typography, noise, and arcade effects |
| `retro-arcade-2` | 16-bit Amiga space-shooter styling, beveled cobalt chrome, pixel planets, and low-CPU cruising starfighters |
| `retro-telemetry-1` | Matte dusty charcoal retro-futuristic telemetry surfaces with muted ice-cyan and warm sand-cream accents |
| `rsi-megademo-1` | Amiga loader bitmap theme with fixed artwork, translucent 9-slice framed panels, chrome and amber controls and a flickering lighter |
| `solar-system-1` | Solar-system background artwork |
| `space-night-1` | Responsive night-sky artwork |
| `spaceship-2` | Sharp SVG-framed controls, panels, and state fills |
| `spaceship-<color>-<dark\|light>` | 20 HUD palettes with angular decorations |
| `crt-starfield-1` | CRT/starfield artwork and restrained comet animation |
| `tactile-cyan-1` | Dark neumorphic matte charcoal surfaces with sculpted shadows and glowing aqua-cyan LED accents |
| `winter-1` | Glossy cranberry panels and honey-gold accents over a snowy scene with Santa, pets, a swaying snowman, and an occasional comet |

RSI Megademo 1 reimagine the Red Sector Inc. Amiga loader
as a fixed backdrop behind smoked panels. Vertical `Loading` lettering on the
left edge alternates with `Decrunch` on the right. Both shrink to fit the side
margins on smaller screens, each fading in for two seconds, holding for four
and fading out for two. Reduced motion keeps Loading and the four-frame flame
static.

Hacker 1 uses locally served desktop and portrait artwork. Fictional web-node
terminal streams reveal lines, fade, and loop behind the page: two on wide
screens and one on mobile. The optional `theme.js` helper randomizes each desktop
stream within its side on page load and at the start of each new loop. Without
JavaScript the streams still loop at their default positions. Reduced-motion mode keeps the text still; print hides it.

Winter 1 uses locally served desktop and portrait artwork and a layered
bitmap snowman. Its animations run without JavaScript; reduced-motion mode
keeps the scene still and omits the comet. In portrait layouts, scroll below
the content to see the pets and snowman unobstructed.

Aurora Glass and the Leather Style themes use resolution-independent CSS
reflections and beveled edges, with recessed form fields and raised buttons.
Their original artwork and palettes are preserved; the material treatments
scale with the controls rather than relying on enlarged bitmap highlights.

Spaceship palette colors are `blue`, `cyan`, `green`, `grey`, `magenta`,
`mono`, `orange`, `purple`, `red`, and `yellow`. Both accent variants retain
their original dark color scheme; `light` means lighter accents, not a light
page background.

Original theme IDs and metadata are retained. Artwork URLs are theme-relative,
so mounting assets below an application-chosen prefix works without root-level
static routes. CRT desktop/mobile backgrounds, reduced-motion behavior, and
print suppression are preserved.
For artwork stored in a custom property, the theme consumes that property in
its own stylesheet (for example, a theme-local `body` background rule). CSS
resolves relative URLs where a property is consumed; consuming the same
relative token only from the shared stylesheet would target its `css/` folder.

Generic lists use `.ui-item` and its subcomponents; activity/warning/error
states use `.is-active`, `.is-warning`, and `.is-error`.
An inactive item uses `.is-inactive`, independently of disabled form controls.
Application-specific state treatments, timelines, columns, and page layouts
are deliberately not part of the library. Consumers retain those rules in
their own stylesheets without redefining generic component semantics.

## Components and navigation

The CSS contract provides these reusable hooks:

| Hook | Purpose |
| --- | --- |
| `.container` | Centered, responsive content width |
| `.card`, `.panel` | Generic surfaces |
| `.toolbar` | Wrapping control/action grouping |
| `.ui-pager` | Centered, wrapping previous/range/next composition; optionally combine with `.toolbar` |
| `.btn`, `.btn-primary`, `.btn-secondary`, `.btn-danger` | Buttons/links; content belongs to the application |
| `.badge` | Display badge, not an authorization mechanism |
| `.ui-list`, `.ui-item` | Generic list items, without application-specific class names |
| `.ui-item.is-active`, `.is-warning`, `.is-error` | Healthy activity, attention, and error states |
| `.ui-item.is-inactive` | Muted inactive item, not an error |
| `.form-grid`, `.radio-group`, `.form-actions` | Form layout helpers |
| `.data-table` | Styled table, with optional `tr.is-selected` and `td.actions` |
| `.progress` → `.progress-bar` | Progress track/bar; set bar width for determinate progress |
| `.nav-brand`, `.nav-right`, `.nav-burger`, `.nav-burger-menu` | Compatible navigation markup |

### Pager

Compose `.ui-pager` with existing themed buttons and an application-owned range
label. Add `.toolbar` for a themed surface, or omit it for a bare pager:

```html
<nav class="ui-pager toolbar" aria-label="Item pages">
  <button class="btn btn-secondary btn-nav" type="button"
          aria-label="Previous page" disabled>&lt;</button>
  <span role="status" aria-live="polite" aria-atomic="true">Items 1–4 of 12</span>
  <button class="btn btn-secondary btn-nav" type="button"
          aria-label="Next page">&gt;</button>
</nav>
```

The layout centers and wraps its contents at narrow widths. Range text can
wrap, including long unbroken labels. The `hidden` attribute hides the entire
pager, including when combined with `.toolbar`. Native buttons retain their
theme's focus and disabled treatment.

Applications own all labels, symbols, ranges, event handlers, URLs, disabled
states and focus behavior. Disable Previous on the first page and Next on the
last page; disable both for a single page, or hide the pager when unnecessary.
Give symbol-only buttons accessible names and distinguish navigation landmarks
if a page contains multiple pagers. Update the existing status node when client
code changes the range so assistive technology can announce it.

No paging JavaScript or Go model is provided. For server navigation without
JavaScript, applications can use normal links for enabled directions and
disabled buttons for unavailable ones, or submit buttons in an application-owned
form. `aria-disabled` on a link alone does not prevent navigation.

### Item state color contract

Every bundled theme and custom theme must preserve these meanings:

| Item state | Required border or frame accent | Meaning |
| --- | --- | --- |
| `.ui-item` without a state | Ordinary theme border, distinct from active | No status implied |
| `.ui-item.is-active` | Green | Healthy activity, not an error |
| `.ui-item.is-warning` | Yellow or orange | Attention needed |
| `.ui-item.is-error` | Red | Error or intervention needed |
| `.ui-item.is-inactive` | Muted, visually distinct from active | Inactive, not an error |

Exact shades, glow, backgrounds, and decorative details may match the theme,
but must not swap these hues or replace them with a monochrome palette.
A visible colored edge is sufficient in general; Spaceship themes use the
semantic color around the full border, including HUD corner decorations.
SVG-framed themes must color the frame itself, not only the content inside it.
Default items must not reuse the active status border. Keep text or icons
alongside color so status is not conveyed by
color alone.

Button palettes and application-specific states are separate: consumers may
retain domain-specific treatments in their own compatibility stylesheet
without redefining the generic item meanings.

Item subcomponents are `.ui-item-info` (containing an `h3`),
`.ui-item-subtitle`, `.ui-item-meta`, and `.ui-item-actions`. Indeterminate
progress adds `.progress-indeterminate` to the track; supply appropriate
progress ARIA attributes in application markup. Native `<progress>` does not
use the shared progress classes.

Gold 1, Luxury 1, and Solar System 1 retain their decorative palettes, but generic
active/error items use green/red borders so their status remains recognizable.
Lighting 1 uses its neon green for healthy activity, including the edge glow,
and reserves its neon red for errors.

Inputs, selects, textareas, tables, and progress presentation are demonstrated
in the showcase. The application still owns page/domain layouts.
Generic spaceship-family effects accompany the bundled HUD themes.

For themed form controls, use `.form-grid` with direct label/control pairs.
Text inputs need an explicit supported `type` attribute:

```html
<form class="form-grid">
  <label for="title">Title</label>
  <input type="text" id="title" name="title">
  <label for="notes">Notes</label>
  <textarea id="notes" name="notes"></textarea>
</form>
```

The shared input selectors cover `text`, `number`, `password`, `date`, and
`time`. Other application-specific control types can be styled by the consumer.

Add shared partials to an application's `html/template` set:

```go
templates, err := chromaui.ParseTemplates(template.New("application"))
if err != nil {
    return err
}
// Parse application pages into the same set, then render:
header := chromaui.Header{
    Brand: "Example App", BrandHref: "/", PageTitle: "Items",
    Badge: "Editor", MenuLabel: "Navigate", NavigationLabel: "Primary",
    Items: []chromaui.MenuItem{
        {Label: "Overview", Href: "/", Icon: "+"},
        {Label: "Items", Href: "/items", Icon: "#", Active: true},
    },
}
err = templates.ExecuteTemplate(w, "chroma/header", header)
```

Alternatively, call `{{template "chroma/header" .Header}}` from an application
page. `BrandHref` defaults to `/`, `MenuLabel` to `Menu`, and `NavigationLabel`
to `Primary`. Empty page titles, badges, and icons are omitted. All text/icons
are HTML-escaped and URLs use Go's contextual escaping; no trusted HTML is
required. Applications filter visible items and enforce backend authorization.

Buttons are normal HTML: choose any label or text symbol. Put application-owned
SVG in your own templates, as the showcase does; there is no icon-font,
application-menu, or htmx dependency.

### Optional JavaScript

- `theme.js`: load in the head to honor server selection/defaults before
  rendering; the CSS handles System mode.
- `menu.js`: load with `defer` for outside-click closing and Escape focus
  restoration. Native `<details>` navigation works without JavaScript. Dynamic
  navigation works through event delegation.
- `select.js`: optional enhancement using the original custom-select visual
  hooks. Native controls retain their IDs, names, values, and form behavior.
  Disabled, multiple, listbox (`size`), and explicitly hidden selects are not
  enhanced. Use `class="is-pill"` on a select for the optional pill appearance.

Enhanced selects support labels, Arrow Up/Down, Home/End, Enter/Space,
Escape/Tab, disabled-option skipping, visible validation focus, and form
reset. Selection dispatches one native `input` and `change` event; the helper
does **not** separately submit forms already handled by `onchange`.
Opening a long dropdown scrolls its current selection into the list's visible
area without scrolling the enclosing card or page.
An open enhanced select raises its enclosing card/panel/item above sibling
surfaces, including hovered or filtered cards. Metal temporarily permits
overflow on that surface while the dropdown is open, without changing its
closed-panel clipping or flare treatment.
Metal dropdowns retain the metallic gradient over an opaque backing so page
content cannot show through; highlighted options use dark text on the light
metallic fill.
The other bundled themes likewise keep floating option lists opaque and their
selected text readable; translucent panel styling is not used as a substitute
for a dropdown backing.

The scripts use the `window.ChromaUI` namespace and avoid duplicate
initialization. Call `window.ChromaUI.initSelects(root)` after inserting a
fragment; the root itself can be a select. `htmx:load` events are also handled
without importing htmx. When changing native values/options programmatically,
dispatch a `change` event to refresh an existing widget.

## Local theme overrides

See [Creating themes](THEMES.md) for a working example, CSS variable
reference and artwork preparation instructions.

`NewCatalog` accepts an optional `fs.FS` whose root contains theme directories:

```text
themes/
  light/
    theme.yaml
    theme.css
    assets/
      panel.svg
```

Each theme requires a readable, nonempty stylesheet and a single YAML document:

```yaml
name: My Light Theme
author: Example
description: Application-specific Light replacement
version: 1.0.0
```

`name` is required; the other three fields are optional. Unknown metadata fields
are errors. IDs come from directory names and must be lowercase alphanumeric
words separated by hyphens. `system` is reserved.

For directories on disk, use `os.OpenRoot` and pass `root.FS()`; keep the root
open for the lifetime of the catalog and its handlers. Unlike `os.DirFS`, this
confines filesystem access even if links change concurrently. Symbolic-link
theme directories and detectable links in metadata/public asset paths are
rejected. A supplied filesystem is trusted to enforce its own namespace.

An optional override directory that does not exist can be omitted by the
application (`NewCatalog(nil)`); other opening errors must be reported. If a
filesystem is supplied, failure to read its root is an error, not an empty
catalog.

A local theme **replaces the entire bundled theme with that ID**. Missing
local artwork never falls back to bundled artwork. Use relative CSS references
such as `url(assets/panel.svg)` so assets work under any mount prefix.

`catalog.Themes()` returns independent metadata values sorted by ID.
`catalog.Theme(id)` performs an exact lookup. Invalid themes return a
`*chromaui.ThemeError` identifying the source, ID, and file; use `errors.As`
or `errors.Is` to inspect errors.

Call `catalog.Reload()` after adding/removing themes or changing metadata.
It validates the full replacement before publishing it; a failure leaves the
previous metadata and source selection intact. Assets are read live, not
snapshotted: CSS edits appear on browser refresh without a reload. Invalid or
removed source files are reported rather than silently replaced with bundled
content. Applications should serialize filesystem changes with discovery if
they need a consistent on-disk update.

## HTTP contract

- Mount below a prefix with the standard library's `http.StripPrefix`.
- Only `GET` and `HEAD` are supported.
- The handler serves `/css/base.css`, `/js/theme.js`, `/js/menu.js`, and
  `/js/select.js`, shared fonts at `/fonts/<family>/<filename>`, and the
  bundled license notices at `/fonts/NOTICES.txt`. Each theme exposes
  `/themes/<id>/theme.css` and image/font files under `/themes/<id>/assets/`.
- Supported asset extensions: `.png`, `.jpg`, `.jpeg`, `.gif`, `.webp`,
  `.avif`, `.svg`, `.ico`, `.woff`, `.woff2`, `.ttf`, `.otf`.
- Metadata, hidden paths, other file types, and directory listings are not
  exposed. Missing/invalid public paths return 404.
- Unexpected I/O errors return 500 and are logged with `log/slog`; a nil logger
  uses `slog.Default()`. No fallback hides failed overrides.
- Assets use `Cache-Control: no-cache`, content-based ETags, conditional
  requests, and range/HEAD support. Middleware and access policy remain with
  the application.

## Validation

Before pushing a new theme, run `bash scripts/check-ci.sh` with Go 1.26 and
Docker. It runs the Go checks below, then the complete browser suite in one
Playwright run so both browsers appear in the same report. **One passing run
is sufficient for normal validation.**

To run the checks individually:

```sh
GOWORK=off go mod tidy -diff
GOWORK=off go mod verify
GOWORK=off GOFLAGS=-mod=readonly go test -race ./...
GOWORK=off GOFLAGS=-mod=readonly go vet ./...
GOWORK=off GOFLAGS=-mod=readonly go build ./...
bash scripts/test-e2e.sh
```

The browser runner needs Docker, not host Node/browser installations. It builds
the standalone showcase with Go 1.26 and runs Chromium and Firefox in pinned
Playwright 1.64.1 Ubuntu amd64. Tests exercise both example applications,
desktop/mobile layout, all bundled themes and System mode, mounted artwork,
motion preferences, SVG frames/state fills, menus, keyboard and
pointer selects, reset/validation, dynamic fragments, single change handling,
and no-JavaScript fallback. These are library behavior/layout tests; consumers
remain responsible for testing their own application integration.

CI runs on pull requests and pushes to `master`, not on feature-branch pushes.
GitHub Actions runs one job per browser so Chromium and Firefox can finish
in parallel. Each job keeps a single Playwright worker, has a 30-minute
timeout, and uploads its own report even if the other browser fails.
The local command above still runs both browsers.

The matrix covers both sample applications at 1440px and 390px for every
bundled theme. Open-list checks compare pixels while changing the panels
underneath, check selected-text contrast, scroll to and click the last option,
and ensure the host card is not scrolled to compensate for clipping. Long-list
tests also verify the current selection is visible without a page jump.
Item-state checks verify semantic border hues, distinguish default from active,
and inspect rendered SVG frames. Spaceship variants additionally verify all
four rendered state-border edges and matching HUD corner decorations.

The original Google Fonts CSS fingerprints and the download URLs, local paths
and SHA-256 fingerprints of the shipped fonts are recorded in
[`test/e2e/resources.lock.json`](test/e2e/resources.lock.json). Go tests verify the bundled font
files against that record; browser tests reject external requests. Reports,
screenshots, and traces go to ignored `test-results/` and `playwright-report/`.
Browser selectors can be passed to the runner,
for example `bash scripts/test-e2e.sh --project=firefox`.

`--repeat-each` is optional and intended for troubleshooting intermittent
failures. To avoid repeating the full suite, replace `<theme-id>` with the
affected theme's ID and run its matching tests three times:

```sh
bash scripts/test-e2e.sh --grep '<theme-id>' --repeat-each=3
```

Copy any reports or failure artifacts you need to keep before the next run.

Develop against a local checkout with an external Go workspace, not a
committed local `replace` directive. Consumers must eventually pin a real
published revision; do not invent a release version.

## License and attribution

GPL-3.0-or-later; see [LICENSE](LICENSE).
Bundled fonts are separately licensed under the SIL Open Font License 1.1.
Distribute [the font notices](assets/fonts/NOTICES.txt) with binary packages.
The same file is embedded and served as `fonts/NOTICES.txt` relative to the
asset mount (for example, `/ui/fonts/NOTICES.txt`); applications can link to
it from their own licensing information. It contains the [per-family notices
and font logs](assets/fonts/licenses/), including the copyright years in the
Inter and Manrope binaries as well as those in the upstream license files.

Four families with reserved names use unchanged original distribution files,
not subsets from the Google Fonts API:

| Family | Binary source |
| --- | --- |
| Lora | Cyreal's [3.008 variable fonts](https://github.com/cyrealtype/Lora-Cyrillic/tree/403b1a66ca2e79f81d749c5299559e168591a4df/fonts/variable), regular and italic |
| Orbitron | The League of Moveable Type's [Light, Medium, Bold and Black TTFs](https://github.com/theleagueof/orbitron/tree/13e6a5222aa6818d81c9acd27edd701a2d744152); these are static weights, not the later variable-font fork |
| Press Start 2P | CodeMan38's [2.14 release](https://github.com/codeman38/PressStart2P/releases/tag/2.14), the `PressStart2P.ttf` member of the release ZIP |
| Share Tech Mono | Carrois's [1.002 OTF](https://github.com/googlefonts/googlefontdirectory-hg/blob/66f8f416831af7167a8ae3240c4677c87f4909c2/ofl/sharetechmono/src/ShareTechMono-Regular.otf) archived with the original FontLab source |

These are not all the same revisions as the former API builds. Orbitron's
static weights can change heading width and line breaks. The original Press
Start 2P and Orbitron releases also lack some characters covered by the API
builds, so the browser uses the theme's fallback fonts for those characters.
