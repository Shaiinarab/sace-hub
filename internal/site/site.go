package site

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

type Path struct {
	Code, Slug, Category, Title, Description, Level, Status, Source, Href string
	External                                                              bool
	Bridge                                                                string
}

var Paths = []Path{
	{"AI", "everyday-ai", "AI & INTELLIGENCE", "کارگاه صفر · آزمایشگاه هوش مصنوعی", "هوش مصنوعی کاربردی روزمره، آفرینش دیجیتال، توسعه Agent و پژوهش؛ نقطه ورود بی‌فشار برای تازه‌واردها با هسته مشترک و مسیرهای تخصصی.", "از صفر شروع می‌شود؛ ماژولار", "پروژه مستقل", "Everyday AI", "https://shaiinarab.github.io/sace-roadmap-everyday-ai/index.html", true, "ارتباط میان‌رشته‌ای: با پزشکی، روان‌شناسی، مدیریت و هر رشته‌ای که داده دارد."},
	{"OPS", "special-ops-roadmap", "DEVOPS & OPERATIONS", "Special Ops · عملیات ویژه", "DevOps و CI/CD، کانتینر، SRE و مشاهده‌پذیری، MLOps، LLMOps، AIOps و AgentOps؛ هر مرحله یک خروجی اجراشده در لاب.", "میانی تا پیشرفته؛ ورود امن از مرحله صفر", "پروژه مستقل", "Special Ops Roadmap", "https://shaiinarab.github.io/sace-roadmap-special-ops/", true, "ارتباط میان‌رشته‌ای: هر پروژه‌ای که سرویس واقعی دارد؛ از مدیریت تا حقوق برای استقرار امن."},
	{"WEB3", "web3-roadmap", "BLOCKCHAIN & DEFI", "Web3 & DeFi · زیرساخت و پروتکل", "قرارداد هوشمند، سازوکارهای DeFi، تحلیل آن‌چین و امنیت؛ بدون فعالیت مالی واقعی.", "میانی؛ ماژولار", "پروژه مستقل", "Web3 Roadmap", "https://shaiinarab.github.io/sace-roadmap-web3/", true, "ارتباط میان‌رشته‌ای: با حقوق (قرارداد و مقررات)، مالی و مدیریت (اقتصاد پروتکل)."},
	{"QUANT", "quant-roadmap", "QUANTITATIVE FINANCE", "Quantitative Finance · مالی کمی", "آمار، داده مالی، اقتصادسنجی، مدیریت ریسک و اعتبارسنجی پژوهش.", "پیشرفته؛ آمار و داده لازم است", "پروژه مستقل", "Quant Roadmap", "https://shaiinarab.github.io/sace-roadmap-quant/", true, "ارتباط میان‌رشته‌ای: با اقتصاد، مدیریت مالی و آمار؛ تمرین با داده آزاد و بدون پول واقعی."},
	{"FIN", "fintech-roadmap", "FINTECH & STARTUPS", "FinTech · محصول و استارتاپ مالی", "کشف مساله، طراحی محصول، API مالی، اعتماد، ریسک و مدل کسب‌وکار.", "میانی؛ گروهی و پروژه‌محور", "پروژه مستقل", "FinTech Roadmap", "https://shaiinarab.github.io/sace-roadmap-fintech/", true, "ارتباط میان‌رشته‌ای: با مدیریت (محصول و بازار)، حقوق (قرارداد و داده) و حسابداری (تطبیق مالی)."},
	{"RES", "zand-researcher", "RESEARCH & ACADEMIC SKILLS", "Researcher · مهارت‌های پژوهش", "مسیر مهارتی مقاله‌خوانی، طراحی سوال، روش پژوهش، اجرای baseline، تحلیل و نگارش علمی.", "مبتدی؛ مهارت پایه پژوهش", "پروژه مستقل", "Researcher", "https://shaiinarab.github.io/sace-roadmap-research/", true, "ارتباط میان‌رشته‌ای: با هر رشته‌ای که پرسش و داده دارد؛ روش پژوهش مشترک همه است."},
	{"RTD", "rtd-roadmap", "RESEARCH & TECHNOLOGY DEVELOPMENT", "RTD · پژوهش و توسعه فناوری", "از کشف مساله و شواهد تا طراحی پژوهش، نمونه‌سازی، اعتبارسنجی و انتقال مسوولانه فناوری.", "پیشرفته؛ پژوهش و توسعه", "پروژه مستقل", "RTD Roadmap", "https://shaiinarab.github.io/sace-roadmap-rtd/", true, "ارتباط میان‌رشته‌ای: پل پژوهش به کاربرد در پزشکی، صنعت، مدیریت و سیاست‌گذاری."},
	{"ENG", "ce-english", "TECHNICAL ENGLISH", "CE English · انگلیسی مهندسی کامپیوتر", "مسیر ماژولار انگلیسی کاربردی برای مستندات، واژگان فنی، Git، نوشتن و ارایه پروژه.", "همه سطح‌ها؛ خودت سطحت را انتخاب می‌کنی", "پروژه مستقل", "CE English", "https://shaiinarab.github.io/sace-course-technical-english/", true, "ارتباط میان‌رشته‌ای: زبان کاری مشترک با همه رشته‌ها؛ خواندن مستند و نوشتن گزارش."},
	{"QPU", "quantum-roadmap", "QUANTUM COMPUTING", "کوانتوم · محاسبات کوانتومی", "کیوبیت، گیت و مدار، درهم‌تنیدگی، نویز، Grover و VQE - کاملا روی شبیه‌ساز محلی و بدون دسترسی به QPU.", "مبتدی با ریاضی پایه؛ از صفر", "پروژه مستقل", "Quantum Roadmap", "https://shaiinarab.github.io/sace-roadmap-quantum/", true, "ارتباط میان‌رشته‌ای: با فیزیک و ریاضی؛ شبیه‌ساز رایگان، بدون سخت‌افزار."},
	{"BIO", "bioinformatics-roadmap", "BIOINFORMATICS", "بیوانفورماتیک · از نمونه تا داده", "جریان مرکزی، هم‌ترازی، NGS، واریانت، RNA-seq و آلفافولد؛ پل میان کد و آزمایشگاه زیست‌فناوری.", "مبتدی؛ زیست دبیرستان کافی است", "پروژه مستقل", "Bioinformatics Roadmap", "https://shaiinarab.github.io/sace-roadmap-bioinformatics/", true, "ارتباط میان‌رشته‌ای: با زیست‌شناسی و پزشکی؛ داده آزاد و بدون ادعای بالینی."},
	{"AIM", "ai-roadmap", "AI & MACHINE LEARNING", "هوش مصنوعی · از داده تا سرویس", "پایتون و داده، ریاضی به‌اندازه نیاز، یادگیری نظارت‌شده، ارزیابی صادقانه، شبکه عصبی، ترنسفورمر، RAG و عامل‌ها؛ بدون GPU هم اجرا می‌شود.", "مبتدی؛ پایتون مقدماتی", "پروژه مستقل", "AI Roadmap", "https://shaiinarab.github.io/sace-roadmap-ai/", true, "ارتباط میان‌رشته‌ای: با پزشکی، کشاورزی، مدیریت و علوم اجتماعی؛ مساله را از همان رشته بردار."},
	{"CLD", "cloud-roadmap", "CLOUD & INFRASTRUCTURE", "ابر و زیرساخت · با فرض ایران", "لینوکس و شبکه، کانتینر، آینه‌های داخلی و رجیستری خصوصی، compose تا k3s، CI/CD، پایش و SLO، بکاپ و بازیابی واقعی.", "مبتدی تا میانی", "پروژه مستقل", "Cloud Roadmap", "https://shaiinarab.github.io/sace-roadmap-cloud/", true, "ارتباط میان‌رشته‌ای: زیرساخت مشترک برای هر رشته؛ ابزار آزاد و آینه‌های داخلی."},
	{"SE", "software-engineering", "SOFTWARE", "کارگاه ساخت نرم‌افزار", "هشت مرحله از ترمینال تا تحویل: Git، تست، API، پایگاه داده، CI و پروژه‌ای که یک غریبه اجرا کند.", "از صفر؛ بدون پیش‌نیاز", "پروژه مستقل", "Software Craft Roadmap", "https://shaiinarab.github.io/sace-roadmap-software-engineering/", true, "ارتباط میان‌رشته‌ای: با هر رشته‌ای که نرم‌افزار می‌خواهد؛ مدیریت، حقوق و پزشکی هم تیم می‌سازند."},
	{"GAME", "game-development", "INTERACTIVE MEDIA", "بازی‌سازی", "هشت مرحله با گودو؛ هر مرحله یک بیلد قابل بازی، تا انتشار و بازخورد بازیکن واقعی.", "از صفر؛ بازی کوچک اول", "پروژه مستقل", "Game Development Roadmap", "https://shaiinarab.github.io/sace-roadmap-game-development/", true, "ارتباط میان‌رشته‌ای: با هنر، روان‌شناسی و علوم تربیتی؛ بازی آموزشی و تجربه کاربر."},
	{"DAT", "data-sql", "DATA & SQL", "داده و SQL", "از فایل اکسل تا گزارشی که کسی بر اساسش تصمیم می‌گیرد؛ SQL، مدل داده، کیفیت داده، نمودار صادقانه و خط لوله تکرارپذیر.", "از صفر؛ بدون پیش‌نیاز", "پروژه مستقل", "Data Roadmap", "https://shaiinarab.github.io/sace-roadmap-data/", true, "ارتباط میان‌رشته‌ای: با هر رشته‌ای که داده دارد؛ مدیریت، اقتصاد، سلامت و علوم اجتماعی."},
	{"IOT", "iot-embedded", "EMBEDDED & CONNECTED", "اینترنت اشیا و سیستم‌های نهفته", "ESP32، Arduino، سنسورها، پروتکل‌ها، MQTT، داشبورد و امنیت دستگاه.", "میانی؛ سخت‌افزار پایه لازم است", "طرح آموزشی", "طرح مسیر", "/docs/02-workshops/path-iot-embedded/", false, "ارتباط میان‌رشته‌ای: با مهندسی برق، پزشکی و کشاورزی؛ اول شبیه‌ساز رایگان، بعد قطعه."},
	{"ROB", "robotics", "ROBOTICS", "روباتیک و سامانه‌های خودمختار", "الکترونیک، موتور، حسگر، کنترل، ROS 2، شبیه‌سازی و حرکت ایمن.", "میانی؛ گام‌به‌گام با سخت‌افزار", "طرح آموزشی", "طرح مسیر", "/docs/02-workshops/path-robotics/", false, "ارتباط میان‌رشته‌ای: با مهندسی برق و مکانیک؛ شبیه‌سازی رایگان و ایمنی اول."},
	{"IOTR", "iot-robotics-roadmap", "IOT & ROBOTICS", "اینترنت اشیا و رباتیک", "اینترنت اشیا، سیستم‌های نهفته و رباتیک — نقشه‌راه مرحله‌ای SACE با آزمون تشخیصی، شبیه‌سازی رایگان و مسیر ادامه.", "مقدماتی تا میانی؛ بدون پیش‌نیاز رسمی", "پروژه مستقل", "IoT & Robotics Roadmap", "https://shaiinarab.github.io/sace-roadmap-iot-robotics/", true, "ارتباط میان‌رشته‌ای: با مهندسی برق، مکانیک، پزشکی و کشاورزی؛ اول شبیه‌سازی رایگان، بعد قطعه، فقط ولتاژ پایین."},
	{"HWP", "hardware-prototyping-roadmap", "HARDWARE PROTOTYPING", "پروتوتایپ سخت‌افزار", "پروتوتایپ سخت‌افزار و مدارهای ولتاژ پایین — نقشه‌راه مرحله‌ای SACE با شبیه‌سازی، KiCad و مستندسازی خطا.", "بدون پیش‌نیاز رسمی؛ شبیه‌ساز رایگان", "پروژه مستقل", "Hardware Prototyping Roadmap", "https://shaiinarab.github.io/sace-roadmap-hardware-prototyping/", true, "ارتباط میان‌رشته‌ای: با برق، مکانیک و کشاورزی؛ مدار کم‌ولتاژ، شبیه‌ساز رایگان و مستندسازی خطا."},
	{"SEC", "cybersecurity", "CYBER DEFENSE", "امنیت سایبری و دفاع دیجیتال", "مدل تهدید، سخت‌سازی، امنیت وب و شبکه، تحلیل رخداد و توسعه امن.", "میانی؛ شبکه پایه کمک می‌کند", "طرح آموزشی", "طرح مسیر", "/docs/02-workshops/path-cybersecurity/", false, "ارتباط میان‌رشته‌ای: با حقوق (حریم داده) و مدیریت (ریسک)؛ تمرین فقط در محیط مجاز."},
	{"CTF", "ctf", "SECURITY CHALLENGES", "فتح پرچم · CTF", "چالش‌های Web، Crypto، Forensics، Reverse، Pwn و OSINT در محیط مجاز و ایزوله.", "پیشرفته؛ چالش‌های واقعی در لاب ایزوله", "پروژه مستقل", "CTF Roadmap", "https://shaiinarab.github.io/sace-roadmap-ctf/", true, "ارتباط میان‌رشته‌ای: با ریاضی و حقوق؛ یادگیری با چالش‌های آزاد و محیط ایزوله."},
	{"NET", "networking", "NETWORKS & INFRA", "شبکه و زیرساخت", "TCP/IP، subnetting، switching، routing، DNS، Linux Networking و مجازی‌سازی.", "از صفر؛ پایه زیرساخت همه مسیرها", "پروژه مستقل", "Networking Roadmap", "https://shaiinarab.github.io/sace-roadmap-networking/", true, "ارتباط میان‌رشته‌ای: پایه مشترک با امنیت و زیرساخت هر رشته؛ ابزار رایگان."},
	{"LIN", "linux-roadmap", "OPERATING SYSTEMS", "لینوکس · مالکیت ماشین", "Shell و مجوزها، systemd، شبکه، اسکریپت‌نویسی Bash/Python و سرور آزمایشگاهی سخت‌شده.", "از صفر؛ بدون فشار، قدم‌به‌قدم", "پروژه مستقل", "Linux Roadmap", "https://shaiinarab.github.io/sace-roadmap-linux/", true, "ارتباط میان‌رشته‌ای: ماشین مشترک برای همه؛ از دانشجو تا پژوهشگر."},
	{"WIN", "windows-roadmap", "OPERATING SYSTEMS", "ویندوز · اکوسیستم مایکروسافت", "PowerShell، ‎.NET و Visual Studio، ‏WSL2، Group Policy و Entra ID، Azure و حسابرسی.", "از صفر؛ اکوسیستم مایکروسافت از پایه", "پروژه مستقل", "Windows Roadmap", "https://shaiinarab.github.io/sace-roadmap-windows/", true, "ارتباط میان‌رشته‌ای: با مدیریت و کسب‌وکار؛ ابزار رایگان و نسخه آزمایشگاهی."},
}

// Free and low-cost: every path is built on free or open tools; no paid
// subscription, GPU or hardware purchase is a prerequisite.

var groups = groupDirs()
var md = goldmark.New(goldmark.WithExtensions(extension.GFM))

func esc(s string) string { return template.HTMLEscapeString(s) }

// Level banding keeps newcomers in flow: every path declares where a student
// should enter (beginner/mid/advanced/all-levels) regardless of its ceiling.
var bandOf = map[string][2]string{
	"everyday-ai": {"all-levels", "چندسطحی · از صفر"}, "linux-roadmap": {"beginner", "مبتدی"}, "windows-roadmap": {"beginner", "مبتدی"}, "networking": {"beginner", "مبتدی"},
	"ce-english": {"all-levels", "چندسطحی"}, "software-engineering": {"beginner", "مبتدی"}, "game-development": {"beginner", "مبتدی"}, "data-sql": {"beginner", "مبتدی"}, "zand-researcher": {"beginner", "مبتدی"},
	"special-ops-roadmap": {"mid", "میانی تا پیشرفته"}, "web3-roadmap": {"mid", "میانی"}, "fintech-roadmap": {"mid", "میانی"},
	"iot-embedded": {"mid", "میانی"}, "robotics": {"mid", "میانی"}, "cybersecurity": {"mid", "میانی"},
	"ai-roadmap": {"beginner", "مبتدی"}, "cloud-roadmap": {"beginner", "مبتدی تا میانی"},
	"quantum-roadmap": {"beginner", "مبتدی با ریاضی پایه"}, "bioinformatics-roadmap": {"beginner", "مبتدی"},
	"iot-robotics-roadmap": {"beginner", "مقدماتی تا میانی"}, "hardware-prototyping-roadmap": {"beginner", "بدون پیش‌نیاز رسمی"},
	"quant-roadmap": {"advanced", "پیشرفته"}, "rtd-roadmap": {"advanced", "پیشرفته"}, "ctf": {"advanced", "پیشرفته"},
}

// catOf maps a path code to the field used by the filter chips, the ecosystem
// board and the pathfinder. Every Path must have an entry; quality_test.go
// fails the build when one is missing, so a new path can never be invisible to
// the filters.
var catOf = map[string]string{
	"AI": "ai", "AIM": "ai",
	"OPS": "sys", "LIN": "sys", "WIN": "sys", "NET": "sys", "IOT": "sys", "ROB": "sys", "CLD": "sys",
	"SEC": "sec", "CTF": "sec",
	"WEB3": "fin", "QUANT": "fin", "FIN": "fin",
	"SE": "web", "GAME": "web",
	"RES": "res", "RTD": "res", "ENG": "res",
	"DAT": "data",
	"QPU": "sci", "BIO": "sci", "IOTR": "sci", "HWP": "sci",
}

var catLabel = map[string]string{
	"sys": "سیستم و زیرساخت", "data": "داده", "sec": "امنیت", "ai": "هوش مصنوعی",
	"fin": "مالی و وب۳", "web": "نرم‌افزار و بازی", "res": "پژوهش و زبان", "sci": "علم و مهندسی",
}

var catOrder = []string{"sys", "data", "sec", "ai", "fin", "web", "res", "sci"}

var bandOrder = []struct{ Value, Label string }{
	{"beginner", "مبتدی"}, {"mid", "میانی"}, {"advanced", "پیشرفته"}, {"all-levels", "چندسطحی"},
}

func band(p Path) (string, string) {
	if b, ok := bandOf[p.Slug]; ok {
		return b[0], b[1]
	}
	return "all-levels", "چندسطحی"
}

func faNum(n int) string {
	digits := []rune("۰۱۲۳۴۵۶۷۸۹")
	s := fmt.Sprintf("%d", n)
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(digits[r-'0'])
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func countBand(value string) int {
	n := 0
	for _, p := range Paths {
		if bk, _ := band(p); bk == value {
			n++
		}
	}
	return n
}

func countCat(key string) int {
	n := 0
	for _, p := range Paths {
		if catOf[p.Code] == key {
			n++
		}
	}
	return n
}

func levelChips() string {
	var b strings.Builder
	b.WriteString(`<div class="chips" role="group" aria-label="فیلتر سطح"><span class="chips-label">سطح ورود:</span>`)
	b.WriteString(`<button type="button" class="chip" data-filter-group="band" data-filter-value="all" aria-pressed="true">همه <span class="chip-count">` + faNum(len(Paths)) + `</span></button>`)
	for _, opt := range bandOrder {
		b.WriteString(`<button type="button" class="chip" data-filter-group="band" data-filter-value="` + esc(opt.Value) + `" aria-pressed="false">` + esc(opt.Label) + ` <span class="chip-count">` + faNum(countBand(opt.Value)) + `</span></button>`)
	}
	b.WriteString(`</div><div class="chips" role="group" aria-label="فیلتر حوزه"><span class="chips-label">حوزه:</span>`)
	b.WriteString(`<button type="button" class="chip" data-filter-group="cat" data-filter-value="all" aria-pressed="true">همه <span class="chip-count">` + faNum(len(Paths)) + `</span></button>`)
	for _, key := range catOrder {
		n := countCat(key)
		if n == 0 {
			continue
		}
		b.WriteString(`<button type="button" class="chip" data-filter-group="cat" data-filter-value="` + esc(key) + `" aria-pressed="false">` + esc(catLabel[key]) + ` <span class="chip-count">` + faNum(n) + `</span></button>`)
	}
	b.WriteString(`</div>`)
	return b.String()
}

// ecoShort keeps the first half of a two-part title ("لینوکس · مالکیت ماشین" ->
// "لینوکس") so the ecosystem board reads as an index, not a wall of subtitles.
func ecoShort(title string) string {
	if i := strings.Index(title, "·"); i > 0 {
		return strings.TrimSpace(title[:i])
	}
	return title
}

// ecosystemBoard replaces the old hand-placed RTL SVG. The SVG mirrored its
// labels in an RTL document and clipped the nodes at the container edge; this
// HTML board is generated from the same `Paths` table as the cards, so every
// cluster and count is real and the layout stays responsive.
func ecosystemBoard(base string) string {
	clusters := 0
	for _, key := range catOrder {
		if countCat(key) > 0 {
			clusters++
		}
	}
	var b strings.Builder
	b.WriteString(`<div class="eco-board" role="group" aria-label="خوشه‌های مسیرهای یادگیری">`)
	b.WriteString(`<div class="eco-core"><span>SACE CORE</span><b>` + faNum(len(Paths)) + ` مسیر</b><small>` + faNum(clusters) + ` خوشه · هسته مشترک مهارت‌ها</small></div>`)
	b.WriteString(`<div class="eco-clusters">`)
	for _, key := range catOrder {
		var items []Path
		for _, p := range Paths {
			if catOf[p.Code] == key {
				items = append(items, p)
			}
		}
		if len(items) == 0 {
			continue
		}
		b.WriteString(`<article class="eco-cluster" data-cat="` + esc(key) + `"><header><h3>` + esc(catLabel[key]) + `</h3><span>` + faNum(len(items)) + ` مسیر</span></header><ul>`)
		for _, p := range items {
			bk, _ := band(p)
			b.WriteString(`<li><a href="` + esc(href(base, p.Href)) + `" data-band="` + esc(bk) + `"><b>` + esc(p.Code) + `</b><span>` + esc(ecoShort(p.Title)) + `</span></a></li>`)
		}
		b.WriteString(`</ul></article>`)
	}
	b.WriteString(`</div></div>`)
	return b.String()
}

// searchForm is the one search box both / and /programs/ use. It points at the
// Go handler when the site is served by cmd/serve, and app.ts downgrades to
// filtering the cards in place when a static host answers that route with 404.
func searchForm(base string) string {
	endpoint := href(base, "/api/search")
	return fmt.Sprintf(`<form class="search" role="search" action="%s" method="get" hx-get="%s" hx-trigger="input changed delay:180ms, search" hx-target="#path-results" hx-swap="innerHTML" data-search-form><span class="search-icon" aria-hidden="true">⌕</span><input id="path-search" type="search" name="q" placeholder="جست‌وجو در مسیرها؛ مثلا امنیت، بازی‌سازی، شبکه..." aria-label="جست‌وجو در مسیرهای یادگیری" aria-describedby="path-count" autocomplete="off"><button type="button" class="search-clear" data-search-clear hidden aria-label="پاک کردن جست‌وجو">×</button><kbd aria-hidden="true">/</kbd></form>`, endpoint, endpoint)
}

func href(base, path string) string {
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}
	return strings.TrimRight(base, "/") + "/" + strings.TrimLeft(path, "/")
}
func write(out, name, body string) error {
	target := filepath.Join(out, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return err
	}
	return os.WriteFile(target, []byte(body), 0644)
}
func markdown(source string) template.HTML {
	var b bytes.Buffer
	if err := md.Convert([]byte(source), &b); err != nil {
		return template.HTML("<p>Unable to render document.</p>")
	}
	return template.HTML(b.String())
}

type navLink struct {
	Key, Path, Label string
	External         bool
}

var navLinks = []navLink{
	{"programs", "/programs/", "مسیرهای یادگیری", false},
	{"docs", "/docs/", "کتابخانه اسناد", false},
	{"roadmap", "/roadmap/", "نقشه راه", false},
	{"plan", "/plan/", "برنامه چهارساله", false},
	{"quiz", "/quiz/", "آزمون مسیریابی", false},
	{"workshops", "/workshops/", "کارگاه‌ها و رای‌گیری", false},
	{"bootcamp", "/bootcamp/", "بوت‌کمپ‌ها", false},
	{"calendar", "https://shaiinarab.github.io/sace-calendar/", "تقویم شمسی", true},
}

// shell wraps a page body in the shared document chrome. Every dynamic value
// is escaped here; the head carries canonical/Open Graph metadata and one
// JSON-LD block describing only facts the repository can back (name, url,
// language, publisher).
func shell(base, siteURL, route, active, title, description, body string) string {
	fullTitle := title + " · SACE"
	site := strings.TrimRight(siteURL, "/")
	// siteURL already carries the deployment base path (see pages.yml base_url).
	canonical := site + route
	ogImage := site + "/sace-logo.webp"

	var nav strings.Builder
	for _, n := range navLinks {
		target := n.Path
		ext := ""
		if n.External {
			ext = ` target="_blank" rel="noopener"`
		} else {
			target = base + n.Path
		}
		cur := ""
		if n.Key == active {
			cur = ` aria-current="page"`
		}
		nav.WriteString(`<a href="` + esc(target) + `"` + cur + ext + `>` + esc(n.Label) + `</a>`)
	}
	nav.WriteString(`<a class="nav-cta" href="https://github.com/Shaiinarab/sace-hub" target="_blank" rel="noopener">مشارکت در GitHub ↗</a>`)

	ld, _ := json.Marshal(map[string]any{
		"@context":      "https://schema.org",
		"@type":         "WebSite",
		"name":          "SACE Hub",
		"alternateName": "درگاه یادگیری SACE",
		"url":           site + "/",
		"inLanguage":    "fa-IR",
		"description":   "درگاه مستقل یادگیری و پروژه‌های انجمن علمی مهندسی کامپیوتر (SACE)",
		"publisher": map[string]any{
			"@type": "Organization",
			"name":  "SACE — Scientific Association of Computer Engineering",
			"url":   "https://github.com/Shaiinarab/sace-hub",
			"logo":  ogImage,
		},
	})

	return `<!doctype html>
<html lang="fa" dir="rtl">
<head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="theme-color" content="#060b16"><meta name="description" content="` + esc(description) + `">
<meta name="color-scheme" content="dark">
<title>` + esc(fullTitle) + `</title>
<link rel="canonical" href="` + esc(canonical) + `">
<meta property="og:type" content="website"><meta property="og:site_name" content="SACE">
<meta property="og:locale" content="fa_IR"><meta property="og:title" content="` + esc(fullTitle) + `">
<meta property="og:description" content="` + esc(description) + `"><meta property="og:url" content="` + esc(canonical) + `">
<meta property="og:image" content="` + esc(ogImage) + `">
<meta name="twitter:card" content="summary"><meta name="twitter:title" content="` + esc(fullTitle) + `"><meta name="twitter:description" content="` + esc(description) + `">
<link rel="icon" type="image/webp" href="` + base + `/assets/sace-emblem.webp">
<link rel="preload" as="font" type="font/woff2" href="` + base + `/assets/fonts/vazirmatn-variable.woff2" crossorigin>
<link rel="stylesheet" href="` + base + `/assets/site.css">
<script defer src="` + base + `/assets/htmx.min.js"></script>
<script defer src="` + base + `/assets/app.js"></script>
<script type="application/ld+json">` + string(ld) + `</script>
</head><body>
<a class="skip" href="#main">رفتن به محتوای اصلی</a>
<header class="top"><a class="brand" href="` + base + `/" aria-label="SACE — صفحه اصلی"><img class="brand-mark" src="` + base + `/sace-logo.webp" alt="لوگوی SACE" width="34" height="34"><span><b>SACE</b><small>COMPUTER ENGINEERING</small></span></a>
<nav aria-label="ناوبری اصلی">` + nav.String() + `</nav></header>
<main id="main">` + body + `</main>
<footer class="footer"><div><b>SACE · SCIENTIFIC ASSOCIATION</b><p>درگاه مستقل یادگیری، مسیرهای تخصصی و پروژه‌های انجمن علمی مهندسی کامپیوتر (SACE)</p></div><div class="footer-links"><a href="` + base + `/programs/">مسیرها</a><a href="` + base + `/docs/">اسناد</a><a href="` + base + `/plan/">برنامه چهارساله</a><a href="` + base + `/quiz/">آزمون مسیر</a><a href="https://shaiinarab.github.io/sace-calendar/">تقویم</a><a href="https://github.com/Shaiinarab/sace-hub" target="_blank" rel="noopener">مخزن پروژه</a></div><p class="fine">SACE یعنی انجمن علمی مستقل دانشجویان مهندسی کامپیوتر؛ نماینده گروه آموزشی هیچ موسسه‌ای نیستیم و این را شفاف می‌گوییم. وضعیت برنامه‌ها پیشنهادی است و به‌معنی تصویب رسمی یا وابستگی به ACM/IEEE نیست.</p></footer>
</body></html>`
}

func card(p Path, base string) string {
	target := href(base, p.Href)
	rel := ""
	if p.External {
		rel = ` target="_blank" rel="noopener noreferrer"`
	}
	bk, bl := band(p)
	bridge := ""
	if p.Bridge != "" {
		bridge = `<p class="card-bridge">` + esc(p.Bridge) + `</p>`
	}
	return fmt.Sprintf(`<a class="path-card" href="%s"%s data-path-card data-band="%s" data-cat="%s"><div class="card-top"><span class="code">%s</span><span class="status">%s</span></div><p class="cat">%s</p><h3>%s</h3><p class="muted">%s</p>%s<div class="card-bottom"><span class="level-note">%s</span><span class="band">%s</span><span class="arrow" aria-hidden="true">←</span></div></a>`, esc(target), rel, esc(bk), esc(catOf[p.Code]), esc(p.Code), esc(p.Status), esc(categoryFa(p.Category)), esc(p.Title), esc(p.Description), bridge, esc(p.Level), esc(bl))
}

func Export(root, out, base, siteURL string) error {
	root, _ = filepath.Abs(root)
	out, _ = filepath.Abs(out)

	// Read every required input before touching the output directory. The old order
	// deleted `out` first, so a missing compiled asset left a half-written site
	// behind - and a Pages deploy would publish exactly that.
	type asset struct {
		name string
		data []byte
	}
	var assets []asset
	for _, spec := range []struct{ source, name string }{{"site.css", "site.css"}, {"js/app.js", "app.js"}, {"../../vendor/htmx/htmx.min.js", "htmx.min.js"},
		{"../../vendor/fonts/vazirmatn-variable.woff2", "fonts/vazirmatn-variable.woff2"},
		{"../../vendor/fonts/space-mono-400.ttf", "fonts/space-mono-400.ttf"},
		{"../../vendor/fonts/space-mono-700.ttf", "fonts/space-mono-700.ttf"}} {
		src := filepath.Join(root, "web", "static", filepath.FromSlash(spec.source))
		data, err := os.ReadFile(src)
		if err != nil {
			return fmt.Errorf("read asset %s: %w (run `npm run build:assets` first)", src, err)
		}
		assets = append(assets, asset{spec.name, data})
	}

	curr, err := loadCurriculum(root)
	if err != nil {
		return err
	}
	spine, err := os.ReadFile(filepath.Join(root, "07-roadmap", "README.md"))
	if err != nil {
		return err
	}
	sideways, err := os.ReadFile(filepath.Join(root, "07-roadmap", "sideways.md"))
	if err != nil {
		return err
	}
	opsPlan, err := os.ReadFile(filepath.Join(root, "00-governance", "90-day-roadmap.md"))
	if err != nil {
		return err
	}

	// Render every Markdown document once. The same slice feeds the library
	// index, each doc page and the sitemap, so they can never list different
	// sets of files.
	var docs []docEntry
	seenGroup := map[string]bool{}
	for _, group := range groups {
		dir := filepath.Join(root, group)
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
				continue
			}
			slug := strings.TrimSuffix(entry.Name(), ".md")
			raw, err := os.ReadFile(filepath.Join(dir, entry.Name()))
			if err != nil {
				return err
			}
			body, toc, words := docContent(string(raw), group, slug, base)
			docs = append(docs, docEntry{
				Group: group, Slug: slug, Title: docTitle(string(raw), slug),
				Route: "/docs/" + group + "/" + slug + "/", Body: body, TOC: toc, Words: words,
			})
			seenGroup[group] = true
		}
	}
	llms, llmsErr := os.ReadFile(filepath.Join(root, "llms.txt"))

	if err := os.RemoveAll(out); err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0755); err != nil {
		return err
	}
	for _, a := range assets {
		if err := write(out, "assets/"+a.name, string(a.data)); err != nil {
			return err
		}
	}
	logo, logoErr := os.ReadFile(filepath.Join(root, "public", "sace-emblem.webp"))
	if logoErr == nil {
		if err := write(out, "assets/sace-emblem.webp", string(logo)); err != nil {
			return err
		}
	}
	wordmark, wordmarkErr := os.ReadFile(filepath.Join(root, "public", "sace-logo.webp"))
	if wordmarkErr == nil {
		if err := write(out, "sace-logo.webp", string(wordmark)); err != nil {
			return err
		}
	}
	if llmsErr == nil {
		if err := write(out, "llms.txt", string(llms)); err != nil {
			return err
		}
	}
	if err := write(out, ".nojekyll", ""); err != nil {
		return err
	}

	stats := siteStats{
		Paths: len(Paths), Docs: len(docs), Groups: len(seenGroup),
		Tracks: len(curr.Tracks), Bootcamps: len(essentialBootcamps) + len(extraBootcamps),
	}

	var cards strings.Builder
	for _, p := range Paths {
		cards.WriteString(card(p, base))
	}

	home := homePage(base, stats, cards.String(), levelChips(), ecosystemBoard(base), searchForm(base))
	if err := write(out, "index.html", shell(base, siteURL, "/", "home", "درگاه یادگیری", "درگاه مستقل یادگیری، مسیرهای تخصصی و پروژه‌های انجمن علمی مهندسی کامپیوتر (SACE)", home)); err != nil {
		return err
	}

	programBody := programsPage(base, stats, cards.String(), levelChips(), searchForm(base))
	if err := write(out, "programs/index.html", shell(base, siteURL, "/programs/", "programs", "مسیرهای یادگیری", "کاتالوگ مسیرهای یادگیری SACE", programBody)); err != nil {
		return err
	}

	quizBody, err := quizPage(base)
	if err != nil {
		return err
	}
	if err := write(out, "quiz/index.html", shell(base, siteURL, "/quiz/", "quiz", "آزمون مسیریابی", "آزمون پیدا کردن مسیر یادگیری بر اساس سطح و علاقه", quizBody)); err != nil {
		return err
	}

	// /programs/<slug>/ keeps every stable URL from the previous Next.js portal
	// and now carries the path's facts instead of a bare redirect. Docs-hosted
	// paths also keep /docs/workshops/<slug>/ as a legacy address; its title is
	// suffixed so it is not a duplicate of the catalog page.
	for _, p := range Paths {
		route := "/programs/" + p.Slug + "/"
		if err := write(out, "programs/"+p.Slug+"/index.html", shell(base, siteURL, route, "programs", p.Title+" — مسیر", p.Description, programPage(base, p))); err != nil {
			return err
		}
		if !p.External {
			target := href(base, p.Href)
			legacyBody := `<section class="page-hero"><h1>` + esc(p.Title) + `</h1><p class="hero-lead">این نشانی برای سازگاری با پیوندهای قدیمی نگه داشته شده است.</p><a class="button primary" href="` + esc(target) + `">باز کردن سند اصلی <span aria-hidden="true">←</span></a></section>`
			if err := write(out, "docs/workshops/"+p.Slug+"/index.html", shell(base, siteURL, "/docs/workshops/"+p.Slug+"/", "docs", p.Title+" — سند کارگاه", p.Description, legacyBody)); err != nil {
				return err
			}
		}
	}

	terminalBody := terminalPage(base)
	if err := write(out, "terminal/index.html", shell(base, siteURL, "/terminal/", "", "مرورگر اسناد", "مرورگر اسناد انجمن", terminalBody)); err != nil {
		return err
	}

	for _, d := range docs {
		desc := "سند «" + d.Title + "» از " + groupMetaFor(d.Group).Title + " در کتابخانه اسناد SACE"
		if err := write(out, strings.TrimPrefix(d.Route, "/")+"index.html", shell(base, siteURL, d.Route, "docs", d.Title, desc, docPage(base, d))); err != nil {
			return err
		}
	}
	docsBody := docsPage(base, docs)
	if err := write(out, "docs/index.html", shell(base, siteURL, "/docs/", "docs", "کتابخانه اسناد", "کتابخانه اسناد SACE: منشور، طرح‌ها، عملیات، پژوهش و نقشه راه", docsBody)); err != nil {
		return err
	}

	// /roadmap/ is the four-year spine first (primary), sideways second
	// (secondary layer), and the 90-day operations plan last. Reading the spine
	// from Markdown keeps one source of truth with 07-roadmap/README.md.
	roadmapBody := roadmapPage(
		docMarkdown(string(spine), "07-roadmap", "README", base),
		docMarkdown(string(sideways), "07-roadmap", "sideways", base),
		docMarkdown(string(opsPlan), "00-governance", "90-day-roadmap", base),
	)
	if err := write(out, "roadmap/index.html", shell(base, siteURL, "/roadmap/", "roadmap", "نقشه راه", "نقشه چهارساله و مسیرهای فرعی", roadmapBody)); err != nil {
		return err
	}

	// /plan/ renders the curriculum graph itself. The roadmap page above stays
	// the human-written spine; this one cannot disagree with the track data
	// because it IS the track data.
	if err := write(out, "plan/index.html", shell(base, siteURL, "/plan/", "plan", "برنامه چهارساله", "ترتیب مسیرها، پیش‌نیازها و خروجی هر سال", planPage(curr, base))); err != nil {
		return err
	}

	// /workshops/ - vote-ready catalogue: paths x workshops x proposed events.
	// The four newest roadmaps (QPU, BIO, IOTR, HWP) are the "new paths" row,
	// chosen by code so a renamed slug fails a test instead of disappearing.
	var newPathCards strings.Builder
	for _, p := range Paths {
		switch p.Code {
		case "QPU", "BIO", "IOTR", "HWP":
			newPathCards.WriteString(card(p, base))
		}
	}
	var workshopDocs strings.Builder
	workshopDocCount := 0
	for _, d := range docs {
		if d.Group != "02-workshops" {
			continue
		}
		workshopDocCount++
		workshopDocs.WriteString(`<a class="doc-link" href="` + esc(href(base, d.Route)) + `"><span>` + esc(d.Group+"/"+d.Slug) + `</span><b>` + esc(d.Title) + `</b><i>خواندن ←</i></a>`)
	}
	type idea struct{ Title, Format, Band, Why string }
	ideas := []idea{
		{"کارگاه ساخت عامل هوش مصنوعی", "کارگاه ۲ روزه", "میانی", "عامل با ابزار، مرز ایمنی و گزارش خطا؛ خروجی: عامل کوچک با ارزیابی."},
		{"بوت‌کمپ خودمیزبانی سرویس", "بوت‌کمپ ۲ روزه", "مبتدی تا میانی", "سرویس خودمیزبان با پایش و یک restore واقعی؛ بکاپ بدون تمرین معتبر نیست."},
		{"بوتکمپ کوانتوم با شبیه‌ساز", "بوت‌کمپ ۳ روزه", "مبتدی با ریاضی پایه", "بدون QPU و بدون هزینه؛ خروجی هر تیم یک نوت‌بوک بازتولیدپذیر."},
		{"پل نمونه تا داده", "سری کارگاه مشترک", "مبتدی تا میانی", "کار با داده آزاد زیست‌شناسی و تبدیل آن به گزارش؛ بدون تجهیزات گران."},
		{"مبانی داده برای رشته‌های دیگر", "کارگاه یک‌روزه", "مبتدی", "خواندن، پاک‌سازی و نمودار داده آزاد؛ بدون پیش‌نیاز ریاضی."},
		{"ساخت بدون هزینه با شبیه‌ساز", "سری ۴ جلسه‌ای", "مبتدی", "از مرورگر و ابزار آزاد تا یک خروجی کوچک؛ بدون خرید قطعه."},
		{"AI برای گردش‌کار پژوهش", "کارگاه یک‌روزه", "همه سطوح", "از جست‌وجوی ادبیات تا ارزیابی خروجی؛ با ابزارهای آزاد."},
		{"امنیت خط لوله و زنجیره تامین", "کارگاه ۲ روزه", "میانی تا پیشرفته", "SBOM، امضای بسته، CI امن؛ روی مخزن واقعی."},
		{"داده شهر و محیط", "رویداد داده‌باز", "میانی", "داده آزاد شهری شیراز؛ تحلیل و داشبورد عمومی."},
		{"وب مقاوم و آفلاین", "کارگاه یک‌روزه", "مبتدی", "سایت/سرویس مستقل، کش و کار بدون اینترنت پایدار."},
		{"حاکمیت داده و حریم خصوصی", "نشست تخصصی", "میانی", "رضایت، گمنام‌سازی و مرز پژوهش؛ مناسب هر پروژه‌ای که با داده مردم کار می‌کند."},
		{"شبکه کوچک واقعی", "کارگاه عملی", "مبتدی تا میانی", "از شبیه‌ساز تا روتر خانه/خوابگاه با مجوز."},
		{"انگلیسی فنی در کار واقعی", "سری ۶ جلسه‌ای", "همه سطوح", "Issue، review و ارایه؛ خروجی: یک PR مستندشده."},
		{"مهارت مطالعه مقاله", "کارگاه ۳ جلسه‌ای", "مبتدی", "خواندن ساختاریافته، ارزیابی شواهد و خلاصه یک‌صفحه‌ای."},
	}
	var ideaRows strings.Builder
	for i, it := range ideas {
		ideaRows.WriteString(fmt.Sprintf(`<tr><td>%s</td><td>%s</td><td>%s</td><td>%s</td><td>%s</td></tr>`, faNum(i+1), esc(it.Title), esc(it.Format), esc(it.Band), esc(it.Why)))
	}
	workshopBody := workshopsPage(base, newPathCards.String(), ideaRows.String(), workshopDocs.String(), faNum(workshopDocCount), faNum(len(ideas)))
	if err := write(out, "workshops/index.html", shell(base, siteURL, "/workshops/", "workshops", "کارگاه‌ها و رای‌گیری", "کاتالوگ آماده رای‌گیری کارگاه‌ها، رویدادها و مسیرهای تازه SACE", workshopBody)); err != nil {
		return err
	}

	bootcampBody := bootcampPage(base)
	if err := write(out, "bootcamp/index.html", shell(base, siteURL, "/bootcamp/", "bootcamp", "بوت‌کمپ‌ها", faNum(len(essentialBootcamps)+len(extraBootcamps))+" بوت‌کمپ پیشنهادی SACE: پنج ضروری و ده میان‌رشته‌ای، تخصصی، هنری و پرطرفدار با اجرای آنلاین و حضوری", bootcampBody)); err != nil {
		return err
	}

	notFound := notFoundPage(base)
	if err := write(out, "404.html", shell(base, siteURL, "/404.html", "", "صفحه پیدا نشد", "صفحه موردنظر پیدا نشد", notFound)); err != nil {
		return err
	}

	urls := []string{
		siteURL + "/", siteURL + "/programs/", siteURL + "/docs/", siteURL + "/roadmap/",
		siteURL + "/plan/", siteURL + "/quiz/", siteURL + "/workshops/", siteURL + "/bootcamp/",
	}
	for _, p := range Paths {
		urls = append(urls, siteURL+"/programs/"+p.Slug+"/")
	}
	for _, d := range docs {
		urls = append(urls, siteURL+d.Route)
	}
	sort.Strings(urls)
	var sm strings.Builder
	sm.WriteString(`<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
	for _, u := range urls {
		sm.WriteString("<url><loc>" + esc(u) + "</loc></url>")
	}
	sm.WriteString("</urlset>")
	if err := write(out, "sitemap.xml", sm.String()); err != nil {
		return err
	}
	if err := write(out, "robots.txt", "User-agent: *\nAllow: /\nSitemap: "+strings.TrimRight(siteURL, "/")+"/sitemap.xml\n"); err != nil {
		return err
	}
	return nil
}

// faNorm maps Arabic yeh/kaf and removes bidi/ZWNJ marks so "هوش مصنوعي" and
// "هوش‌مصنوعی" match the same card. The client script applies the same rules.
var faNorm = strings.NewReplacer("ي", "ی", "ك", "ک", "\u200c", " ", "\u200d", "", "\u200e", "", "\u200f", "")

func searchTokens(query string) []string {
	return strings.Fields(faNorm.Replace(strings.ToLower(query)))
}

func SearchHTML(query string) string {
	tokens := searchTokens(query)
	var b strings.Builder
	for _, p := range Paths {
		bk, bl := band(p)
		haystack := faNorm.Replace(strings.ToLower(strings.Join([]string{p.Code, p.Category, p.Title, p.Description, p.Level, bk, bl, catOf[p.Code]}, " ")))
		ok := true
		for _, tok := range tokens {
			if !strings.Contains(haystack, tok) {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		b.WriteString(card(p, ""))
	}
	if b.Len() == 0 {
		return `<p class="empty">نتیجه‌ای پیدا نشد. عبارت دیگری را امتحان کنید.</p>`
	}
	return b.String()
}
