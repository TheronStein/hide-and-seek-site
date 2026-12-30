// internal/content/new.go
// System: hns-site
// Skeleton files for `new post` and `new page`: slug from the title, frontmatter ready to fill in.
package content

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Slugify turns a title into a URL slug: lower-case ASCII letters and digits
// joined by single hyphens. Other characters are dropped.
func Slugify(title string) string {
	var b strings.Builder
	hyphen := false
	for _, r := range strings.ToLower(title) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			if hyphen && b.Len() > 0 {
				b.WriteByte('-')
			}
			hyphen = false
			b.WriteRune(r)
		case r == '\'' || r == '’':
			// "Whopper's" -> "whoppers"
		default:
			hyphen = true
		}
	}
	return b.String()
}

// yamlString writes s as a YAML scalar, quoted when it needs to be.
func yamlString(s string) string {
	out, err := yaml.Marshal(s)
	if err != nil {
		return fmt.Sprintf("%q", s)
	}
	return strings.TrimSuffix(string(out), "\n")
}

// PostSkeleton is a new post file. It starts as a draft.
func PostSkeleton(title string) []byte {
	return []byte(`---
title: ` + yamlString(title) + `
summary: ""
# cover: shot-forms             # a name from data/images.yaml, or:
# cover:
#   src: /media/my-picture.webp
#   alt: What the picture shows.
tags: []
draft: true                    # remove (or set false) to publish
---

Write the post here, in Markdown.
`)
}

// PageSkeleton is a new page file for the given template. It starts as a draft.
func PageSkeleton(title string, template PageTemplate) []byte {
	return []byte(`---
title: ` + yamlString(title) + `
template: ` + string(template) + `
summary: ""
# hero: shot-workshop-3d        # a name from data/images.yaml, or src/alt/caption
# gallery: [map-ashford, map-redlight]
# links:
#   - label: See the arenas
#     url: /#arenas
nav: false                     # true: list in the top bar, ordered by nav_order
draft: true                    # remove (or set false) to publish
---

Write the page here, in Markdown.
`)
}

// writeNew creates path with data and fails if it already exists.
func writeNew(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%s already exists", path)
		}
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// NewPost writes content/posts/YYYY-MM-DD-{slug}.md under dir for today.
func NewPost(dir, title string, today time.Time) (string, error) {
	slug := Slugify(title)
	if slug == "" {
		return "", fmt.Errorf("title %q gives an empty slug", title)
	}
	path := filepath.Join(dir, dirPosts, today.Format(dateLayout)+"-"+slug+".md")
	return path, writeNew(path, PostSkeleton(title))
}

// NewPage writes content/pages/{slug}.md under dir.
func NewPage(dir, title string, template PageTemplate) (string, error) {
	if !slices.Contains(Templates, template) {
		return "", fmt.Errorf("template %q is not one of %s", template, templateNames())
	}
	slug := Slugify(title)
	if slug == "" {
		return "", fmt.Errorf("title %q gives an empty slug", title)
	}
	if slices.Contains(ReservedSlugs, slug) {
		return "", fmt.Errorf("/%s is a route of the site itself; pick another title", slug)
	}
	path := filepath.Join(dir, dirPages, slug+".md")
	return path, writeNew(path, PageSkeleton(title, template))
}
