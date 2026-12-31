# Creating themes

Start with a [bundled theme](README.md#bundled-themes) from the Chroma UI
version your application uses. See the [gallery](GALLERY.md) for previews.
For Spaceship variants, `-light` and `-dark` describe the accents; both
use a dark page background.

## Create a Blue theme

From the Chroma UI checkout, run the following in a shell with GNU sed.
Use a new directory outside the checkout as a staging area. The example
copies the entire [Light theme](assets/themes/light/), changes its selector
to match the new directory name and sets blue accent colors.

```sh
stage=$(mktemp -d)
cp -R assets/themes/light "$stage/blue"
sed -i 's/data-theme="light"/data-theme="blue"/g;
        s/--primary-color: .*/--primary-color: #2563eb;/;
        s/--primary-hover: .*/--primary-hover: #1d4ed8;/' "$stage/blue/theme.css"
cat > "$stage/blue/theme.yaml" <<'EOF'
name: Blue
author: Your Name
description: Cool blue theme
version: 1.0.0
EOF
printf 'Theme directory: %s\n' "$stage/blue"
```

Copy `blue/` into your application's local theme directory, reload its
catalog and select `blue`. The application controls where themes are
installed and how selections are saved. To replace an existing theme
instead, keep its original directory name and selectors.

## Start from scratch

Create a directory named `my-theme`. Follow the [metadata and ID rules](README.md#local-theme-overrides)
and save this as `my-theme/theme.yaml`:

```yaml
name: My Custom Theme
author: Your Name
description: A custom light theme
version: 1.0.0
```

Save this starting point as `my-theme/theme.css`. Scope declarations to
the directory ID and set `color-scheme` to match the design.

```css
:root[data-theme="my-theme"] {
    color-scheme: light;
    --primary-color: #2563eb;
    --primary-hover: #1d4ed8;
    --bg-color: #f8fafc;
    --bg-image: none;
    --surface-color: #ffffff;
    --text-color: #0f172a;
    --text-muted: #475569;
    --border-color: #cbd5e1;
}
```

Compare with the complete [Light stylesheet](assets/themes/light/theme.css)
before shipping. The number of variables varies by theme; older examples
referred to 40.

Keep artwork in `my-theme/assets/`. Use relative URLs such as
`url(assets/panel.svg)` and consume URL-valued variables in the theme
stylesheet so they resolve relative to the theme, not the shared CSS.
Local replacements must supply all their own files.

Check contrast, keyboard focus, reduced motion and different screen sizes
in both bright and dim lighting. Preserve the [item state colors](README.md#item-state-color-contract).

## Theme Variables Reference

### Colors

- `--primary-color` - Main accent color (buttons, links, highlights)
- `--primary-hover` - Hover state for primary elements
- `--secondary-color` - Secondary UI elements
- `--success-color` - Success indicators (green)
- `--danger-color` - Error/delete actions (red)
- `--warning-color` - Warning indicators (orange/yellow)

### Backgrounds

- `--bg-color` - Main page background color
- `--bg-image` - Optional gradient overlays on background
- `--surface-color` - Cards, panels, modals (can be gradient)
- `--surface-hover` - Hover state for surfaces

### Typography

- `--text-color` - Main text color
- `--text-muted` - Secondary/muted text (timestamps, descriptions)
- `--font-sans` - Main body font stack
- `--font-display` - Display/heading font stack

### Borders & Dividers

- `--border-color` - Border color for cards, inputs, dividers

### Shadows

- `--shadow` - Standard shadow for cards and buttons
- `--shadow-lg` - Larger shadow for hover states and modals

### Navigation

- `--nav-active-bg` - Background for active navigation items
- `--nav-active-border` - Border for active navigation items
- `--nav-active-shadow` - Shadow for active navigation items
- `--menu-scrim-color` - Dim overlay around the menu
- `--menu-scrim-padding` - Extra space around the menu overlay

### Layout

- `--radius` - Border radius for rounded corners
- `--spacing` - Base spacing unit (padding, margins)

## Advanced: Conditional Styles

You can add media queries or conditional styles within your theme.css:

```css
:root[data-theme="my-theme"] {
    --primary-color: #2563eb;
    /* ... other variables ... */
}

/* Adjust for smaller screens */
@media (max-width: 768px) {
    :root[data-theme="my-theme"] {
        --spacing: 0.75rem;
    }
}

/* High contrast mode */
@media (prefers-contrast: more) {
    :root[data-theme="my-theme"] {
        --border-color: #000000;
    }
}
```

## CRT Starfield artwork

`crt-starfield-1` uses artwork derived from the original
[crt-hero.png](https://github.com/githubixx/vdradmin-go/blob/06a599290c94f9afbbb6fb8586877155b585a70e/web/static/img/themes/crt-starfield-1/crt-hero.png) across every page.
The optimized `crt-hero-fade.webp` dissolves the television scene into
`crt-sky.webp`, a dark photographic starfield derived from the sky in the same
image. Both runtime WebPs are embedded by Chroma UI. Page content starts
immediately below the navigation and overlays the television; no hero spacer
is inserted. The background scrolls with the page; occasional CSS comets stop
moving when reduced motion is preferred. No reference-site images or logos
are bundled.

To recreate the runtime WebPs, copy the complete [CRT Starfield theme](assets/themes/crt-starfield-1/)
to a working directory outside the checkout. Save the source image there as
`crt-hero.png`, alongside `theme.css`. Run ImageMagick from that directory.
The dimensions assume the original 1672x941 image. Keep the source and
attribution details, but install only the theme files and runtime assets.

```bash
mkdir -p assets
magick crt-hero.png -alpha on \
    \( -size 1x941 gradient:white-black -level 0%,32% -resize 1672x941\! \) \
    -compose CopyOpacity -composite -quality 88 \
    assets/crt-hero-fade.webp
magick crt-hero.png \
    -crop 1672x300+0+0 +repage \( +clone -flip \) -append \
    -fill '#08101d' -colorize 17 -quality 87 \
    assets/crt-sky.webp
```

The image-model prompt used for the scene was:

> Original editorial product photograph for a dark astronomy-themed television scheduling dashboard. Wide 16:9 composition: a late-1970s portable CRT television with physical dials, curved glass and gently worn graphite casing stands on dark ground under a detailed midnight sky. On its screen is an original abstract space-program telemetry graphic with orbital arcs, a planet silhouette, and dim amber and cyan indicator lights. A thin golden glow marks the distant horizon; small sharp stars vary naturally in brightness, with a few faint meteor traces. Cinematic but crisp, dimensional lighting, restrained ink/navy/charcoal and amber palette. Keep the entire CRT in the middle third, with generous sky above and room to crop at the sides; fade the bottom into near-black. No typography, labels, watermarks, logos, people, additional devices, recognizable mission insignia, broadcast footage, glowing blobs, or exaggerated nebulae. Render at approximately 2400x1350. Also create a separately composed portrait 4:5 mobile version with the whole CRT visible and extra sky above.
