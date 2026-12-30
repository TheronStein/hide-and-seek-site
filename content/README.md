<!-- content/README.md -->
<!-- System: hns-site -->
<!-- How to write and edit the Hide and Seek website's content: home page, classes, arenas, pages, posts, settings, images. -->

# Writing the Hide and Seek website

Everything a visitor reads lives in this folder, as Markdown and YAML files.
These files are the only source of truth. The server reads them at every start
and builds a SQLite database from them (`data/content.db`). The database is a
derived index: never edit it, delete it whenever you like, it is rebuilt.

Use **Al Dente** and **Lexi Mayfield** for all credits, including historical
releases and imported map lists. The importer flags retired names in YAML,
pages and posts, including drafts. Run `go test ./...` before publishing to
check templates, captions and generator scripts too. Check artwork and audio
when preparing new media.

```
content/
├── data/
│   ├── site.yaml     site name, nav, footer, /news heading, 404 text, studio_url, mod_source_url
│   ├── home.yaml     the home page, section by section
│   ├── classes.yaml  the twelve classes (the roster and the class panel)
│   ├── arenas.yaml   the twenty arenas (the arena list and panel)
│   └── images.yaml   named images that every other file can share
├── pages/            one file per page: pages/{slug}.md  -> /{slug}
├── posts/            one file per news post: posts/YYYY-MM-DD-{slug}.md -> /news/{slug}
└── media/            your own pictures, served at /media/... (create it when needed)
```

## Daily use

```bash
site-dev                               # live preview on http://127.0.0.1:8191; saving a file reloads the browser
go run . new post "Arena patch notes"  # writes posts/2026-12-18-arena-patch-notes.md
go run . new page "Rooftop Run" --template game   # writes pages/rooftop-run.md
go run . import                        # check every file; exits non-zero and lists every error
```

New files start with `draft: true`: they are hidden on the site until you remove
that line. To see drafts while writing, run with `SHOW_DRAFTS=1`
(`SHOW_DRAFTS=1 site-dev`).

Mistakes are loud on purpose. A misspelt key, a missing title or an image that
does not exist stops the import (and the server start) with a message naming
the file and the field, for example:

```
pages/workshop.md: line 4: field colour not found in type page frontmatter
posts/2026-12-18-hello.md: title: required
data/classes.yaml: classes[3].team: "hunters" is not hiders or seekers
pages/workshop.md: hero: no image named "workshop" in data/images.yaml
```

## File format

A page or post is YAML frontmatter between two `---` lines, then the body in
Markdown:

```markdown
---
title: Map Workshop
template: game
summary: One sentence for the title band, cards and search engines.
---

The body, in **Markdown**.
```

YAML tips: put text in quotes when it contains `: ` (a colon and a space) or
starts with a special character such as `{`, `[`, `*`, `&`, `#` or a quote:
`title: "Placeholder: a short update"`. Numbers that must stay text go in
quotes too (`value: "32"`, `when: "2010"`).

### Markdown body

GitHub-flavoured Markdown: headings, **bold**, *italic*, links, lists, tables,
`code`, fenced code blocks. Headings get ids automatically
(`## The betas` → `id="the-betas"`), so you can link to
`/the-original-mod#the-betas`. Straight quotes and apostrophes become
typographic ones (`it's` → `it’s`), `--` becomes an en dash and `...` an
ellipsis.

Raw HTML is allowed in the body (only you write these files, so it is trusted
as-is). Use it for what Markdown cannot say, such as the definition list on
`pages/about.md` or a picture with a caption:

```html
<figure><img src="/media/picture.webp" alt="What it shows." width="1280" height="720" loading="lazy"><figcaption>Caption</figcaption></figure>
```

Leave a blank line before and after an HTML block. Fields marked "HTML" in the
YAML files below are trusted the same way.

### Settings in text: `{{studio_url}}` and `{{mod_source_url}}`

Write `{{studio_url}}` wherever you link to the ChaosCore site and
`{{mod_source_url}}` for the original mod's source (in a body, a link `url:`,
or any `url:` in `home.yaml`; in quotes in YAML: `url: "{{studio_url}}"`). They
are replaced by the values in `data/site.yaml`. An unknown `{{name}}` is an
error.

`studio_url` can also be set with the `CHAOSCORE_URL` environment variable,
which wins over `site.yaml`. **Before deploying, change `studio_url` (or set
`CHAOSCORE_URL`) to the real ChaosCore domain**: it currently points at the
local preview, `http://127.0.0.1:8290`.

## Pages: `pages/{slug}.md`

The file name is the address: `pages/workshop.md` → `/workshop`. Use
lower-case letters, digits and hyphens. `news`, `classes`, `arenas`, `static`,
`media` and `healthz` are taken by the site itself.

| Field | Required | Meaning |
|-------|----------|---------|
| `title` | yes | Page title |
| `template` | yes | Layout: `game`, `article`, `info` or `gallery` (below) |
| `summary` | | Plain text: the line under the title and the search-engine description |
| `hero` | | The main picture (see Images) |
| `gallery` | | List of images |
| `links` | | Buttons: list of `{label, url}`. A `url` starting with `/` or `#` stays on this site |
| `nav` | | `true` puts the page in the top bar |
| `nav_order` | | Position in the top bar: How it plays 10, Classes 20, Arenas 30, News 40, In development 90 |
| `nav_title` | | Shorter label for the top bar (default: `title`) |
| `draft` | | `true` hides the page (shown with `SHOW_DRAFTS=1`) |

The layouts:

- `game`: the `hero` full width with the title and `summary` over it, then the
  body beside the `links` buttons, then the `gallery` two across. Example:
  `pages/workshop.md`.
- `article`: a long reading column under the `hero`, then the `gallery` and the
  `links`. Example: `pages/the-original-mod.md`.
- `info`: a short plain page: title, `summary`, the `hero` as a framed shot,
  the body and the `links`. Example: `pages/about.md`.
- `gallery`: title and `summary`, an optional body, then every image in
  `gallery` as a wall; each opens full size. Example: `pages/gallery.md`.

## Posts: `posts/YYYY-MM-DD-{slug}.md`

The file name gives the date and the address:
`posts/2026-12-18-arena-patch-notes.md` → `/news/arena-patch-notes`, dated
18 December 2026. The newest posts are listed first on `/news`.

| Field | Required | Meaning |
|-------|----------|---------|
| `title` | yes | Post title |
| `date` | | `YYYY-MM-DD`; overrides the date in the file name |
| `summary` | | Plain text: the lede, the card and the search-engine description |
| `cover` | | Image for the card and the top of the post |
| `tags` | | List of words, e.g. `[Devlog, Arenas]` |
| `draft` | | `true` hides the post |
| `placeholder` | | `true` marks sample content: the post shows `placeholder_notice` from `site.yaml`, and a `Placeholder` tag is drawn as a warning chip |

```markdown
---
title: Arena patch notes
summary: Three districts got new routes.
cover: shot-ashworks
tags: [Devlog, Arenas]
---

The body.
```

The two posts here now are placeholders (`placeholder: true`). Delete them
once real posts exist.

## Images

An image field (`hero`, `cover`, `gallery` entries, and every image in
`home.yaml`) is a **name** from `data/images.yaml`, a name with some fields
changed, or written out in full:

```yaml
hero: shot-workshop          # a name from data/images.yaml

hero:                        # a named image with some fields changed
  use: shot-workshop
  alt: What this picture shows here.
  caption: The Switchyard template

hero:                        # or in full
  src: /media/rooftop-run-1280.webp
  srcset: /media/rooftop-run-720.webp 720w, /media/rooftop-run-1280.webp 1280w   # optional
  sizes: "(min-width: 1100px) 1040px, 100vw"                                      # optional, with srcset
  alt: What the picture shows, for people who cannot see it.
  caption: Rooftop Run · the north tower   # optional caption bar
```

- `src` (and every file in `srcset`) starts with `/static/` (the site's own
  art in `static/img/`) or `/media/` (your pictures: put the file in
  `content/media/`, e.g. `content/media/rooftop-run-1280.webp` →
  `/media/rooftop-run-1280.webp`).
- `width` and `height` are read from the `src` file (PNG, JPEG, GIF, WebP)
  when you leave them out. Give them yourself for SVGs, pictures on another
  site (`https://...`), or to reserve a different box than the file's size.
- A missing file is an error.
- Use WebP around 1280 pixels wide for screenshots, with a 720-wide copy in
  `srcset`.
- Images in `data/images.yaml` are reusable by name; changing one there
  changes it everywhere it is used. The `shot-*` and `map-*` entries pin
  `width` and `height` to the box the page has always reserved for them.

## Settings: `data/site.yaml`

| Field | Meaning |
|-------|---------|
| `name` | Site name (required): browser-tab titles and the logo's label |
| `description` | Search-engine and social description of the home page |
| `og_image` | Social preview picture |
| `studio_url` | The ChaosCore site, `{{studio_url}}` (see above; `CHAOSCORE_URL` overrides) |
| `mod_source_url` | The original mod's source, `{{mod_source_url}}` |
| `nav` | Fixed top-bar entries `{label, url, order, highlight}`; pages with `nav: true` join them, sorted by order. `highlight: true` draws the hazard-yellow chip |
| `footer_studio` | HTML: the text of the footer's ChaosCore link |
| `footer_notes` | HTML: the footer's paragraphs |
| `news` | Head of `/news`: `kicker`, `title`, `lede` |
| `not_found` | The 404 page: `title` (browser tab), `kicker`, `heading`, `text`, `button` |
| `placeholder_notice` | HTML: shown at the top of posts marked `placeholder: true` |

## The home page: `data/home.yaml`

The file follows the page from top to bottom. Each section's `head` (or the
section itself, for `cast` and `arenas`) has a `kicker`, a `title` and an
optional `lede`.

| Section | What it holds |
|---------|---------------|
| `meta` | The home page's browser-tab `title` |
| `hero` | `art` (the key art image), `title_ice` and `title_ember` (the two headline lines), `lede`, `hint`, `links` (buttons), `stats` (`value`/`label` readouts), `modes` (the chips) |
| `trailer` | `head` and the `video` (`src`, `poster`, `width`, `height`, `caption`) |
| `play` | `head`, the numbered `steps` (`number`, `title`, `text`, `clock`), the two `teams` (`team: hiders` or `seekers`, `tag`, `title`, `icon`, `points` as `{lead, text}`, `shot`) and a `note` |
| `cast` | Head of the class roster; the classes come from `classes.yaml` |
| `arenas` | Head of the arena list; the arenas come from `arenas.yaml` |
| `moves` | `head`, `clips` (looping videos with `lead` and `text`), `tiles` (`value`, `unit`, `title`, `text`) and `cards` (`kicker`, `title`, `text`, `image`, optional `link`) |
| `history` | `head`, the timeline `eras` (`when`, `title`, `text`, `accent: peak` or `now`), the `link` button and the `shot` |
| `status` | `head` and the `follows` cards (`title`, `text`, `url`, `icon`) |

Video files (`src`, `poster`) must exist under `static/`.

## Classes: `data/classes.yaml`

`default` is the class the panel opens on. `classes` lists them in roster
order (hiders first, in the game's order):

| Field | Meaning |
|-------|---------|
| `id` | Lower-case id: the address `/classes/{id}` and the portrait `static/img/cast/{id}.webp` (which must exist) |
| `name` | Class name (required) |
| `team` | `hiders` or `seekers` (required) |
| `mod_name` | Its name in the Doom mod, when that differed |
| `row` | Its row in `static/img/faces.webp` |
| `role`, `job`, `play`, `counter` | The field guide: what it is, its job, how to play it, how the other team answers it |
| `health`, `armor` | Numbers on the stat bars |
| `speed` | Percent of base running speed |
| `equipment` | List of item names |
| `abilities` | List of `{key, name, text}`; `key` is the default binding |

Portraits and the faces sheet are made by `tools/build_assets.py`.

## Arenas: `data/arenas.yaml`

`default` is the arena the panel opens on. `arenas` lists them in order (the
two cities, then the districts):

| Field | Meaning |
|-------|---------|
| `id` | Lower-case id: the address `/arenas/{id}` and the screenshot name |
| `name` | Arena name (required) |
| `kind` | `City` or `District` |
| `flag` | The `hns-play` launch flag |
| `screenshot` | `true` when `static/img/maps/{id}-640.webp` and `{id}-1280.webp` exist (made by `tools/build_assets.py`); `false` shows a "screenshot to come" plate |
| `tagline` | One line under the name |
| `routes` | List of paragraphs: the routes worth knowing |
| `extras` | More views under the panel: list of `{src, caption}` (full `/static/...` or `/media/...` paths) |

Every file is checked as strictly as the pages: unknown keys are errors.
