// internal/content/content_test.go
// System: hns-site
// Tests for the content loader (frontmatter, strict keys, required fields, file names, images, classes, arenas, settings) and the content database.
package content

import (
	"bytes"
	"image"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

const (
	siteYAML    = "name: Test\nstudio_url: https://cc.test\nmod_source_url: https://src.test\nnav:\n  - {label: News, url: /news, order: 40}\n  - {label: Status, url: /#status, order: 90, highlight: true}\n"
	homeYAML    = "meta: {title: Home}\ntrailer:\n  video: {src: /static/clips/a.mp4}\n"
	classesYAML = "default: a\nclasses:\n  - {id: a, name: A, team: hiders}\n  - {id: b, name: B, team: seekers}\n"
	arenasYAML  = "default: x\narenas:\n  - {id: x, name: X, kind: City, screenshot: true}\n  - {id: y, name: Y, kind: District}\n"
)

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// tree returns a minimal valid content tree with the given files added or replaced.
func tree(files map[string]string) fstest.MapFS {
	fsys := fstest.MapFS{
		"data/site.yaml":    {Data: []byte(siteYAML)},
		"data/home.yaml":    {Data: []byte(homeYAML)},
		"data/classes.yaml": {Data: []byte(classesYAML)},
		"data/arenas.yaml":  {Data: []byte(arenasYAML)},
	}
	for name, data := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(data)}
	}
	return fsys
}

func static(t *testing.T) fstest.MapFS {
	return fstest.MapFS{
		"img/a.png":            {Data: pngBytes(t, 40, 30)},
		"img/a-small.png":      {Data: pngBytes(t, 20, 15)},
		"clips/a.mp4":          {Data: []byte("mp4")},
		"img/cast/a.webp":      {Data: []byte("webp")},
		"img/cast/b.webp":      {Data: []byte("webp")},
		"img/maps/x-640.webp":  {Data: []byte("webp")},
		"img/maps/x-1280.webp": {Data: []byte("webp")},
	}
}

func load(t *testing.T, files map[string]string) (*Bundle, error) {
	t.Helper()
	return Load(Source{Files: tree(files), Static: static(t)})
}

func mustLoad(t *testing.T, files map[string]string) *Bundle {
	t.Helper()
	b, err := load(t, files)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func wantErr(t *testing.T, files map[string]string, parts ...string) {
	t.Helper()
	_, err := load(t, files)
	if err == nil {
		t.Fatalf("no error, want one mentioning %q", parts)
	}
	for _, p := range parts {
		if !strings.Contains(err.Error(), p) {
			t.Fatalf("error %q does not mention %q", err, p)
		}
	}
}

func TestValidPage(t *testing.T) {
	b := mustLoad(t, map[string]string{
		"data/images.yaml": "shot:\n  src: /static/img/a.png\n  srcset: /static/img/a-small.png 20w, /static/img/a.png 40w\n  sizes: 100vw\n",
		"pages/workshop.md": `---
title: Map Workshop
template: game
summary: Build an arena.
hero:
  use: shot
  alt: The workshop
gallery: [shot]
links:
  - {label: ChaosCore, url: "{{studio_url}}"}
nav: true
nav_order: 50
nav_title: Workshop
---

## Draw a room

It's [the mod]({{mod_source_url}}).
`,
	})
	p := b.Pages[0]
	if p.Slug != "workshop" || p.Template != TemplateGame || p.NavLabel() != "Workshop" || p.NavOrder != 50 {
		t.Errorf("page = %+v", p)
	}
	if p.Hero.Alt != "The workshop" || p.Hero.Width != 40 || p.Hero.Height != 30 || p.Hero.Sizes != "100vw" || !strings.Contains(p.Hero.Srcset, "a-small.png 20w") {
		t.Errorf("hero = %+v (named image + override, size from the file)", p.Hero)
	}
	if p.Links[0].URL != "https://cc.test" {
		t.Errorf("link = %q", p.Links[0].URL)
	}
	for _, want := range []string{`<h2 id="draw-a-room">`, "It&rsquo;s", `href="https://src.test"`} {
		if !strings.Contains(p.BodyHTML, want) {
			t.Errorf("body %q lacks %q", p.BodyHTML, want)
		}
	}
	if b.DefaultClass != "a" || b.DefaultArena != "x" || len(b.Classes) != 2 || !b.Arenas[0].HasShot {
		t.Errorf("classes/arenas: %+v / %+v", b.Classes, b.Arenas)
	}
}

func TestUnknownKey(t *testing.T) {
	wantErr(t, map[string]string{"pages/a.md": "---\ntitle: A\ntemplate: info\ntagline: x\n---\n"}, "pages/a.md", "field tagline not found")
	wantErr(t, map[string]string{"pages/a.md": "---\ntitle: A\ntemplate: info\nhero: {src: /static/img/a.png, colour: red}\n---\n"},
		"pages/a.md", "field colour not found in image")
	wantErr(t, map[string]string{"data/classes.yaml": strings.Replace(classesYAML, "team: hiders}", "team: hiders, hp: 3}", 1)},
		"data/classes.yaml", "field hp not found")
	wantErr(t, map[string]string{"data/home.yaml": homeYAML + "hero: {title: x}\n"}, "data/home.yaml", "field title not found")
}

func TestMissingTitle(t *testing.T) {
	wantErr(t, map[string]string{"pages/a.md": "---\ntemplate: info\n---\nBody\n"}, "pages/a.md: title: required")
	wantErr(t, map[string]string{"posts/2026-01-02-a.md": "---\nsummary: x\n---\n"}, "posts/2026-01-02-a.md: title: required")
	wantErr(t, map[string]string{"pages/a.md": "---\ntitle: A\n---\n"}, "pages/a.md: template: required")
	wantErr(t, map[string]string{"data/site.yaml": "studio_url: x\n"}, "data/site.yaml: name: required")
}

func TestSlugAndDateFromFileName(t *testing.T) {
	b := mustLoad(t, map[string]string{
		"posts/2026-03-04-hello-world.md": "---\ntitle: Hello\n---\nHi\n",
		"posts/2026-05-06-later.md":       "---\ntitle: Later\ndate: 2026-07-08\n---\n",
	})
	if p := b.Posts[0]; p.Slug != "later" || !p.Date.Equal(time.Date(2026, 7, 8, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("first post = %s %s", p.Slug, p.Date)
	}
	if p := b.Posts[1]; p.Slug != "hello-world" || !p.Date.Equal(time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("second post = %s %s", p.Slug, p.Date)
	}
	wantErr(t, map[string]string{"posts/hello.md": "---\ntitle: Hello\n---\n"}, "posts/hello.md", "YYYY-MM-DD-slug.md")
	wantErr(t, map[string]string{"pages/classes.md": "---\ntitle: A\ntemplate: info\n---\n"}, "/classes is a route")
}

func TestImagesAndSettings(t *testing.T) {
	wantErr(t, map[string]string{"pages/a.md": "---\ntitle: A\ntemplate: info\nhero: nope\n---\n"}, `no image named "nope"`)
	wantErr(t, map[string]string{"pages/a.md": "---\ntitle: A\ntemplate: info\nhero: {src: /static/img/a.png, srcset: /static/img/gone.png 9w, alt: x}\n---\n"},
		"hero.srcset", "/static/img/gone.png: no such file")
	wantErr(t, map[string]string{"pages/a.md": "---\ntitle: A\ntemplate: info\n---\nSee {{hns_url}}\n"}, "unknown setting {{hns_url}}")

	b, err := Load(Source{
		Files:  tree(map[string]string{"pages/a.md": "---\ntitle: A\ntemplate: info\nlinks: [{label: CC, url: '{{studio_url}}'}]\n---\n"}),
		Static: static(t),
		Getenv: func(k string) string { return map[string]string{"CHAOSCORE_URL": "https://cc.live"}[k] },
	})
	if err != nil {
		t.Fatal(err)
	}
	if b.Site.StudioURL != "https://cc.live" || b.Pages[0].Links[0].URL != "https://cc.live" {
		t.Errorf("CHAOSCORE_URL not applied: %q / %q", b.Site.StudioURL, b.Pages[0].Links[0].URL)
	}
}

func TestClassesAndArenas(t *testing.T) {
	wantErr(t, map[string]string{"data/classes.yaml": strings.Replace(classesYAML, "team: seekers", "team: hunters", 1)},
		"data/classes.yaml: classes[1].team", `"hunters" is not hiders or seekers`)
	wantErr(t, map[string]string{"data/classes.yaml": classesYAML + "  - {id: c, name: C, team: hiders}\n"},
		"classes[2].id", "/static/img/cast/c.webp: no such file")
	wantErr(t, map[string]string{"data/classes.yaml": strings.Replace(classesYAML, "default: a", "default: z", 1)},
		"data/classes.yaml: default", `"z" is not the id of a class`)
	wantErr(t, map[string]string{"data/arenas.yaml": strings.Replace(arenasYAML, "kind: District}", "kind: District, screenshot: true}", 1)},
		"arenas[1].screenshot", "/static/img/maps/y-640.webp: no such file")
}

func buildRepo(t *testing.T, b *Bundle, drafts bool) *Repo {
	t.Helper()
	path := filepath.Join(t.TempDir(), "content.db")
	if err := Build(path, b); err != nil {
		t.Fatal(err)
	}
	r, err := OpenRepo(path, drafts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Close() })
	return r
}

func TestDraftFiltering(t *testing.T) {
	b := mustLoad(t, map[string]string{
		"pages/live.md":            "---\ntitle: Live\ntemplate: info\nnav: true\nnav_order: 60\n---\n",
		"pages/wip.md":             "---\ntitle: WIP\ntemplate: info\nnav: true\nnav_order: 50\ndraft: true\n---\n",
		"posts/2026-01-01-old.md":  "---\ntitle: Old\ntags: [Devlog]\n---\n",
		"posts/2026-02-01-next.md": "---\ntitle: Next\ntags: [Devlog]\ndraft: true\n---\n",
	})
	for _, drafts := range []bool{false, true} {
		r := buildRepo(t, b, drafts)
		posts, err := r.Posts()
		if err != nil {
			t.Fatal(err)
		}
		tagged, _ := r.PostsTagged("Devlog")
		_, wipOK, _ := r.Page("wip")
		_, nextOK, _ := r.Post("next")
		site, _ := r.Chrome()
		var labels []string
		for _, n := range site.Nav {
			labels = append(labels, n.Label)
		}
		want, wantNav := 1, "News,Live,Status"
		if drafts {
			want, wantNav = 2, "News,WIP,Live,Status"
		}
		if len(posts) != want || len(tagged) != want || wipOK != drafts || nextOK != drafts || strings.Join(labels, ",") != wantNav {
			t.Errorf("drafts=%v: posts %d tagged %d wip %v next %v nav %v", drafts, len(posts), len(tagged), wipOK, nextOK, labels)
		}
	}
}

func TestRepoClassesArenas(t *testing.T) {
	r := buildRepo(t, mustLoad(t, nil), false)
	classes, _ := r.Classes()
	arenas, _ := r.Arenas()
	c, ok, _ := r.Class("b")
	_, missing, _ := r.Arena("nope")
	dc, da, err := r.Defaults()
	if err != nil {
		t.Fatal(err)
	}
	if len(classes) != 2 || classes[0].ID != "a" || len(arenas) != 2 || arenas[1].ID != "y" ||
		!ok || c.Team != Seekers || missing || dc != "a" || da != "x" {
		t.Errorf("classes %v arenas %v class %+v defaults %s %s", classes, arenas, c, dc, da)
	}
	h, _ := r.Home()
	if h.Meta.Title != "Home" || h.Trailer.Video.Src != "/static/clips/a.mp4" {
		t.Errorf("home = %+v", h)
	}
}

func TestSkeletonsLoad(t *testing.T) {
	if got := Slugify("Whopper's Laundromat: 2.0!"); got != "whoppers-laundromat-2-0" {
		t.Errorf("Slugify = %q", got)
	}
	files := map[string]string{"posts/2026-01-01-a-post.md": string(PostSkeleton("A post: with colon"))}
	for _, tpl := range Templates {
		files["pages/new-"+string(tpl)+".md"] = string(PageSkeleton("New "+string(tpl), tpl))
	}
	b := mustLoad(t, files)
	for _, p := range b.Pages {
		if !p.Draft {
			t.Errorf("%s skeleton is not a draft", p.Slug)
		}
	}
	if b.Posts[0].Title != "A post: with colon" || !b.Posts[0].Draft {
		t.Errorf("post skeleton = %+v", b.Posts[0])
	}
}

// TestSiteContent loads the real content/ tree, so `go test` catches broken content too.
func TestSiteContent(t *testing.T) {
	b, err := Load(Source{Files: os.DirFS("../../content"), Static: os.DirFS("../../static")})
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Classes) != 12 || len(b.Arenas) != 20 || len(b.Posts) == 0 {
		t.Fatalf("content tree: %s", b.Summary())
	}
	for _, p := range b.Posts {
		if strings.HasPrefix(p.Title, "Placeholder") && !p.Placeholder {
			t.Errorf("%s: placeholder post not flagged placeholder: true", p.Slug)
		}
	}
}

func TestPublicNames(t *testing.T) {
	for _, sep := range []string{"", " ", "-", "_", "."} {
		_, err := load(t, map[string]string{
			"data/site.yaml":           siteYAML + "description: GHOUL" + sep + "slayer and friends\n",
			"posts/2026-01-01-test.md": "---\ntitle: Test\ndraft: true\n---\n**Alex" + sep + "MAX**’s map\n",
		})
		for _, want := range []string{"data/site.yaml: line", "use Al Dente", "posts/2026-01-01-test.md: line 5: use Lexi Mayfield"} {
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("separator %q: expected %q in %v", sep, want, err)
			}
		}
	}
	if _, err := load(t, map[string]string{
		"posts/2026-01-01-test.md": "---\ntitle: Al Dente\n---\nLexi Mayfield and Alex Maxwell",
	}); err != nil {
		t.Fatal(err)
	}
}

// Include text shipped outside the content loader, such as captions, templates
// and the scripts that generate site data.
func TestPublicSourceNames(t *testing.T) {
	root := os.DirFS("../..")
	var l loader
	err := fs.WalkDir(root, ".", func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if file != "." && (strings.HasPrefix(d.Name(), ".") || d.Name() == "vendor" || d.Name() == "node_modules") {
				return fs.SkipDir
			}
			return nil
		}
		var data []byte
		switch filepath.Ext(file) {
		case ".md", ".yaml", ".yml", ".json", ".csv", ".toml", ".xml", ".html", ".templ", ".go", ".css", ".js", ".svg", ".vtt", ".srt", ".txt", ".py":
			data, err = fs.ReadFile(root, file)
			if err != nil {
				return err
			}
		}
		l.checkNames(file, data)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, err := range l.errs {
		t.Error(err)
	}
}
