// views/helpers.go
// System: hns-site
// Small formatting helpers for the templ views: numbers, meter widths, image paths, dates, links.
package views

import (
	"fmt"
	"strconv"
	"time"

	"github.com/a-h/templ"

	"hns-site/internal/assets"
	"hns-site/internal/content"
)

// Meter scales: the highest value any class has, so the strongest class fills its bar.
const (
	maxHealth = 300
	maxArmor  = 300
	maxSpeed  = 150
)

func itoa(n int) string { return strconv.Itoa(n) }

// meter returns an inline width for a stat bar.
func meter(value, max int) templ.SafeCSS {
	return templ.SafeCSS(fmt.Sprintf("width:%d%%", value*100/max))
}

// faceClass picks the row of static/img/faces.webp for a class.
func faceClass(c content.Class) string { return "face face--" + strconv.Itoa(c.Row) }

// classesOf returns one team's classes, in roster order.
func classesOf(classes []content.Class, t content.Team) []content.Class {
	var out []content.Class
	for _, c := range classes {
		if c.Team == t {
			out = append(out, c)
		}
	}
	return out
}

func teamLabel(t content.Team) string {
	if t == content.Hiders {
		return "Hider"
	}
	return "Seeker"
}

func classHref(c content.Class) templ.SafeURL {
	return templ.URL("/classes/" + c.ID + "#cast")
}

func arenaHref(a content.Arena) templ.SafeURL {
	return templ.URL("/arenas/" + a.ID + "#arenas")
}

// arenaImg is the versioned URL of an arena's screenshot at the given width.
func arenaImg(a content.Arena, width int) string {
	return assets.URL(fmt.Sprintf("/static/img/maps/%s-%d.webp", a.ID, width))
}

func arenaSrcset(a content.Arena) string {
	return fmt.Sprintf("%s 640w, %s 1280w", arenaImg(a, 640), arenaImg(a, 1280))
}

// or returns a unless it is empty, then b.
func or(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func postHref(p content.Post) templ.SafeURL { return templ.URL("/news/" + p.Slug) }

func isoDate(t time.Time) string { return t.Format("2006-01-02") }

func longDate(t time.Time) string { return t.Format("2 January 2006") }
