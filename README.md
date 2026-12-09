# SACE — Scientific Association of Computer Engineering

**درگاه مستقل مسیرهای یادگیری و پروژه‌های انجمن علمی مهندسی کامپیوتر**

[وب‌سایت](https://shaiinarab.github.io/zand-ce-association/) · [کاتالوگ مسیرها](https://shaiinarab.github.io/zand-ce-association/programs/) · [کتابخانه اسناد](https://shaiinarab.github.io/zand-ce-association/docs/) · [نقشه راه](https://shaiinarab.github.io/zand-ce-association/roadmap/) · [تقویم شمسی](https://shaiinarab.github.io/SACE-calendar/)

> این پروژه یک درگاه مستقل دانشجویی است و نماینده هیچ مؤسسه آموزشی یا انجمن رسمی دیگری نیست. مسیرها و همکاری‌ها پیشنهادی‌اند؛ هرگونه همکاری بین‌انجمنی یا استفاده از فضای دانشگاهی نیازمند توافق جداگانه است. انتشار سایت به‌معنی وابستگی به ACM/IEEE یا تصویب نهادی نیست.

## مدل اجرای مشترک: دانشجویی + استاد مشاور

همه مسیرها و کارگاه‌ها از یک الگوی منعطف استفاده می‌کنند: تعداد و طول نشست‌ها با ظرفیت واقعی و نیاز هر ماژول تنظیم می‌شود؛ هیچ تعداد هفته یا جلسه‌ای شرط تکمیل نیست. جلسه گروهی استاد مشاور با تناوب مورد توافق برگزار می‌شود. دانشجویان هماهنگی، محتوای جلسه، تسهیل‌گری و بازبینی همتا را اداره می‌کنند؛ استاد مشاور روی کیفیت علمی و گره‌های مهم تمرکز می‌کند.

هدف ۱۰۰ شرکت‌کننده برای هر کارگاه به‌صورت مجموع نوبت‌های ترم تعریف می‌شود، نه حضور هم‌زمان. کمتر از ۲۰ رایانه، تیم رسمی زیر ۵ نفر، بودجه صفر، تجهیزات ناقص و محل نامشخص در طراحی لحاظ شده‌اند. هیچ ظرفیت، سالن یا تجهیزی تا زمان تأیید، موجود فرض نمی‌شود.

مرجع جزئیات، مدل نقش‌ها، نمونه زمان‌بندی، ظرفیت‌سنجی و منابع پژوهشی: [چارچوب برنامه‌ریزی پویا](06-research/program-planning.md).

## هویت و همکاری

SACE در این مخزن به معنی Scientific Association of Computer Engineering است. این یک درگاه مستقل یادگیری و همکاری دانشجویی است و نماینده هیچ مؤسسه آموزشی یا انجمن دیگری نیست. همکاری با انجمن‌های روان‌شناسی، علوم تربیتی، مدیریت، حقوق و حسابداری در سطح پیشنهاد و طراحی مسیر است؛ اعلام همکاری رسمی فقط پس از توافق نمایندگان مجاز است.

## مسیرهای همکاری میان‌رشته‌ای

- **روان‌شناسی و علوم تربیتی:** پژوهش UX، رفتار دیجیتال، طراحی یادگیری و ارزیابی تجربه کاربر؛ در همکاری با مسیر Cyberpsychology.
- **مدیریت:** راهبرد، محصول، بازار، مدل کسب‌وکار و عملیات.
- **حقوق:** قرارداد، حریم خصوصی، مالکیت فکری، حقوق مصرف‌کننده و مقررات.
- **حسابداری:** دفترکل، تطبیق تراکنش، گزارش‌گری، کنترل داخلی و مالیات.

این‌ها محورهای پیشنهادی برای طراحی مشترک‌اند؛ تا توافق مسئولان، همکاری رسمی محسوب نمی‌شوند.

## معماری

- **Go:** مولد سایت استاتیک، خواندن محتوای Markdown، تولید صفحات و API جست‌وجوی Vercel.
- **htmx 4:** تعامل تدریجی و دریافت نتایج جست‌وجو از endpoint.
- **TypeScript:** بهبودهای سمت مرورگر.
- **GitHub Pages:** میزبانی رایگان خروجی استاتیک در `dist/`.
- **Vercel:** انتشار خروجی استاتیک به‌همراه Go Function برای جست‌وجوی سروری.

محتوای اصلی فقط یک‌بار در فایل‌های Markdown نگه‌داری می‌شود. `cmd/export` همان محتوا را برای GitHub Pages و Vercel به HTML تبدیل می‌کند. در GitHub Pages، جست‌وجو با TypeScript در مرورگر انجام می‌شود؛ در Vercel، htmx می‌تواند از API جست‌وجوی Go استفاده کند.

## شروع محلی

نیازمندی‌ها: نسخه Go و Node.js مطابق workflow و فایل‌های پیکربندی پروژه.

```bash
go mod download
npm run check
npm run typecheck
npm run build
```

پیش‌نمایش خروجی استاتیک:

```bash
go run ./cmd/export -out dist
python3 -m http.server 8080 --directory dist
```

## مسیرهای یادگیری

۱. هوش مصنوعی و خلاقیت دیجیتال — [Workshop Zero](https://shaiinarab.github.io/workshop-zero/)  
۲. سیستم‌عامل و زیرساخت — [Bootcraft](https://shaiinarab.github.io/bootcraft-workshops/)  
۳. وب۳ و DeFi — [Web3 Roadmap](https://shaiinarab.github.io/web3-roadmap/)  
۴. مهندسی نرم‌افزار و برنامه‌نویسی  
۵. بازی‌سازی و تجربه تعاملی  
۶. اینترنت اشیا و سیستم‌های نهفته  
۷. روباتیک و سامانه‌های خودمختار  
۸. امنیت سایبری و دفاع دیجیتال  
۹. رقابت‌های فتح پرچم (CTF) — [CTF Roadmap](https://shaiinarab.github.io/ctf-roadmap/)  
۱۰. شبکه و زیرساخت  
۱۱. پژوهش آکادمیک و مقاله‌نویسی — [Researcher](https://shaiinarab.github.io/zand-researcher/)  
۱۲. انگلیسی تخصصی مهندسی کامپیوتر — [CE English](https://shaiinarab.github.io/ce-english/)
۱۳. مالی کمی — [Quant Roadmap](https://shaiinarab.github.io/Quant-roadmap/)
۱۴. فین‌تک و استارتاپ — [FinTech Roadmap](https://shaiinarab.github.io/Fintech-roadmap/)  
۱۵. پژوهش و توسعه فناوری — [RTD Roadmap](https://shaiinarab.github.io/rtd-roadmap/)  
۱۶. روان‌شناسی سایبری و UX — [Cyberpsychology Roadmap](https://shaiinarab.github.io/cyberpsycology-roadmap/)
۱۷. مدیریت محصول، بازار و عملیات — [مسیر تخصصی مدیریت](docs/06-research/interdisciplinary-management.md)  
۱۸. حقوق فناوری، داده و خدمات مالی — [مسیر تخصصی حقوق](docs/06-research/interdisciplinary-law.md)  
۱۹. حسابداری، دفترکل و کنترل مالی — [مسیر تخصصی حسابداری](docs/06-research/interdisciplinary-accounting.md)

پروژه‌های مستقل، مرجع اجرایی و چرخه انتشار خود را حفظ می‌کنند. پورتال مرکزی مسیر کشف و دسترسی مشترک را فراهم می‌کند. معماری شایستگی‌ها، پیش‌نیازها و پروژه‌های میان‌رشته‌ای در [معماری یادگیری مشترک](06-research/learning-architecture.md) تعریف شده است.

## منابع آزاد برای طراحی مسیر

- [OSSU Computer Science](https://github.com/ossu/computer-science)
- [Teach Yourself Computer Science](https://teachyourselfcs.com/)
- [MIT Missing Semester](https://missing.csail.mit.edu/)
- [OpenLearn](https://www.open.edu/openlearn/)
- [Awesome Lists](https://github.com/sindresorhus/awesome)

این منابع برای الهام و پیوند دادن به مطالب اصلی هستند؛ محتوای آن‌ها بدون بررسی مجوز بازنشر نمی‌شود.

## ایمنی، حریم خصوصی و مشارکت

- اطلاعات اعضا، شماره تماس، رضایت‌نامه‌ها و داده شخصی را در مخزن عمومی قرار ندهید.
- هیچ فرم عضویت یا ثبت‌نامی در این نسخه داده شخصی را ارسال یا ذخیره نمی‌کند.
- برای تصویر و صدای اشخاص، رضایت و مجوز لازم است.
- آزمون‌های امنیتی و CTF فقط در آزمایشگاه ایزوله یا هدف دارای مجوز صریح انجام می‌شوند.
- فعالیت فاقد مسئول، مجوز یا حداقل پشتیبانی متوقف یا به تعویق می‌افتد.
- پیشنهادها را از طریق [GitHub Issues](https://github.com/Shaiinarab/zand-ce-association/issues) ثبت کنید؛ کلید، رمز یا داده خصوصی منتشر نکنید.

## ساختار اصلی

- `00-governance` تا `06-research`: محتوای مرجع Markdown.
- `cmd/export`: تولید خروجی HTML ایستا.
- `internal/site`: مدل مسیرها و رندر صفحات.
- `api/search.go`: endpoint جست‌وجوی Vercel با Go.
- `web/static`: CSS و TypeScript.
- `dist`: خروجی تولیدی، خارج از Git.

## مجوز

مجوز و حقوق محتوای شخص ثالث باید برای هر دارایی جداگانه بررسی شود. این مخزن مجوز استفاده از آثار متعلق به دیگران را اعطا نمی‌کند.
