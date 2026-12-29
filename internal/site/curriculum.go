package site

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// The curriculum graph lives in data/curriculum.json so that the hub, the
// roadmap generator and any bot read ONE file instead of three prose documents
// that drift apart. The 4-year sequence is the `year` field on each track, not
// a second table that has to be kept in agreement with the first.
type currYear struct {
	Year    int      `json:"year"`
	Role    string   `json:"role"`
	Commit  string   `json:"commit"`
	Output  string   `json:"output"`
	Courses []string `json:"courses"`
}

type currTrack struct {
	ID        string   `json:"id"`
	Code      string   `json:"code"`
	Title     string   `json:"title"`
	Category  string   `json:"category"`
	Band      string   `json:"band"`
	Status    string   `json:"status"`
	Year      int      `json:"year"`
	Semesters []string `json:"semesters"`
	Prereqs   []string `json:"prereqs"`
	Feeds     []string `json:"feeds"`
	Circle    string   `json:"circle"`
	Output    string   `json:"output"`
}

type currRung struct {
	Rung int    `json:"rung"`
	Name string `json:"name"`
	Fa   string `json:"fa"`
	Earn string `json:"earn"`
	Duty string `json:"duty"`
}

type curriculum struct {
	Version string      `json:"version"`
	Updated string      `json:"updated"`
	Years   []currYear  `json:"years"`
	Rungs   []currRung  `json:"rungs"`
	Tracks  []currTrack `json:"tracks"`
}

func loadCurriculum(root string) (*curriculum, error) {
	raw, err := os.ReadFile(filepath.Join(root, "data", "curriculum.json"))
	if err != nil {
		return nil, err
	}
	var c curriculum
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("data/curriculum.json: %w", err)
	}
	if len(c.Tracks) == 0 {
		return nil, fmt.Errorf("data/curriculum.json: no tracks")
	}
	return &c, nil
}

func statusFa(status string) string {
	switch status {
	case "repo":
		return "مسیر فعال"
	case "proposal":
		return "طرح آموزشی"
	default:
		return status
	}
}

// apiBase is the deployed sace-api worker. The calendar it serves is the single
// source of the association's dates: the hub, the roadmaps and the chat bot all
// read that one feed, so a corrected deadline cannot be right on one page and
// wrong in another. Moving the deployment means changing this line and nothing
// else — the URL appears in exactly one place.
const apiBase = "https://sace-api.shahino3ozone1353.workers.dev"

// planPage renders the graph as a four-year sequence plus the two relations
// that make it a graph rather than a list: what a track needs (prereqs) and
// what it unlocks (feeds).
func planPage(c *curriculum, base string) string {
	bySlug := make(map[string]Path, len(Paths))
	for _, p := range Paths {
		bySlug[p.Slug] = p
	}
	title := make(map[string]string, len(c.Tracks))
	for _, t := range c.Tracks {
		title[t.ID] = t.Title
	}

	var b strings.Builder
	catalogNodes := 0
	for _, t := range c.Tracks {
		if _, ok := bySlug[t.ID]; ok {
			catalogNodes++
		}
	}
	b.WriteString(`<section class="page-hero"><p class="eyebrow">گراف برنامه درسی</p><h1>چهار سال،<br><em>چهار خروجی.</em></h1><p class="hero-lead">`)
	b.WriteString(faNum(len(c.Tracks)) + ` گره در یک گراف: ` + faNum(catalogNodes) + ` مسیر کاتالوگ`)
	if extra := len(c.Tracks) - catalogNodes; extra > 0 {
		b.WriteString(` و ` + faNum(extra) + ` گره پایه`)
	}
	b.WriteString(`. هر گره می‌گوید پیش‌نیازش چیست، چه چیزی را باز می‌کند و در کدام سال جا می‌گیرد. `)
	b.WriteString(`هدف این نیست که کسی همه را تمام کند؛ هدف این است که بدانی سال بعد چه چیزی روی چه چیزی سوار می‌شود.</p>`)
	b.WriteString(`<p><a class="button ghost" href="` + base + `/roadmap/">نقشه اصلی و مسیرهای فرعی</a></p></section>`)

	// The dates are not repeated here as text: a date typed into a page goes stale
	// the first time it is corrected. The feed is subscribed to once and updates
	// itself, which is the only version that stays true for four years.
	b.WriteString(`<section class="section"><div class="section-head"><h2>تقویم زنده</h2><span class="muted">یک منبع برای همه</span></div>`)
	b.WriteString(`<p class="section-note">مهلت ساخت، جلسه‌های حلقه و انتشار نهایی از یک خوراک خوانده می‌شوند. یک بار مشترک شو؛ هر تغییری خودش در تقویمت به‌روز می‌شود.</p>`)
	b.WriteString(`<p><a class="button primary" href="` + apiBase + `/v1/calendar.ics">افزودن به تقویم (ICS)</a>`)
	b.WriteString(`<a class="button ghost" href="` + apiBase + `/v1/plan">برنامه به شکل داده (JSON)</a></p></section>`)

	for _, y := range c.Years {
		count := 0
		var grid strings.Builder
		for _, t := range c.Tracks {
			if t.Year != y.Year {
				continue
			}
			count++
			grid.WriteString(trackCard(t, bySlug, title, base))
		}
		if count == 0 {
			continue
		}
		b.WriteString(`<section class="section"><div class="section-head"><h2>سال ` + faNum(y.Year) + ` · ` + esc(y.Role) + `</h2>`)
		b.WriteString(`<span class="muted">` + faNum(count) + ` گره</span></div>`)
		b.WriteString(`<p class="section-note">تعهد: ` + esc(y.Commit) + `</p>`)
		b.WriteString(`<p class="section-note">خروجی پایان سال: <b>` + esc(y.Output) + `</b></p>`)
		if len(y.Courses) > 0 {
			b.WriteString(`<p class="section-note">درس‌های پشتیبان: ` + esc(strings.Join(y.Courses, " · ")) + `</p>`)
		}
		b.WriteString(`<div class="path-grid">` + grid.String() + `</div></section>`)
	}

	// The relation layer: a newcomer's real question is "if I finish this, what
	// opens up?". Sorted so the most-load-bearing tracks come first.
	ranked := make([]currTrack, len(c.Tracks))
	copy(ranked, c.Tracks)
	sort.SliceStable(ranked, func(i, j int) bool { return len(ranked[i].Feeds) > len(ranked[j].Feeds) })
	var unlocks strings.Builder
	shown := 0
	for _, t := range ranked {
		if len(t.Feeds) == 0 || shown >= 6 {
			continue
		}
		shown++
		var names []string
		for _, f := range t.Feeds {
			if n, ok := title[f]; ok {
				names = append(names, n)
			}
		}
		unlocks.WriteString(`<article><b>` + esc(t.Title) + `</b><p>` + faNum(len(t.Feeds)) + ` مسیر را باز می‌کند: ` + esc(strings.Join(names, " · ")) + `</p></article>`)
	}
	if unlocks.Len() > 0 {
		b.WriteString(`<section class="section loop-section"><div class="section-head"><h2>چه چیزی چه چیزی را باز می‌کند</h2></div>`)
		b.WriteString(`<p class="section-note">اگر وقت کم داری از این‌ها شروع کن؛ بیشترین مسیر را باز می‌کنند.</p>`)
		b.WriteString(`<div class="loop">` + unlocks.String() + `</div></section>`)
	}

	if len(c.Rungs) > 0 {
		b.WriteString(`<section class="section"><div class="section-head"><h2>نردبان نقش‌ها</h2></div>`)
		b.WriteString(`<p class="section-note">نقش از کار بیرون می‌آید، نه از انتصاب. هر پله یک شرط قابل بررسی دارد.</p><ul class="community-list">`)
		for _, r := range c.Rungs {
			b.WriteString(`<li><b>` + esc(r.Fa) + `</b><span>شرط: ` + esc(r.Earn) + `</span><span>` + esc(r.Duty) + `</span></li>`)
		}
		b.WriteString(`</ul></section>`)
	}

	b.WriteString(`<section class="band"><div class="band-inner"><h2>این گراف جای فهرست را می‌گیرد، نه جای تو را.</h2>`)
	b.WriteString(`<p>ترتیب پیشنهادی است. اگر پیش‌نیازی را از جای دیگر آورده‌ای، از همان‌جا وارد شو. تنها چیزی که جابه‌جا نمی‌شود، خروجی هر سال است.</p>`)
	b.WriteString(`<a class="button primary" href="` + base + `/programs/">کاتالوگ کامل مسیرها</a></div></section>`)
	return b.String()
}

func bandLabel(value string) string {
	for _, opt := range bandOrder {
		if opt.Value == value {
			return opt.Label
		}
	}
	if value == "all" {
		return "همه سطوح"
	}
	return value
}

func trackNames(ids []string, title map[string]string) string {
	if len(ids) == 0 {
		return ""
	}
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		if n, ok := title[id]; ok && n != "" {
			names = append(names, n)
		} else {
			names = append(names, id)
		}
	}
	return strings.Join(names, " · ")
}

func trackCard(t currTrack, bySlug map[string]Path, title map[string]string, base string) string {
	bandFa := bandLabel(t.Band)
	prereq := `بدون پیش‌نیاز`
	if n := trackNames(t.Prereqs, title); n != "" {
		prereq = n
	}
	feeds := trackNames(t.Feeds, title)
	if feeds == "" {
		feeds = "—"
	}
	inner := `<div class="card-top"><span class="code">` + esc(t.Code) + `</span><span class="status">` + esc(statusFa(t.Status)) + `</span></div>` +
		`<h3>` + esc(t.Title) + `</h3>` +
		`<p class="muted">` + esc(t.Output) + `</p>` +
		`<p class="card-rel"><span>پیش‌نیاز</span> ` + esc(prereq) + `</p>` +
		`<p class="card-rel"><span>باز می‌کند</span> ` + esc(feeds) + `</p>` +
		`<div class="card-bottom">` +
		func() string {
			if bandFa == "" {
				return ""
			}
			return `<span class="band">` + esc(bandFa) + `</span>`
		}() +
		`<span class="code">` + esc(t.Code) + `</span><span class="arrow" aria-hidden="true">←</span></div>`

	p, ok := bySlug[t.ID]
	if ok {
		target := href(base, p.Href)
		if p.External {
			return `<a class="path-card track-card" href="` + esc(target) + `" target="_blank" rel="noopener noreferrer">` + inner + `</a>`
		}
		return `<a class="path-card track-card" href="` + esc(target) + `">` + inner + `</a>`
	}
	return `<article class="path-card track-card">` + inner + `</article>`
}
