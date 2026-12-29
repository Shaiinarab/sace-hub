package site

import (
	"html/template"
	"strings"
)

// Page copy lives here, not inside Export.
//
// Two rules for anything written in this file:
//  1. No hardcoded counts. Numbers arrive as arguments so the site cannot claim
//     "28 documents" while the repository holds 53.
//  2. No labels that exist only to decorate a heading. A section is introduced
//     by saying what it is, in the same language as the rest of the page.

// siteStats carries the computed inventory shown across pages, so a count is
// written once and read everywhere.
type siteStats struct {
	Paths, Docs, Groups, Tracks, Bootcamps int
}

func yearsPanel(base string) string {
	return `<div class="years">` +
		`<p class="years-title"><span class="mono">۴ سال</span> نقشه چهارساله</p>` +
		`<ol>` +
		`<li><span>سال ۱</span><b>پایه</b><i>یک ابزار کوچک که نفر بعد هم بتواند اجرا کند</i></li>` +
		`<li><span>سال ۲</span><b>عمق</b><i>یک پروژه با اندازه‌گیری و فهرست چیزهایی که شکست خورد</i></li>` +
		`<li><span>سال ۳</span><b>تیم</b><i>یک سرویس یا دستگاه که بدون تو هم جلو می‌رود</i></li>` +
		`<li><span>سال ۴</span><b>تحویل</b><i>یک اثر عمومی و یک جلسه آموزش برای نفر بعد</i></li>` +
		`</ol>` +
		`<a class="text-link" href="` + base + `/roadmap/">نقشه کامل و مسیرهای فرعی ←</a>` +
		`</div>`
}

func statStrip(st siteStats, base string) string {
	type stat struct {
		Href, Value, Label string
	}
	items := []stat{
		{base + "/programs/", faNum(st.Paths), "مسیر یادگیری"},
		{base + "/docs/", faNum(st.Docs), "سند مرجع"},
		{base + "/plan/", faNum(st.Tracks), "گره برنامه چهارساله"},
		{base + "/bootcamp/", faNum(st.Bootcamps), "بوت‌کمپ پیشنهادی"},
	}
	var b strings.Builder
	b.WriteString(`<div class="stats" role="list">`)
	for _, it := range items {
		b.WriteString(`<a class="stat" role="listitem" href="` + it.Href + `"><b>` + it.Value + `</b><span>` + it.Label + `</span></a>`)
	}
	b.WriteString(`</div>`)
	return b.String()
}

func homePage(base string, st siteStats, cards, chips, eco, search string) string {
	return `<section class="hero">` +
		`<div class="hero-grid" aria-hidden="true"></div>` +
		`<div class="hero-copy">` +
		`<p class="hero-kicker">انجمن علمی مهندسی کامپیوتر · SACE</p>` +
		`<h1>هر سال یک مسیر.<br>هر سال <em>یک خروجی</em>.</h1>` +
		`<p class="hero-lead">` + faNum(st.Paths) + ` مسیر یادگیری برای دانشجویان کامپیوتر و مهندسی کامپیوتر؛ ساده، خودآموز و با ابزارهای آزاد. هر مسیر می‌گوید از کجا شروع کنی، چه بسازی و کار کی تمام است. ثبت‌نام ندارد و هیچ ابزار پولی پیش‌نیاز نیست.</p>` +
		`<div class="hero-actions"><a class="button primary" href="` + base + `/programs/">مسیرها را ببین <span aria-hidden="true">←</span></a><a class="button ghost" href="` + base + `/quiz/">نمی‌دانم از کجا شروع کنم</a></div>` +
		`<p class="hero-note"><span class="pulse" aria-hidden="true"></span> بدون ثبت‌نام · بدون ابزار پولی · محتوا و کد روی GitHub باز است</p>` +
		`</div>` +
		yearsPanel(base) +
		`</section>` +
		statStrip(st, base) +

		`<section class="section" id="paths">` +
		`<div class="section-head"><h2>مسیرها</h2><a class="text-link" href="` + base + `/programs/">همه ` + faNum(st.Paths) + ` مسیر ←</a></div>` +
		`<p class="section-note">برچسب هر کارت می‌گوید از چه سطحی وارد شوی تا وسط راه گیر نکنی. «طرح آموزشی» یعنی محتوا نوشته شده؛ به معنی تصویب یا زمان‌بندی نیست.</p>` +
		search + chips +
		`<p class="result-count" id="path-count" role="status" aria-live="polite">` + faNum(st.Paths) + ` مسیر از ` + faNum(st.Paths) + ` مسیر</p>` +
		`<div class="eco-wrap"><div class="eco-head"><h3>نقشه خوشه‌ها</h3><p class="section-note">هر خوشه یک حوزه است؛ روی هر مسیر بزنی می‌روی سراغش. از هر خوشه می‌شود به خوشه دیگر پل زد.</p></div>` + eco + `</div>` +
		`<div class="path-grid" id="path-results">` + cards + `</div>` +
		`<noscript><p class="section-note">برای جست‌وجوی زنده JavaScript لازم است. همه مسیرها در همین صفحه فهرست شده‌اند.</p></noscript>` +
		`</section>` +

		`<section class="section loop-section">` +
		`<div class="section-head"><h2>مسیر چطور جلو می‌رود</h2></div>` +
		`<div class="loop">` +
		`<article><b>۰۱</b><h3>یاد بگیر</h3><p>یک مفهوم، از منبع اصلی. نه از خلاصه‌های دست‌چندم.</p></article>` +
		`<article><b>۰۲</b><h3>بساز</h3><p>تمرینی که روی ماشین خودت اجرا می‌شود. خواندن بدون اجرا حساب نیست.</p></article>` +
		`<article><b>۰۳</b><h3>بسنج</h3><p>تست کن، محدودیت‌ها را بنویس، و بگو چه چیزی کار نکرد.</p></article>` +
		`<article><b>۰۴</b><h3>منتشر کن</h3><p>یک مستند کوتاه تا نفر بعد بدون تو هم بتواند ادامه بدهد.</p></article>` +
		`</div>` +
		`</section>` +

		`<section class="section">` +
		`<div class="section-head"><h2>جامعه‌هایی که می‌شود عضو شد</h2><a class="text-link" href="` + base + `/docs/08-communities/README/">توضیح کامل ←</a></div>` +
		`<p class="section-note">هیچ‌کدام مال SACE نیست و هیچ‌کدام با نام ما عضو نمی‌گیرد. دانشجو به‌عنوان فرد عضو می‌شود؛ این‌ها مقصد پیشنهادی‌اند، نه بیانیه همکاری.</p>` +
		`<ul class="community-list">` +
		`<li><a href="` + base + `/docs/08-communities/startup-fintech/"><b>استارتاپ و فین‌تک</b><span>YC Startup School، Stripe Atlas</span></a></li>` +
		`<li><a href="` + base + `/docs/08-communities/networking-security/"><b>شبکه و امنیت</b><span>OWASP، PortSwigger Academy</span></a></li>` +
		`<li><a href="` + base + `/docs/08-communities/ai-agents/"><b>هوش مصنوعی و عامل‌ها</b><span>Hugging Face، MLOps Community</span></a></li>` +
		`<li><a href="` + base + `/docs/08-communities/research-technology/"><b>پژوهش و فناوری</b><span>arXiv، OpenAlex، Papers with Code</span></a></li>` +
		`<li><a href="` + base + `/docs/08-communities/iot-robotics/"><b>اینترنت اشیا و رباتیک</b><span>Arduino، ROS Discourse، Hackaday</span></a></li>` +
		`</ul>` +
		`</section>` +

		`<section class="band">` +
		`<div class="band-inner">` +
		`<h2>` + faNum(st.Paths) + ` مسیر را نمی‌شود همه را تمام کرد. چهار سال را می‌شود.</h2>` +
		`<p>این درگاه یک فهرست نیست که آدم را سرگردان کند. یک ترتیب است: هر سال یک تعهد اصلی، حداکثر یک مسیر فرعی، و یک خروجی که می‌شود نشانش داد. اگر عقب افتادی، خروجی را کوچک می‌کنیم، نه سال را.</p>` +
		`<a class="button primary" href="` + base + `/roadmap/">نقشه چهارساله <span aria-hidden="true">←</span></a>` +
		`</div>` +
		`</section>` +

		`<section class="section resources">` +
		`<div class="section-head"><h2>منابع آزاد برای عمیق‌تر شدن</h2></div>` +
		`<p class="section-note">این‌ها مرجع مطالعه‌اند، نه محتوای کپی‌شده. مجوز هر منبع را جدا رعایت کن.</p>` +
		`<div class="resource-list">` +
		`<a href="https://github.com/ossu/computer-science" target="_blank" rel="noopener"><b>OSSU Computer Science</b><span>برنامه کامل علوم کامپیوتر ↗</span></a>` +
		`<a href="https://teachyourselfcs.com/" target="_blank" rel="noopener"><b>Teach Yourself CS</b><span>راهنمای خودآموزی مبانی ↗</span></a>` +
		`<a href="https://missing.csail.mit.edu/" target="_blank" rel="noopener"><b>MIT Missing Semester</b><span>ابزارهایی که هیچ درسی یاد نمی‌دهد ↗</span></a>` +
		`<a href="https://github.com/sindresorhus/awesome" target="_blank" rel="noopener"><b>Awesome Lists</b><span>فهرست منابع منتخب متن‌باز ↗</span></a>` +
		`<a href="https://www.open.edu/openlearn/" target="_blank" rel="noopener"><b>OpenLearn</b><span>دوره‌های رایگان Open University ↗</span></a>` +
		`</div>` +
		`</section>`
}

func programsPage(base string, st siteStats, cards, chips, search string) string {
	return `<section class="page-hero">` +
		`<p class="eyebrow">کاتالوگ کامل</p>` +
		`<h1>مسیرها</h1>` +
		`<p class="hero-lead">` + faNum(st.Paths) + ` مسیر مستقل. بعضی‌ها مخزن و سایت خودشان را دارند، بعضی‌ها طرح آموزشی همین درگاه‌اند. برچسب سطح روی هر کارت نقطه ورود امن را می‌گوید و خط میان‌رشته‌ای هر کارت می‌گوید این مسیر با چه رشته‌ای پیوند دارد.</p>` +
		`</section>` +
		`<section class="section">` +
		`<div class="section-head"><h2>کاتالوگ</h2><a class="text-link" href="` + base + `/docs/">اسناد هر مسیر ←</a></div>` +
		search + chips +
		`<p class="result-count" id="path-count" role="status" aria-live="polite">` + faNum(st.Paths) + ` مسیر از ` + faNum(st.Paths) + ` مسیر</p>` +
		`<div class="path-grid" id="path-results">` + cards + `</div>` +
		`</section>`
}

// programPage gives /programs/<slug>/ real content instead of a bare redirect:
// stable URL from the previous portal, with the card's facts and one clear
// primary action (open the independent project, or read the syllabus).
func programPage(base string, p Path) string {
	target := href(base, p.Href)
	_, bl := band(p)
	actionLabel := "مطالعه مسیر در همین درگاه"
	ext := ""
	note := ""
	if p.External {
		actionLabel = "ورود به پروژه مستقل ↗"
		ext = ` target="_blank" rel="noopener noreferrer"`
		note = `<p class="section-note">این مسیر مخزن و سایت مستقل خودش را دارد؛ باز کردن آن از سایت بیرونی انجام می‌شود.</p>`
	}
	bridge := ""
	if p.Bridge != "" {
		bridge = `<div class="detail-note"><span class="detail-label">ارتباط میان‌رشته‌ای</span><p>` + esc(p.Bridge) + `</p></div>`
	}
	return `<section class="page-hero">` +
		`<p class="doc-meta">` + esc(p.Code) + ` · ` + esc(categoryFa(p.Category)) + ` · ` + esc(p.Status) + `</p>` +
		`<h1>` + esc(p.Title) + `</h1>` +
		`<p class="hero-lead">` + esc(p.Description) + `</p>` +
		`<div class="hero-actions"><a class="button primary" href="` + esc(target) + `"` + ext + `>` + actionLabel + `</a><a class="button ghost" href="` + base + `/programs/">بازگشت به کاتالوگ</a></div>` +
		note +
		`</section>` +
		`<section class="section">` +
		`<div class="detail-grid">` +
		`<div class="detail-card"><span>سطح ورود</span><b>` + esc(p.Level) + `</b><small>` + esc(bl) + `</small></div>` +
		`<div class="detail-card"><span>حوزه</span><b>` + esc(catLabel[catOf[p.Code]]) + `</b><small>` + esc(categoryFa(p.Category)) + `</small></div>` +
		`<div class="detail-card"><span>وضعیت</span><b>` + esc(p.Status) + `</b><small>` + statusNote(p) + `</small></div>` +
		`</div>` + bridge +
		`</section>`
}

func statusNote(p Path) string {
	if p.External {
		return "مخزن مستقل"
	}
	return "سند کامل در کتابخانه اسناد"
}

func workshopsPage(base, newPaths, rows, docsHTML, docCount, ideaCount string) string {
	return `<section class="page-hero">` +
		`<p class="eyebrow">ظرفیت، نه تقویم</p>` +
		`<h1>کارگاه‌هایی که می‌توانیم برگزار کنیم</h1>` +
		`<p class="hero-lead">این فهرست چیزهایی است که ظرفیتش را داریم، نه چیزهایی که تصویب شده. هر مورد یک issue در GitHub دارد و 👍 روی آن یعنی «این را برگزار کن». ` + ideaCount + ` پیشنهاد روی میز است و ترتیب اجرا را رای تعیین می‌کند.</p>` +
		`<p><a class="button primary" href="https://github.com/Shaiinarab/sace-hub/issues" target="_blank" rel="noopener">رای دادن در GitHub <span aria-hidden="true">←</span></a> <a class="button ghost" href="` + base + `/programs/">دیدن مسیرها</a></p>` +
		`</section>` +
		`<section class="section">` +
		`<div class="section-head"><h2>مسیرهای تازه</h2></div>` +
		`<p class="section-note">چهار نقشه‌راه تازه‌تر که روی ابزار آزاد و بدون هزینه بنا شده‌اند؛ بدون پیش‌نیاز پولی و بدون خرید تجهیزات.</p>` +
		`<div class="path-grid">` + newPaths + `</div>` +
		`</section>` +
		`<section class="section">` +
		`<div class="section-head"><h2>پیشنهادها</h2><span class="muted">` + ideaCount + ` پیشنهاد</span></div>` +
		`<p class="section-note">هیچ‌کدام قطعی نیست. مواردی که پیش‌نیاز کمتری دارند زودتر اجرا می‌شوند.</p>` +
		`<div class="tablewrap"><table><thead><tr><th>#</th><th>عنوان</th><th>قالب</th><th>سطح ورود</th><th>چرا این رویداد</th></tr></thead><tbody>` + rows + `</tbody></table></div>` +
		`</section>` +
		`<section class="section">` +
		`<div class="section-head"><h2>طرح‌های نوشته‌شده</h2><span class="muted">` + docCount + ` سند</span></div>` +
		`<div class="doc-list" id="workshop-docs">` + docsHTML + `</div>` +
		`<p class="section-note">بوت‌کمپ‌های پیشنهادی (۵ ضروری + ۱۰ میان‌رشته‌ای، تخصصی، هنری و پرطرفدار) صفحه جدا دارند: <a class="text-link" href="` + base + `/bootcamp/">دیدن بوت‌کمپ‌ها ←</a></p>` +
		`</section>` +
		`<section class="section">` +
		`<div class="section-head"><h2>رای‌گیری چطور کار می‌کند</h2></div>` +
		`<div class="sace-links">` +
		`<div class="sace-link"><b>یک issue برای هر رویداد</b><span>هر پیشنهاد issue جدا دارد؛ 👍 یعنی «این را می‌خواهم».</span></div>` +
		`<div class="sace-link"><b>آستانه اجرا</b><span>رویدادی که رای کافی بگیرد وارد تقویم می‌شود؛ بقیه در فهرست انتظار می‌مانند.</span></div>` +
		`<div class="sace-link"><b>بدون داده شخصی</b><span>رای در GitHub ثبت می‌شود، نه در فرم این سایت. نتیجه و ظرفیت هر رویداد عمومی اعلام می‌شود.</span></div>` +
		`</div>` +
		`</section>`
}

// docsPage renders the document library: a search box, per-group filter chips
// with live counts, and one section per content group with its Persian title
// and directory slug both visible.
func docsPage(base string, docs []docEntry) string {
	byGroup := map[string][]docEntry{}
	for _, d := range docs {
		byGroup[d.Group] = append(byGroup[d.Group], d)
	}

	var b strings.Builder
	b.WriteString(`<section class="page-hero"><p class="eyebrow">همه از Markdown مخزن</p><h1>کتابخانه اسناد</h1>`)
	b.WriteString(`<p class="hero-lead">منشور، نقشه راه، طرح کارگاه‌ها، عملیات، پژوهش و مسیرها. هر صفحه از همان فایل Markdown مخزن ساخته می‌شود؛ اگر جایی این سایت و مخزن با هم فرق داشتند، مخزن درست است.</p></section>`)
	b.WriteString(`<section class="section" data-doc-filter>`)
	b.WriteString(`<div class="doc-tools"><div class="search" role="search"><span class="search-icon" aria-hidden="true">⌕</span>`)
	b.WriteString(`<input id="doc-search" type="search" placeholder="جست‌وجو در اسناد؛ مثلا منشور، بوت‌کمپ، حریم خصوصی..." aria-label="جست‌وجو در کتابخانه اسناد" aria-describedby="doc-count" autocomplete="off">`)
	b.WriteString(`<button type="button" class="search-clear" data-doc-clear hidden aria-label="پاک کردن جست‌وجوی اسناد">×</button></div>`)
	b.WriteString(`<p class="result-count" id="doc-count" role="status" aria-live="polite">` + faNum(len(docs)) + ` سند در ` + faNum(len(docGroups)) + ` گروه</p></div>`)
	b.WriteString(`<div class="chips" role="group" aria-label="فیلتر گروه اسناد"><span class="chips-label">گروه:</span>`)
	b.WriteString(`<button type="button" class="chip" data-doc-group="all" aria-pressed="true">همه <span class="chip-count">` + faNum(len(docs)) + `</span></button>`)
	for _, g := range docGroups {
		n := len(byGroup[g.Dir])
		if n == 0 {
			continue
		}
		b.WriteString(`<button type="button" class="chip" data-doc-group="` + esc(g.Dir) + `" aria-pressed="false">` + esc(g.Title) + ` <span class="chip-count">` + faNum(n) + `</span></button>`)
	}
	b.WriteString(`</div>`)

	for _, g := range docGroups {
		items := byGroup[g.Dir]
		if len(items) == 0 {
			continue
		}
		b.WriteString(`<section class="doc-group" id="group-` + esc(g.Dir) + `" data-doc-group-section="` + esc(g.Dir) + `">`)
		b.WriteString(`<header class="doc-group-head"><h2>` + esc(g.Title) + `</h2><span class="doc-group-dir mono">` + esc(g.Dir) + `</span>`)
		b.WriteString(`<span class="doc-group-note">` + esc(g.Note) + `</span><span class="doc-group-count">` + faNum(len(items)) + ` سند</span></header>`)
		b.WriteString(`<div class="doc-list">`)
		for _, d := range items {
			search := strings.ToLower(strings.Join([]string{d.Title, g.Title, g.Dir, d.Slug}, " "))
			b.WriteString(`<a class="doc-link" href="` + esc(href(base, d.Route)) + `" data-doc-card data-group="` + esc(g.Dir) + `" data-search="` + esc(search) + `">`)
			b.WriteString(`<span>` + esc(g.Dir) + `/` + esc(d.Slug) + `</span><b>` + esc(d.Title) + `</b><i>خواندن ←</i></a>`)
		}
		b.WriteString(`</div></section>`)
	}
	b.WriteString(`<p class="empty" id="doc-empty" hidden>سندی با این عبارت پیدا نشد. عبارت دیگری را امتحان کن یا فیلتر گروه را روی «همه» بگذار.</p>`)
	b.WriteString(`</section>`)
	return b.String()
}

func roadmapPage(spine, sideways, ops template.HTML) string {
	jump := `<nav class="jump" aria-label="بخش‌های نقشه چهارساله"><a href="#spine">نقشه اصلی</a><a href="#sideways">مسیرهای فرعی</a><a href="#ops">۹۰ روز اول</a></nav>`
	return `<section class="doc-hero">` +
		`<p class="eyebrow">نقشه چهارساله</p>` +
		`<h1>نقشه چهارساله</h1>` +
		`<p class="hero-lead">یک تعهد در سال، یک خروجی در سال. مسیر فرعی لایه دوم و اختیاری است: حداکثر یکی در هر سال، و اگر وقت کم شد حذف می‌شود، نه مسیر اصلی.</p>` +
		jump +
		`</section>` +
		`<section class="section" id="spine"><div class="section-head"><h2>مسیر اصلی</h2><span class="muted">07-roadmap/README</span></div><article class="prose">` + string(spine) + `</article></section>` +
		`<section class="section" id="sideways"><div class="section-head"><h2>مسیرهای فرعی</h2><span class="muted">07-roadmap/sideways</span></div><article class="prose">` + string(sideways) + `</article></section>` +
		`<section class="section" id="ops"><div class="section-head"><h2>ترتیب اجرا در ۹۰ روز اول</h2><span class="muted">00-governance/90-day-roadmap</span></div><article class="prose">` + string(ops) + `</article></section>`
}

func readingMinutes(words int) int {
	if words <= 0 {
		return 1
	}
	m := (words + 199) / 200
	if m < 1 {
		m = 1
	}
	return m
}

func docPage(base string, d docEntry) string {
	meta := groupMetaFor(d.Group)
	info := `حدود ` + faNum(readingMinutes(d.Words)) + ` دقیقه مطالعه · ` + faNum(d.Words) + ` کلمه`
	return `<section class="doc-hero">` +
		`<a class="back" href="` + base + `/docs/#group-` + esc(d.Group) + `">← ` + esc(meta.Title) + `</a>` +
		`<p class="doc-meta">` + esc(d.Group) + ` / ` + esc(d.Slug) + `</p>` +
		`<h1>` + esc(d.Title) + `</h1>` +
		`<p class="doc-info mono">` + info + `</p>` +
		`</section>` +
		`<div class="doc-layout">` + tocHTML(d.TOC) + `<article class="prose">` + string(d.Body) + `</article></div>`
}

func terminalPage(base string) string {
	return `<section class="page-hero">` +
		`<h1>این نشانی جابه‌جا شده</h1>` +
		`<p class="hero-lead">مرورگر قدیمی اسناد بازنشسته شد. کتابخانه اسناد جایش را گرفته و همان محتوا را با فهرست گروه‌بندی‌شده نشان می‌دهد.</p>` +
		`<a class="button primary" href="` + base + `/docs/">رفتن به کتابخانه اسناد <span aria-hidden="true">←</span></a>` +
		`</section>`
}

func notFoundPage(base string) string {
	return `<section class="page-hero">` +
		`<p class="eyebrow">404</p>` +
		`<h1>این نشانی وجود ندارد</h1>` +
		`<p class="hero-lead">یا پیوند قدیمی است یا آدرس اشتباه تایپ شده. از فهرست مسیرها شروع کن.</p>` +
		`<div class="hero-actions"><a class="button primary" href="` + base + `/programs/">دیدن مسیرها <span aria-hidden="true">←</span></a><a class="button ghost" href="` + base + `/docs/">کتابخانه اسناد</a></div>` +
		`</section>`
}

// catFa is the display name of a card's field. The English category stays
// in the data so filters and search keep matching it; only the label a student
// reads is translated, because letter-spaced Latin capitals on Persian type
// break the shaping.
var catFa = map[string]string{
	"AI & INTELLIGENCE":                 "هوش مصنوعی",
	"DEVOPS & OPERATIONS":               "دواپس و عملیات",
	"BLOCKCHAIN & DEFI":                 "بلاکچین و دیفای",
	"QUANTITATIVE FINANCE":              "مالی کمی",
	"FINTECH & STARTUPS":                "فین‌تک و استارتاپ",
	"RESEARCH & ACADEMIC SKILLS":        "پژوهش و مهارت آکادمیک",
	"RESEARCH & TECHNOLOGY DEVELOPMENT": "پژوهش و توسعه فناوری",
	"TECHNICAL ENGLISH":                 "انگلیسی تخصصی",
	"QUANTUM COMPUTING":                 "محاسبات کوانتومی",
	"BIOINFORMATICS":                    "بیوانفورماتیک",
	"AI & MACHINE LEARNING":             "هوش مصنوعی و یادگیری ماشین",
	"CLOUD & INFRASTRUCTURE":            "ابر و زیرساخت",
	"SOFTWARE":                          "مهندسی نرم‌افزار",
	"INTERACTIVE MEDIA":                 "رسانه تعاملی",
	"DATA & SQL":                        "داده و SQL",
	"EMBEDDED & CONNECTED":              "نهفته و متصل",
	"ROBOTICS":                          "روباتیک",
	"IOT & ROBOTICS":                    "اینترنت اشیا و رباتیک",
	"HARDWARE PROTOTYPING":              "پروتوتایپ سخت‌افزار",
	"CYBER DEFENSE":                     "دفاع سایبری",
	"SECURITY CHALLENGES":               "چالش‌های امنیتی",
	"NETWORKS & INFRA":                  "شبکه و زیرساخت",
	"OPERATING SYSTEMS":                 "سیستم عامل",
	"MATHEMATICS":                       "ریاضی مهندسی",
}

func categoryFa(category string) string {
	if fa, ok := catFa[category]; ok {
		return fa
	}
	return category
}
