package site

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// These invariants lock the 2026-12-29 renderer rewrite: the catalog, the
// registries every card/filter/quiz reads from, the docs group table and the
// generated HTML must agree. They read the real repository root, so a new path
// or document that forgets a registry entry fails here instead of shipping a
// card with an empty data-cat or a missing quiz link.

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func TestCatalogRegistriesAreComplete(t *testing.T) {
	slugs := map[string]bool{}
	codes := map[string]bool{}
	for _, p := range Paths {
		if slugs[p.Slug] {
			t.Errorf("duplicate path slug %q", p.Slug)
		}
		slugs[p.Slug] = true
		codes[p.Code] = true

		cat, ok := catOf[p.Code]
		if !ok {
			t.Errorf("path %s (%s) has no catOf entry", p.Code, p.Slug)
			continue
		}
		if catLabel[cat] == "" {
			t.Errorf("catOf[%s] = %q has no catLabel", p.Code, cat)
		}
		found := false
		for _, c := range catOrder {
			if c == cat {
				found = true
			}
		}
		if !found {
			t.Errorf("catOf[%s] = %q is not in catOrder", p.Code, cat)
		}
		if _, ok := bandOf[p.Slug]; !ok {
			t.Errorf("path %s has no bandOf entry", p.Slug)
		} else if bk, _ := band(p); bk != "beginner" && bk != "mid" && bk != "advanced" && bk != "all-levels" {
			t.Errorf("path %s has unknown band %q", p.Slug, bk)
		}
		if _, ok := catFa[p.Category]; !ok {
			t.Errorf("category %q (%s) has no Persian label in catFa", p.Category, p.Slug)
		}
		if p.External && !strings.HasPrefix(p.Href, "https://") {
			t.Errorf("external path %s has non-https href %q", p.Slug, p.Href)
		}
	}
	for slug := range bandOf {
		if !slugs[slug] {
			t.Errorf("bandOf has %q, which is not a path slug", slug)
		}
	}
	for code := range catOf {
		if !codes[code] {
			t.Errorf("catOf has %q, which is not a path code", code)
		}
	}
}

func TestQuizPoolsReferenceRealPaths(t *testing.T) {
	data := buildQuizData("")
	for cat, pool := range data.Pools {
		if catLabel[cat] == "" {
			t.Errorf("quiz pool %q has no catLabel", cat)
		}
		if len(pool) == 0 {
			t.Errorf("quiz pool %q is empty after validation", cat)
		}
		for _, slug := range pool {
			if _, ok := data.Paths[slug]; !ok {
				t.Errorf("quiz pool %q references unknown slug %q", cat, slug)
			}
		}
	}
	for _, q := range data.Questions {
		for _, opt := range q.Options {
			if opt.Cat != "" && catLabel[opt.Cat] == "" {
				t.Errorf("question %s option %q votes for unknown field %q", q.ID, opt.Label, opt.Cat)
			}
			if opt.Band != "" && opt.Band != "beginner" && opt.Band != "mid" && opt.Band != "advanced" {
				t.Errorf("question %s option %q has unknown band %q", q.ID, opt.Label, opt.Band)
			}
		}
	}
	if len(data.Questions) != data.Total {
		t.Errorf("quiz total %d != %d questions", data.Total, len(data.Questions))
	}
	if _, err := json.Marshal(data); err != nil {
		t.Errorf("quiz data does not marshal: %v", err)
	}
}

func TestDocGroupsMatchFilesystem(t *testing.T) {
	root := repoRoot(t)
	if len(docGroups) != len(groups) {
		t.Fatalf("docGroups has %d entries but groups has %d", len(docGroups), len(groups))
	}
	for i, g := range docGroups {
		if g.Dir != groups[i] {
			t.Errorf("docGroups[%d] = %q but groups[%d] = %q", i, g.Dir, i, groups[i])
		}
		if strings.TrimSpace(g.Title) == "" || strings.TrimSpace(g.Note) == "" {
			t.Errorf("docGroups entry %q is missing a title or note", g.Dir)
		}
		entries, err := os.ReadDir(filepath.Join(root, g.Dir))
		if err != nil {
			t.Errorf("content group %s is missing: %v", g.Dir, err)
			continue
		}
		found := false
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("content group %s has no Markdown files", g.Dir)
		}
	}
}

func TestDocContentRendering(t *testing.T) {
	source := "# عنوان\n\nمتن با لینک [سند دیگر](other.md) و [بیرونی](https://example.com/a.md).\n\n- [ ] بند اول\n- [x] بند دوم\n\n## بخش یک\n\nمتن.\n\n### زیربخش\n\nمتن.\n\n## بخش دو\n\nمتن.\n"
	rendered, toc, words := docContent(source, "02-workshops", "sample", "/hub")
	body := string(rendered)
	if !strings.Contains(body, `href="/hub/docs/02-workshops/other/"`) {
		t.Errorf("relative .md link was not rewritten: %s", body)
	}
	if !strings.Contains(body, `href="https://example.com/a.md"`) {
		t.Errorf("external .md link was rewritten: %s", body)
	}
	if strings.Count(body, `aria-label="بند چک‌لیست"`) != 2 {
		t.Errorf("task-list checkboxes are not labelled: %s", body)
	}
	if !strings.Contains(body, `<h2 id="sec-1">`) || !strings.Contains(body, `<h3 id="sub-1-1">`) || !strings.Contains(body, `<h2 id="sec-2">`) {
		t.Errorf("heading ids are missing or wrong: %s", body)
	}
	if len(toc) != 3 || toc[0].Level != "2" || toc[1].Level != "3" {
		t.Errorf("unexpected TOC: %+v", toc)
	}
	if words == 0 || readingMinutes(words) < 1 {
		t.Errorf("word count = %d, reading minutes = %d", words, readingMinutes(words))
	}
	if got := string(docMarkdown("[x](missing/file.md)", "02-workshops", "sample", "")); strings.Contains(got, `href="/docs/missing`) {
		t.Errorf("link outside a known group must not be rewritten: %s", got)
	}
}

var (
	hrefRe  = regexp.MustCompile(`href="([^"]+)"`)
	titleRe = regexp.MustCompile(`<title>[^<]+</title>`)
)

// TestExportInvariants checks the generated site, not the source: unique
// titles, internal links that resolve to a written file, a TOC on long docs,
// and quiz JSON that parses. Skipped when the compiled JS asset is absent
// (CI runs `go test` before `npm run build:assets`).
func TestExportInvariants(t *testing.T) {
	root := repoRoot(t)
	if _, err := os.Stat(filepath.Join(root, "web", "static", "js", "app.js")); err != nil {
		t.Skip("web/static/js/app.js not built yet; run npm run build:assets then go test")
	}
	out := t.TempDir()
	if err := Export(root, out, "", "https://example.test/sace-hub"); err != nil {
		t.Fatalf("Export: %v", err)
	}

	var pages []string
	if err := filepath.WalkDir(out, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(path, ".html") {
			pages = append(pages, path)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if len(pages) < 90 {
		t.Fatalf("expected at least 90 HTML pages, got %d", len(pages))
	}

	titles := map[string]string{}
	for _, page := range pages {
		raw, err := os.ReadFile(page)
		if err != nil {
			t.Fatal(err)
		}
		text := string(raw)
		rel, _ := filepath.Rel(out, page)

		m := titleRe.FindString(text)
		if m == "" {
			t.Errorf("%s has no <title>", rel)
		} else if prev, dup := titles[m]; dup {
			t.Errorf("duplicate title %s in %s and %s", m, prev, rel)
		} else {
			titles[m] = rel
		}
		if !strings.Contains(text, `rel="canonical"`) || !strings.Contains(text, `property="og:title"`) {
			t.Errorf("%s is missing canonical/OG metadata", rel)
		}

		for _, match := range hrefRe.FindAllStringSubmatch(text, -1) {
			link := strings.SplitN(strings.SplitN(match[1], "#", 2)[0], "?", 2)[0]
			if link == "" || strings.HasPrefix(link, "http://") || strings.HasPrefix(link, "https://") || strings.HasPrefix(link, "mailto:") || strings.HasPrefix(link, "data:") {
				continue
			}
			if strings.HasPrefix(link, "/api/") {
				continue
			}
			if !strings.HasPrefix(link, "/") {
				t.Errorf("%s has non-absolute internal link %q", rel, match[1])
				continue
			}
			target := filepath.Join(out, filepath.FromSlash(strings.TrimPrefix(link, "/")))
			if strings.HasSuffix(link, "/") {
				target = filepath.Join(target, "index.html")
			}
			if info, err := os.Stat(target); err != nil || info.IsDir() {
				t.Errorf("%s links to missing file %q", rel, match[1])
			}
		}
	}

	// Long docs must carry a TOC; short notes may legitimately have none.
	withTOC, withoutTOC := 0, 0
	for _, page := range pages {
		rel, _ := filepath.Rel(out, page)
		if !strings.HasPrefix(rel, "docs"+string(filepath.Separator)) || strings.Count(rel, string(filepath.Separator)) != 3 {
			continue
		}
		if strings.HasPrefix(rel, filepath.Join("docs", "workshops")) {
			continue
		}
		raw, _ := os.ReadFile(page)
		if strings.Contains(string(raw), `class="toc"`) {
			withTOC++
		} else {
			withoutTOC++
		}
	}
	if withTOC == 0 {
		t.Errorf("no doc page rendered a table of contents")
	}

	// The quiz payload must parse and reference only built pages.
	quizRaw, err := os.ReadFile(filepath.Join(out, "quiz", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	const marker = `<script type="application/json" id="quiz-data">`
	start := strings.Index(string(quizRaw), marker)
	if start < 0 {
		t.Fatalf("quiz page is missing #quiz-data")
	}
	rest := string(quizRaw[start+len(marker):])
	end := strings.Index(rest, "</script>")
	if end < 0 {
		t.Fatalf("quiz-data script is not closed")
	}
	var qd struct {
		Paths   map[string]struct{ Href string } `json:"paths"`
		Catalog string                           `json:"catalog"`
		Total   int                              `json:"total"`
	}
	if err := json.Unmarshal([]byte(rest[:end]), &qd); err != nil {
		t.Fatalf("quiz data is not valid JSON: %v", err)
	}
	if len(qd.Paths) != len(Paths) || qd.Total == 0 || qd.Catalog == "" {
		t.Errorf("quiz data incomplete: %d paths, %d questions, catalog %q", len(qd.Paths), qd.Total, qd.Catalog)
	}
	for slug, p := range qd.Paths {
		target := filepath.Join(out, "programs", slug, "index.html")
		if p.Href == "" {
			t.Errorf("quiz path %s has no href", slug)
		}
		if _, err := os.Stat(target); err != nil {
			t.Errorf("quiz links to %s but %s was not built", p.Href, target)
		}
	}
}
