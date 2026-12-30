// internal/content/types.go
// System: hns-site
// Content types the views render. Loaded from content/ (Markdown + YAML) through the content database.
package content

import "time"

// Team is "hiders" or "seekers".
type Team string

// The two sides of a round.
const (
	Hiders  Team = "hiders"
	Seekers Team = "seekers"
)

// Link is a labelled URL: buttons, nav entries and follow links.
type Link struct {
	Label string `yaml:"label" json:"label"`
	URL   string `yaml:"url" json:"url"`
}

// Image is a picture under /static/ or /media/, with its intrinsic size so
// pages reserve space before it loads (the loader reads the size from the file
// when the content leaves it out). Srcset and Sizes are optional. In content
// files an image is written out, named by its key in data/images.yaml, or
// `use: name` plus the fields to change.
type Image struct {
	Src     string `yaml:"src" json:"src"`
	Srcset  string `yaml:"srcset" json:"srcset,omitempty"`
	Sizes   string `yaml:"sizes" json:"sizes,omitempty"`
	Width   int    `yaml:"width" json:"width"`
	Height  int    `yaml:"height" json:"height"`
	Alt     string `yaml:"alt" json:"alt"`
	Caption string `yaml:"caption" json:"caption,omitempty"`

	ref string // name in data/images.yaml, resolved by the loader
}

// IsZero reports an unset image (no Src).
func (i Image) IsZero() bool { return i.Src == "" }

// Video is a clip with a poster frame. Loop clips are muted and play only while on screen.
type Video struct {
	Src     string `yaml:"src" json:"src"`
	Poster  string `yaml:"poster" json:"poster"`
	Width   int    `yaml:"width" json:"width"`
	Height  int    `yaml:"height" json:"height"`
	Label   string `yaml:"label" json:"label"` // accessible description of what happens in the clip
	Caption string `yaml:"caption" json:"caption"`
	Loop    bool   `yaml:"loop" json:"loop"`
}

// NavItem is one entry of the top bar. Highlight draws it as the hazard-yellow chip.
type NavItem struct {
	Label     string `yaml:"label" json:"label"`
	URL       string `yaml:"url" json:"url"`
	Highlight bool   `yaml:"highlight" json:"highlight"`
	Order     int    `yaml:"order" json:"order"` // position among fixed entries and nav pages
}

// Meta is one page's head: title, description and social image.
type Meta struct {
	Title       string `yaml:"title" json:"title"`
	Description string `yaml:"description" json:"description"`
	Image       string `yaml:"image" json:"image"`
}

// SectionHead is the kicker, heading and lead paragraph that open a section.
type SectionHead struct {
	Kicker string `yaml:"kicker" json:"kicker"`
	Title  string `yaml:"title" json:"title"`
	Lede   string `yaml:"lede" json:"lede"`
}

// NotFound is the text of the 404 page.
type NotFound struct {
	Title   string `yaml:"title" json:"title"`     // in the browser tab
	Kicker  string `yaml:"kicker" json:"kicker"`   // e.g. "404 · Nobody here"
	Heading string `yaml:"heading" json:"heading"` // the h1
	Text    string `yaml:"text" json:"text"`
	Button  string `yaml:"button" json:"button"`
}

// Site is the chrome every page shares (content/data/site.yaml). Nav is the
// fixed entries as written; Repo.Chrome adds the nav pages.
type Site struct {
	Name              string      `yaml:"name" json:"name"`
	Description       string      `yaml:"description" json:"description"`
	OGImage           string      `yaml:"og_image" json:"og_image"`
	StudioURL         string      `yaml:"studio_url" json:"studio_url"`         // {{studio_url}}; CHAOSCORE_URL overrides
	ModSourceURL      string      `yaml:"mod_source_url" json:"mod_source_url"` // {{mod_source_url}}
	Nav               []NavItem   `yaml:"nav" json:"nav"`
	FooterStudio      string      `yaml:"footer_studio" json:"footer_studio"` // HTML, the studio link's text
	FooterNotes       []string    `yaml:"footer_notes" json:"footer_notes"`   // HTML paragraphs
	News              SectionHead `yaml:"news" json:"news"`                   // head of /news
	NotFound          NotFound    `yaml:"not_found" json:"not_found"`
	PlaceholderNotice string      `yaml:"placeholder_notice" json:"placeholder_notice"` // HTML, on placeholder posts
}

// Stat is one panel of the hero's status bar.
type Stat struct {
	Value string `yaml:"value" json:"value"`
	Label string `yaml:"label" json:"label"`
}

// Hero is the key art, the two-line title and the calls to action (the first is the primary button).
type Hero struct {
	Art        Image    `yaml:"art" json:"art"`
	TitleIce   string   `yaml:"title_ice" json:"title_ice"`     // hiders' line, in the ice gradient
	TitleEmber string   `yaml:"title_ember" json:"title_ember"` // seekers' line, in the kiln gradient
	Lede       string   `yaml:"lede" json:"lede"`
	Hint       string   `yaml:"hint" json:"hint"` // shown on pointer devices: the art is a flashlight search
	Links      []Link   `yaml:"links" json:"links"`
	Stats      []Stat   `yaml:"stats" json:"stats"`
	Modes      []string `yaml:"modes" json:"modes"` // the status bar's right-hand panel
}

// Trailer is the preview video section.
type Trailer struct {
	Head  SectionHead `yaml:"head" json:"head"`
	Video Video       `yaml:"video" json:"video"`
}

// Step is one phase of the round loop.
type Step struct {
	Number string `yaml:"number" json:"number"`
	Title  string `yaml:"title" json:"title"`
	Text   string `yaml:"text" json:"text"`
	Clock  string `yaml:"clock" json:"clock"`
}

// Point is a bold lead-in followed by text.
type Point struct {
	Lead string `yaml:"lead" json:"lead"`
	Text string `yaml:"text" json:"text"`
}

// TeamCard explains one side's kit.
type TeamCard struct {
	Team   Team    `yaml:"team" json:"team"`
	Tag    string  `yaml:"tag" json:"tag"`
	Title  string  `yaml:"title" json:"title"`
	Icon   Image   `yaml:"icon" json:"icon"` // pixel art from the HUD atlas
	Points []Point `yaml:"points" json:"points"`
	Shot   Image   `yaml:"shot" json:"shot"`
}

// Play is the "how it plays" section.
type Play struct {
	Head  SectionHead `yaml:"head" json:"head"`
	Steps []Step      `yaml:"steps" json:"steps"`
	Teams []TeamCard  `yaml:"teams" json:"teams"`
	Note  string      `yaml:"note" json:"note"`
}

// Clip is a looping clip with a captioned lead-in.
type Clip struct {
	Video Video  `yaml:"video" json:"video"`
	Lead  string `yaml:"lead" json:"lead"`
	Text  string `yaml:"text" json:"text"`
}

// Tile is a headline number with a short explanation.
type Tile struct {
	Value string `yaml:"value" json:"value"`
	Unit  string `yaml:"unit" json:"unit"`
	Title string `yaml:"title" json:"title"`
	Text  string `yaml:"text" json:"text"`
}

// Card is a picture with a kicker, heading, text and an optional link.
type Card struct {
	Kicker string `yaml:"kicker" json:"kicker"`
	Title  string `yaml:"title" json:"title"`
	Text   string `yaml:"text" json:"text"`
	Image  Image  `yaml:"image" json:"image"`
	Link   Link   `yaml:"link" json:"link"`
}

// Moves is the movement and features section.
type Moves struct {
	Head  SectionHead `yaml:"head" json:"head"`
	Clips []Clip      `yaml:"clips" json:"clips"`
	Tiles []Tile      `yaml:"tiles" json:"tiles"`
	Cards []Card      `yaml:"cards" json:"cards"`
}

// Era is one stop on the history timeline. Accent is "", "peak" or "now".
type Era struct {
	When   string `yaml:"when" json:"when"`
	Title  string `yaml:"title" json:"title"`
	Text   string `yaml:"text" json:"text"`
	Accent string `yaml:"accent" json:"accent"`
}

// History is the timeline section.
type History struct {
	Head SectionHead `yaml:"head" json:"head"`
	Eras []Era       `yaml:"eras" json:"eras"`
	Link Link        `yaml:"link" json:"link"`
	Shot Image       `yaml:"shot" json:"shot"`
}

// Follow is a link panel in the status section.
type Follow struct {
	Title string `yaml:"title" json:"title"`
	Text  string `yaml:"text" json:"text"`
	URL   string `yaml:"url" json:"url"`
	Icon  Image  `yaml:"icon" json:"icon"`
}

// StatusSection closes the page: development status and where to follow.
type StatusSection struct {
	Head    SectionHead `yaml:"head" json:"head"`
	Follows []Follow    `yaml:"follows" json:"follows"`
}

// HomePage is everything the home page shows apart from the class and arena data
// (content/data/home.yaml).
type HomePage struct {
	Meta    Meta          `yaml:"meta" json:"meta"`
	Hero    Hero          `yaml:"hero" json:"hero"`
	Trailer Trailer       `yaml:"trailer" json:"trailer"`
	Play    Play          `yaml:"play" json:"play"`
	Cast    SectionHead   `yaml:"cast" json:"cast"`
	Arenas  SectionHead   `yaml:"arenas" json:"arenas"`
	Moves   Moves         `yaml:"moves" json:"moves"`
	History History       `yaml:"history" json:"history"`
	Status  StatusSection `yaml:"status" json:"status"`
}

// Ability is one line of a class's field guide.
type Ability struct {
	Key  string `yaml:"key" json:"key"` // default binding, as on the class-selection screen
	Name string `yaml:"name" json:"name"`
	Text string `yaml:"text" json:"text"`
}

// Class is one of the playable classes (content/data/classes.yaml).
type Class struct {
	ID        string    `yaml:"id" json:"id"`
	Name      string    `yaml:"name" json:"name"`
	Team      Team      `yaml:"team" json:"team"`
	Row       int       `yaml:"row" json:"row"` // row in static/img/faces.webp
	Role      string    `yaml:"role" json:"role"`
	Job       string    `yaml:"job" json:"job"`
	Play      string    `yaml:"play" json:"play"`       // the decision the class makes
	Counter   string    `yaml:"counter" json:"counter"` // how the other team answers it
	Health    int       `yaml:"health" json:"health"`
	Armor     int       `yaml:"armor" json:"armor"`
	Speed     int       `yaml:"speed" json:"speed"` // percent of base running speed
	Equipment []string  `yaml:"equipment" json:"equipment"`
	Abilities []Ability `yaml:"abilities" json:"abilities"`
	ModName   string    `yaml:"mod_name" json:"mod_name"` // name in the original Doom mod, when it differed
}

// Shot is an extra view of an arena: an image and its caption.
type Shot struct {
	Src     string `yaml:"src" json:"src"`
	Caption string `yaml:"caption" json:"caption"`
}

// Arena is one of the built-in maps (content/data/arenas.yaml).
type Arena struct {
	ID      string   `yaml:"id" json:"id"` // also the screenshot name under static/img/maps/
	Name    string   `yaml:"name" json:"name"`
	Flag    string   `yaml:"flag" json:"flag"` // hns-play launch flag
	Kind    string   `yaml:"kind" json:"kind"` // "City" or "District"
	Tagline string   `yaml:"tagline" json:"tagline"`
	Routes  []string `yaml:"routes" json:"routes"`
	Extras  []Shot   `yaml:"extras" json:"extras"`
	HasShot bool     `yaml:"screenshot" json:"screenshot"` // static/img/maps/{id}-640.webp and -1280.webp exist
}

// PageTemplate picks the layout a page renders with.
type PageTemplate string

// The page layouts in views/page.templ.
const (
	TemplateGame    PageTemplate = "game"    // hero art, title, body, gallery and link buttons
	TemplateArticle PageTemplate = "article" // long-form reading column
	TemplateInfo    PageTemplate = "info"    // short plain page
	TemplateGallery PageTemplate = "gallery" // image grid
)

// Templates lists the valid page templates.
var Templates = []PageTemplate{TemplateGame, TemplateArticle, TemplateInfo, TemplateGallery}

// Page is a page at /{slug}, from content/pages/{slug}.md. BodyHTML is the
// rendered Markdown body (trusted: the author is the site owner), shown inside
// the scoped .prose styles.
type Page struct {
	Slug      string       `json:"slug"`
	Title     string       `json:"title"`
	Template  PageTemplate `json:"template"`
	Summary   string       `json:"summary"`
	Hero      Image        `json:"hero"`
	BodyHTML  string       `json:"-"`
	Gallery   []Image      `json:"gallery"`
	Links     []Link       `json:"links"`
	ShowInNav bool         `json:"nav"`
	NavOrder  int          `json:"nav_order"`
	NavTitle  string       `json:"nav_title"` // optional shorter nav label
	Draft     bool         `json:"draft"`
}

// NavLabel is the page's label in the top bar.
func (p Page) NavLabel() string {
	if p.NavTitle != "" {
		return p.NavTitle
	}
	return p.Title
}

// Post is a news or devlog entry at /news/{slug}, from
// content/posts/YYYY-MM-DD-{slug}.md. Placeholder marks sample content on the page.
type Post struct {
	Slug        string    `json:"slug"`
	Title       string    `json:"title"`
	Date        time.Time `json:"date"`
	Summary     string    `json:"summary"`
	Cover       Image     `json:"cover"`
	Tags        []string  `json:"tags"`
	BodyHTML    string    `json:"-"`
	Draft       bool      `json:"draft"`
	Placeholder bool      `json:"placeholder"`
}
