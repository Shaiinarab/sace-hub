package site

import (
	"encoding/json"
	"strconv"
	"strings"
)

// The pathfinder is data, not prose. Every option carries the field it votes
// for and (for the two level questions) the entry band it implies. The client
// script only scores and renders; it never contains a path list of its own, so
// a path added to `Paths` can never leave the quiz quietly out of date.

type quizOption struct {
	Label string `json:"label"`
	Cat   string `json:"cat,omitempty"`
	Band  string `json:"band,omitempty"`
}

type quizQuestion struct {
	ID      string       `json:"id"`
	Legend  string       `json:"legend"`
	Options []quizOption `json:"options"`
}

type quizPath struct {
	Slug   string `json:"slug"`
	Code   string `json:"code"`
	Title  string `json:"title"`
	Band   string `json:"band"`
	BandFa string `json:"bandFa"`
	Cat    string `json:"cat"`
	Href   string `json:"href"`
}

type quizData struct {
	Questions []quizQuestion      `json:"questions"`
	Pools     map[string][]string `json:"pools"`
	Paths     map[string]quizPath `json:"paths"`
	CatLabel  map[string]string   `json:"catLabel"`
	CatOrder  []string            `json:"catOrder"`
	Catalog   string              `json:"catalog"`
	Total     int                 `json:"total"`
}

// quizPools lists, per field, which paths to suggest first for that field.
// Order inside a pool is the recommendation order. Slugs that do not exist in
// `Paths` are dropped when the page is built (see quizPage), so a stale entry
// degrades gracefully instead of producing a dead link.
var quizPools = map[string][]string{
	"ai":   {"everyday-ai", "ai-roadmap", "bioinformatics-roadmap"},
	"sys":  {"linux-roadmap", "networking", "cloud-roadmap", "special-ops-roadmap", "windows-roadmap", "iot-embedded", "robotics"},
	"data": {"data-sql", "quant-roadmap", "bioinformatics-roadmap"},
	"sec":  {"cybersecurity", "ctf", "special-ops-roadmap"},
	"fin":  {"fintech-roadmap", "quant-roadmap", "web3-roadmap"},
	"web":  {"software-engineering", "game-development"},
	"res":  {"ce-english", "zand-researcher", "rtd-roadmap"},
	"sci":  {"quantum-roadmap", "iot-robotics-roadmap", "hardware-prototyping-roadmap", "bioinformatics-roadmap"},
}

var quizQuestions = []quizQuestion{
	{"q1", "تجربه‌ات با برنامه‌نویسی تا امروز چقدر بوده؟", []quizOption{
		{"تقریبا هیچ؛ تازه می‌خواهم شروع کنم", "", "beginner"},
		{"کمی خودآموز دیده‌ام یا ویدیو تماشا کرده‌ام", "", "beginner"},
		{"یک دوره کامل یا پروژه کوچک را تمام کرده‌ام", "", "mid"},
		{"پروژه جدی ساخته‌ام یا حرفه‌ای کار می‌کنم", "", "advanced"},
	}},
	{"q2", "با کامپیوتر چطور راحتی؟", []quizOption{
		{"بیشتر کاربر معمولی‌ام؛ نصب و ابزارها برایم تازه است", "", "beginner"},
		{"فایل، پوشه و جست‌وجو را بلدم ولی فنی نشده‌ام", "", "beginner"},
		{"ترمینال یا ابزار توسعه را تا حدی دیده‌ام", "", "mid"},
		{"سیستمم را خودم تنظیم و عیب‌یابی می‌کنم", "", "advanced"},
	}},
	{"q3", "وقتی یک مساله فنی پیش می‌آید، بیشتر دوست داری چه کار کنی؟", []quizOption{
		{"بفهمم سیستم زیر دستم چطور کار می‌کند و آن را راه بیندازم", "sys", ""},
		{"سریع یک چیز قابل استفاده بسازم و ببینمش کار می‌کند", "web", ""},
		{"امتحان کنم ماشین خودش از داده یاد بگیرد", "ai", ""},
		{"یک پدیده را اندازه بگیرم یا شبیه‌سازی کنم", "sci", ""},
	}},
	{"q4", "کدام جمله بیشتر شبیه توست؟", []quizOption{
		{"دوست دارم بفهمم پول و بازار چطور حرکت می‌کنند", "fin", ""},
		{"دوست دارم سوال دقیق بپرسم و جوابش را با شواهد پیدا کنم", "res", ""},
		{"دوست دارم از داده خام یک گزارش روشن بسازم", "data", ""},
		{"محیط تمیز و مرتب برای ساختن و اجرا کردن دوست دارم", "sys", ""},
	}},
	{"q5", "با آدم‌ها و رفتارشان چقدر دست‌وپنجه نرم می‌کنی؟", []quizOption{
		{"برایم مهم است تجربه کاربر و رفتار انسان در محصول", "web", ""},
		{"دوست دارم ابزار آموزشی و تجربه یادگیری طراحی کنم", "res", ""},
		{"دوست دارم مدل‌ها از رفتار و داده انسان یاد بگیرند", "ai", ""},
		{"به حریم خصوصی و اعتماد دیجیتال حساس‌ام", "sec", ""},
	}},
	{"q6", "اگر یک هفته کامل وقت آزاد داشتی، سراغ کدام می‌رفتی؟", []quizOption{
		{"ساختن سرور خانگی و خودکارکردن کارهای تکراری", "sys", ""},
		{"ساختن دستیار یا ابزار هوشمند کوچک خودم", "ai", ""},
		{"تحلیل داده واقعی بازار و تست یک ایده", "fin", ""},
		{"حل چالش و پیدا کردن راه نفوذ در محیط مجاز", "sec", ""},
	}},
	{"q7", "ریاضی و آمار برایت چطور است؟", []quizOption{
		{"از عدد، نمودار و احتمال خوشم می‌آید", "fin", ""},
		{"اگر لازم باشد یاد می‌گیرم؛ بیشتر به نتیجه عملی فکر می‌کنم", "ai", ""},
		{"آمار را ابزار پژوهش می‌دانم، نه هدف", "res", ""},
		{"دوست دارم ریاضی را بفهمم و مدل بسازم", "sci", ""},
	}},
	{"q8", "نتیجه‌ای که دوست داری اول ببینی چیست؟", []quizOption{
		{"یک برنامه یا بازی کوچک که روی گوشی یا وب اجرا شود", "web", ""},
		{"یک ماشین یا سرویس که خودم راه انداخته‌ام بالا بیاید", "sys", ""},
		{"یک نوشته یا پژوهش کوچک با نتیجه روشن", "res", ""},
		{"یک گزارش یا داشبورد از داده واقعی", "data", ""},
	}},
}

func buildQuizData(base string) quizData {
	d := quizData{
		Questions: quizQuestions,
		Pools:     map[string][]string{},
		Paths:     make(map[string]quizPath, len(Paths)),
		CatLabel:  catLabel,
		CatOrder:  catOrder,
		Catalog:   base + "/programs/",
		Total:     len(quizQuestions),
	}
	for _, p := range Paths {
		bk, bl := band(p)
		d.Paths[p.Slug] = quizPath{
			Slug: p.Slug, Code: p.Code, Title: p.Title, Band: bk, BandFa: bl,
			Cat: catOf[p.Code], Href: base + "/programs/" + p.Slug + "/",
		}
	}
	for cat, slugs := range quizPools {
		for _, slug := range slugs {
			if _, ok := d.Paths[slug]; ok {
				d.Pools[cat] = append(d.Pools[cat], slug)
			}
		}
	}
	return d
}

func quizPage(base string) (string, error) {
	raw, err := json.Marshal(buildQuizData(base))
	if err != nil {
		return "", err
	}

	var b strings.Builder
	b.WriteString(`<section class="page-hero"><p class="eyebrow">پیدا کردن نقطه شروع</p><h1>مسیرم را<br><em>پیدا کن.</em></h1>`)
	b.WriteString(`<p class="hero-lead">هشت پرسش کوتاه درباره سطح فعلی و سلیقه‌ات. در پایان بر اساس سطح و علاقه‌ات دو سه مسیر پیشنهاد می‌دهیم تا از همان نقطه امن وارد شوی و در جریان بمانی. بدون ثبت‌نام، بدون ذخیره پاسخ؛ همه‌چیز فقط در مرورگر خودت محاسبه می‌شود و با بستن صفحه پاک می‌شود.</p>`)
	b.WriteString(`<p><a class="button ghost" href="` + base + `/programs/">کاتالوگ همه مسیرها ←</a></p></section>`)
	b.WriteString(`<section class="section"><form id="quiz-form" action="#" method="get" data-quiz>`)
	for i, q := range quizQuestions {
		b.WriteString(`<fieldset><legend>` + faNum(i+1) + `. ` + esc(q.Legend) + `</legend>`)
		for j, opt := range q.Options {
			b.WriteString(`<label class="quiz-option"><input type="radio" name="` + q.ID + `" value="` + strconv.Itoa(j) + `"`)
			if opt.Cat != "" {
				b.WriteString(` data-cat="` + esc(opt.Cat) + `"`)
			}
			if opt.Band != "" {
				b.WriteString(` data-band="` + esc(opt.Band) + `"`)
			}
			b.WriteString(`><span>` + esc(opt.Label) + `</span></label>`)
		}
		b.WriteString(`</fieldset>`)
	}
	b.WriteString(`<div class="quiz-actions"><button class="button primary" type="submit">پیدا کن مسیرم را ←</button><button class="button ghost" type="reset">از نو</button>`)
	b.WriteString(`<p class="quiz-progress" id="quiz-progress" role="status" aria-live="polite">۰ از ` + faNum(len(quizQuestions)) + ` پاسخ</p></div></form>`)
	b.WriteString(`<noscript><p class="empty">این آزمون برای محاسبه نتیجه به JavaScript نیاز دارد. می‌توانی مستقیم از <a class="text-link" href="` + base + `/programs/">کاتالوگ مسیرها</a> شروع کنی.</p></noscript>`)
	b.WriteString(`<div id="quiz-result" class="quiz-result" hidden aria-live="polite" tabindex="-1"></div></section>`)
	b.WriteString(`<script type="application/json" id="quiz-data">` + string(raw) + `</script>`)
	return b.String(), nil
}
