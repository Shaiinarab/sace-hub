package site

import (
	"fmt"
	"strings"
)

type bootcamp struct {
	Code, Kind, Title, For, Duration, Outcome, Tools, Online, InPerson string
}

var essentialBootcamps = []bootcamp{
	{"B01", "ضروری", "پایه برنامه‌نویسی و ابزار: Python + Git", "تازه‌واردهای همه رشته‌ها؛ بدون پیش‌نیاز", "۸ جلسه ۹۰ دقیقه‌ای — ۴ هفته", "یک ابزار خط فرمان کوچک روی GitHub با README و تست ساده", "Python، VS Code، Git، GitHub", "جلسه زنده هفتگی + ضبط + بسته آفلاین + بازخورد تمرین‌ها در GitHub", "آزمایشگاه رایانه، دو جلسه در هفته، کار دونفره؛ با بسته آفلاین اگر اینترنت قطع شد"},
	{"B02", "ضروری", "داده، SQL و داشبورد", "هر رشته‌ای که با داده کار می‌کند؛ مبتدی", "۶ جلسه ۹۰ دقیقه‌ای", "گزارش و داشبورد کوچک از یک داده باز با SQL و Python", "SQLite یا DuckDB، Python، Jupyter، صفحه‌گسترده", "جلسه زنده + نوت‌بوک مشترک + داده نمونه + تمرین هفتگی با بازخورد", "آزمایشگاه رایانه؛ کار گروهی ۲ تا ۳ نفره روی داده باز شیراز"},
	{"B03", "ضروری", "وب کوچک و سرویس آفلاین‌پذیر", "مبتدی، از هر رشته", "۸ جلسه ۹۰ دقیقه‌ای — ۴ هفته", "یک وب‌سایت یا ابزار کوچک که آفلاین هم باز می‌شود و روی میزبان آزاد منتشر شده", "HTML، CSS، JavaScript، htmx، Git", "قالب مخزن در GitHub + جلسه زنده + بازخورد نوشتاری", "آزمایشگاه رایانه؛ ساخت گروهی یک صفحه واقعی؛ دستگاه شخصی یا آزمایشگاه"},
	{"B04", "ضروری", "سواد هوش مصنوعی و کاربرد روزمره", "همه دانشجویان؛ بدون پیش‌نیاز فنی", "۶ جلسه ۹۰ دقیقه‌ای", "یک گردش‌کار کوچک با ابزار هوش مصنوعی، همراه با ارزیابی دقت، محدودیت و نکات حریم خصوصی", "ابزارهای رایگان در دسترس + Python + مدل کوچک محلی (اختیاری)", "جلسه زنده + تمرین در مرورگر + بسته آفلاین و ضبط جلسه", "کارگاه رایانه؛ تمرین گروهی «از پرسش تا ارزیابی» با داور همتا"},
	{"B05", "ضروری", "پژوهش، نوشتن و ارایه", "همه رشته‌ها؛ مبتدی", "۶ جلسه ۹۰ دقیقه‌ای", "خلاصه یک‌صفحه‌ای پژوهش + ارایه ۵ دقیقه‌ای + مخزن بازتولیدپذیر", "Zotero، Markdown، GitHub", "کوهورت ناهمزمان + پرسش‌وپاسخ زنده + بازخورد نوشتاری", "کارگاه و تمرین ارایه حضوری با داور همتا"},
}

var extraBootcamps = []bootcamp{
	{"X01", "میان‌رشته‌ای", "هوش فارسی و زبان‌شناسی محاسباتی", "زبان و ادبیات فارسی و انگلیسی، مترجمی، ادبیات نمایشی، کامپیوتر", "۶ جلسه ۹۰ دقیقه‌ای", "پیکره کوچک متنی + دموی تحلیل یا ارزیابی ترجمه با مجوز داده", "Python، نوت‌بوک، کتابخانه‌های آزاد پردازش زبان", "جلسه زنده + مخزن مشترک + داده نمونه مجاز", "کارگاه مشترک زبان و کامپیوتر؛ تیم دونفره یک زبان، یک فنی"},
	{"X02", "میان‌رشته‌ای", "تحلیل داده‌های ورزشی و عملکرد انسان", "علوم ورزشی، تربیت بدنی، فیزیولوژی ورزشی، کامپیوتر", "۶ جلسه ۹۰ دقیقه‌ای", "داشبورد کوچک از داده آزاد یا حسگر گوشی، همراه با گزارش محدودیت‌ها", "Python، صفحه‌گسترده، داده آزاد، حسگر گوشی (اختیاری)", "داده نمونه + جلسه زنده + کار گروهی مجازی", "آزمایشگاه یا سالن با رضایت و رعایت ایمنی؛ تمرین اندازه‌گیری ساده"},
	{"X03", "میان‌رشته‌ای · تخصصی", "فناوری مالی و هوش تجاری", "حسابداری، مدیریت، مالی، صنایع، کامپیوتر", "۶ جلسه ۹۰ دقیقه‌ای", "تحلیل داده کسب‌وکار یا صورت مالی + داشبورد + یادداشت یافته‌ها (بدون توصیه سرمایه‌گذاری)", "صفحه‌گسترده، SQL، Python (اختیاری)", "داده نمونه + کارگاه زنده + بازخورد هفتگی", "کارگاه مشترک با دانشجویان حسابداری و مدیریت در آزمایشگاه"},
	{"X04", "میان‌رشته‌ای", "GIS و دوقلوی دیجیتال شهری", "شهرسازی، عمران، معماری، ماشین‌های ریلی، کامپیوتر", "۶ جلسه ۹۰ دقیقه‌ای", "نقشه یا داشبورد تعاملی از یک محدوده کوچک با داده آزاد", "QGIS، Python، داده مکانی آزاد", "نصب QGIS + داده نمونه + جلسه زنده", "آزمایشگاه؛ کار روی محدوده واقعی با مجوز داده"},
	{"X05", "میان‌رشته‌ای", "هوش مصنوعی آموزشی: ساخت مربی", "علوم تربیتی، روان‌شناسی، آموزش زبان، کامپیوتر", "۶ جلسه ۹۰ دقیقه‌ای", "دستیار آموزشی کوچک با محتوای محدود و ارزیابی بازخورد؛ بدون ادعای جایگزینی استاد", "Markdown، RAG ساده با ابزار آزاد یا نسخه رایگان", "کارگاه زنده + مخزن مشترک + تمرین طراحی آموزشی", "کارگاه طراحی آموزشی + آزمایشگاه رایانه"},
	{"X06", "میان‌رشته‌ای · طراحی", "تجربه کاربری، تعامل انسان و رایانه، دسترس‌پذیری", "روان‌شناسی، معماری، علوم تربیتی، حقوق، کامپیوتر", "۵ جلسه ۹۰ دقیقه‌ای", "نمونه اولیه قابل آزمون + گزارش آزمون کاربردپذیری با ۳ کاربر", "Figma (رایگان)، HTML/CSS، ابزار آزاد بررسی دسترس‌پذیری", "کارگاه زنده + آزمون از راه دور با رضایت کاربر", "اتاق مصاحبه یا آزمایشگاه؛ آزمون حضوری با کاربر"},
	{"X07", "هنری · پرطرفدار", "هنر مولد و کد خلاق", "همه رشته‌ها؛ مبتدی", "۴ جلسه ۹۰ دقیقه‌ای", "یک اثر تصویری یا تعاملی در مرورگر با کد باز", "p5.js، Canvas، مرورگر", "ادیتور مرورگری + جلسه ضبط‌شده + گالری آنلاین", "کارگاه هنری با پروژکتور؛ نمایشگاه کوچک در جلسه آخر"},
	{"X08", "هنری · پرطرفدار", "بازی‌سازی و روایت تعاملی", "داستان، هنر، کامپیوتر؛ مبتدی", "۴ جلسه + یک آخر هفته", "یک بازی کوچک یا داستان تعاملی با Godot", "Godot، Krita یا GIMP، مرورگر", "قالب پروژه + جم آنلاین آخر هفته", "جم آخر هفته در آزمایشگاه رایانه"},
	{"X09", "هنری", "ویدیو، صدا و مستندسازی خلاق", "همه رشته‌ها؛ مبتدی", "۴ جلسه ۹۰ دقیقه‌ای", "یک ویدیو یا پادکست ۳ تا ۵ دقیقه‌ای با زیرنویس و مجوز محتوا", "OBS، Kdenlive، Audacity", "تمرین با گوشی + ابزار آزاد + جلسه نقد برخط", "استودیوی کوچک یا کلاس با میکروفن و نور؛ نیاز به تجهیزات پایه"},
	{"X10", "تخصصی · پرطرفدار", "عامل‌های هوش مصنوعی (AI Agents)", "کامپیوتر و علاقه‌مندان فنی با پایه Python", "۵ جلسه ۹۰ دقیقه‌ای", "عامل کوچک با ابزار محدود، گزارش خطا و ارزیابی؛ بدون اتصال به داده شخصی", "Python، مدل آزاد یا رایگان در دسترس، مدل محلی کوچک (اختیاری)", "جلسه زنده + آزمایشگاه مجازی + مخزن قالب", "آزمایشگاه رایانه؛ تمرین تیمی"},
}

func bootcampCard(b bootcamp) string {
	return fmt.Sprintf(`<article class="path-card static" data-bootcamp data-kind="%s"><div class="card-top"><span class="code">%s</span><span class="status">%s</span></div><h3>%s</h3><p class="muted"><b>مخاطب:</b> %s</p><p class="muted"><b>مدت:</b> %s</p><p class="muted"><b>خروجی:</b> %s</p><p class="muted"><b>ابزار:</b> %s</p><p class="note"><b>آنلاین:</b> %s</p><p class="note"><b>حضوری (در صورت امکان):</b> %s</p></article>`,
		esc(b.Kind), esc(b.Code), esc(b.Kind), esc(b.Title), esc(b.For), esc(b.Duration), esc(b.Outcome), esc(b.Tools), esc(b.Online), esc(b.InPerson))
}

// bootcampKinds derives the filter chips and their counts from the Kind field
// of every bootcamp, so a new kind of bootcamp gets a chip without a second
// list to maintain.
func bootcampKinds() []struct {
	Kind  string
	Count int
} {
	var kinds []struct {
		Kind  string
		Count int
	}
	seen := map[string]int{}
	for _, list := range [][]bootcamp{essentialBootcamps, extraBootcamps} {
		for _, b := range list {
			for _, part := range strings.Split(b.Kind, "·") {
				k := strings.TrimSpace(part)
				if k == "" {
					continue
				}
				if _, ok := seen[k]; !ok {
					seen[k] = 0
					kinds = append(kinds, struct {
						Kind  string
						Count int
					}{k, 0})
				}
			}
		}
	}
	for i := range kinds {
		for _, list := range [][]bootcamp{essentialBootcamps, extraBootcamps} {
			for _, b := range list {
				for _, part := range strings.Split(b.Kind, "·") {
					if strings.TrimSpace(part) == kinds[i].Kind {
						kinds[i].Count++
						break
					}
				}
			}
		}
	}
	return kinds
}

func bootcampPage(base string) string {
	total := len(essentialBootcamps) + len(extraBootcamps)
	nEssential := faNum(len(essentialBootcamps))
	nExtra := faNum(len(extraBootcamps))
	nTotal := faNum(total)

	var essential, extra strings.Builder
	for _, b := range essentialBootcamps {
		essential.WriteString(bootcampCard(b))
	}
	for _, b := range extraBootcamps {
		extra.WriteString(bootcampCard(b))
	}

	var chips strings.Builder
	chips.WriteString(`<div class="chips" role="group" aria-label="فیلتر نوع بوت‌کمپ"><span class="chips-label">نوع:</span>`)
	chips.WriteString(`<button type="button" class="chip" data-bc-kind="all" aria-pressed="true">همه <span class="chip-count">` + nTotal + `</span></button>`)
	for _, k := range bootcampKinds() {
		chips.WriteString(`<button type="button" class="chip" data-bc-kind="` + esc(k.Kind) + `" aria-pressed="false">` + esc(k.Kind) + ` <span class="chip-count">` + faNum(k.Count) + `</span></button>`)
	}
	chips.WriteString(`</div>`)

	return `<section class="page-hero">` +
		`<p class="eyebrow">پیشنهاد، نه تقویم</p><h1>بوت‌کمپ‌ها</h1>` +
		`<p class="hero-lead">` + nTotal + ` بوت‌کمپ پیشنهادی: ` + nEssential + ` بوت‌کمپ ضروری برای شروع، و ` + nExtra + ` بوت‌کمپ میان‌رشته‌ای، تخصصی، هنری و پرطرفدار. همه با ابزار آزاد و بدون پیش‌نیاز پولی. هر بوت‌کمپ دو حالت اجرا دارد: آنلاین (پیش‌فرض) و حضوری (در صورت تامین فضا و حداقل ۱۲ نفر).</p>` +
		`<p><a class="button primary" href="` + base + `/workshops/">رای و پیشنهاد در کارگاه‌ها <span aria-hidden="true">←</span></a> <a class="button ghost" href="` + base + `/docs/02-workshops/bootcamps/">سند کامل بوت‌کمپ‌ها</a></p>` +
		`</section>` +
		`<section class="section">` +
		`<div class="section-head"><h2>شب‌ساخت ۲ — بوت‌کمپ شبانه مهندسی نرم‌افزار</h2></div>` +
		`<p class="section-note">ده شب ساخت + یک شب‌نمایش، ۱۹:۰۰–۲۲:۰۰، دونفره؛ هسته مشترک از نقشه راه کارگاه ساخت نرم‌افزار و سه کارگاه موازی (هوش مصنوعی، لینوکس، امنیت و CTF) در بلوک B شب‌های ۳، ۵، ۷ و ۹. سایت جداگانه دارد:</p>` +
		`<div class="sace-links">` +
		`<a class="sace-link" href="https://shaiinarab.github.io/sace-event-bootcamp-nights/"><b>سایت شب‌ساخت ۲ — برنامه کامل ده شب</b><span>برنامه هر شب، کارگاه‌های موازی، تقویم دو دور، روبریک شب‌نمایش و ثبت‌نام.</span></a>` +
		`</div>` +
		`</section>` +
		`<section class="section">` +
		`<div class="section-head"><h2>دو حالت اجرا، یک سرفصل</h2></div>` +
		`<div class="sace-links">` +
		`<div class="sace-link"><b>آنلاین — پیش‌فرض</b><span>جلسه زنده + ضبط + بسته آفلاین + تمرین و بازخورد در GitHub یا فرم. بدون پیش‌نیاز پولی و بدون نصب سنگین؛ برای هر بوت‌کمپ از هر شهر و با اینترنت ضعیف هم قابل پیگیری است.</span></div>` +
		`<div class="sace-link"><b>حضوری — در صورت امکان</b><span>اگر سالن یا آزمایشگاه تایید شود و حداقل ۱۲ نفر ثبت‌نام کنند: همان سرفصل، همان خروجی، جلسه‌های کوتاه‌تر و کار دونفره. دستگاه شخصی یا آزمایشگاه؛ بسته آفلاین برای قطعی برق و اینترنت.</span></div>` +
		`</div>` +
		`<p class="section-note">حضوری شاخه جدا نیست: اگر فضا یا حداقل ۱۲ نفر آماده نشود، همان بوت‌کمپ آنلاین برگزار می‌شود و خروجی‌اش همان است.</p>` +
		`</section>` +
		`<section class="section" data-bc-filter>` +
		`<div class="section-head"><h2>فیلتر بوت‌کمپ‌ها</h2></div>` +
		chips.String() +
		`<p class="result-count" id="bc-count" role="status" aria-live="polite">` + nTotal + ` بوت‌کمپ از ` + nTotal + ` بوت‌کمپ</p>` +
		`<div class="section-head bc-head"><h2>` + nEssential + ` بوت‌کمپ ضروری</h2><span class="muted">شروع مشترک</span></div>` +
		`<p class="section-note bc-note">پایه‌های مشترک برای هر دانشجوی کامپیوتر و هر تازه‌واردی که می‌خواهد با داده و فناوری کار کند. ترتیب پیشنهادی: B01، B02، B03، B04، B05.</p>` +
		`<div class="path-grid" data-bc-grid="essential">` + essential.String() + `</div>` +
		`<div class="section-head bc-head"><h2>` + nExtra + ` بوت‌کمپ میان‌رشته‌ای، تخصصی، هنری و پرطرفدار</h2></div>` +
		`<p class="section-note bc-note">برای دانشجویانی که می‌خواهند توان فنی را به رشته خودشان وصل کنند یا یک حوزه جذاب را امتحان کنند. هیچ‌کدام پیش‌نیاز پولی ندارد؛ چند مورد ابزار حضوری لازم دارد که در همان کارت گفته شده است.</p>` +
		`<div class="path-grid" data-bc-grid="extra">` + extra.String() + `</div>` +
		`<p class="empty" id="bc-empty" hidden>بوت‌کمپی با این نوع پیدا نشد؛ فیلتر را روی «همه» بگذار.</p>` +
		`</section>` +
		`<section class="section">` +
		`<div class="section-head"><h2>چطور اجرا می‌شود</h2></div>` +
		`<div class="sace-links">` +
		`<div class="sace-link"><b>پیشنهاد، نه تقویم</b><span>این فهرست ظرفیتی است که آماده‌سازی‌اش را داریم؛ تاریخ و اجرا پس از رای و تایید فضا اعلام می‌شود.</span></div>` +
		`<div class="sace-link"><b>رای در GitHub</b><span>هر بوت‌کمپ یک issue دارد؛ 👍 یعنی «این را برگزار کن». رای در سایت ذخیره نمی‌شود.</span></div>` +
		`<div class="sace-link"><b>بدون داده شخصی</b><span>ثبت‌نام با فرم و فایل محلی انجام می‌شود؛ هیچ داده دانشجویی در پایگاه داده ذخیره نمی‌شود.</span></div>` +
		`</div>` +
		`</section>`
}
