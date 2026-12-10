import Link from "next/link";
import { JoinForm } from "@/components/hub/join-form";
import { asset } from "@/lib/base";
import { getGroupsWithDocs, getRoadmap, getStats } from "@/lib/content";
import { GATHERINGS_1405, WORKSHOPS_1405 } from "@/lib/programme";

const WZ_URL = "https://shaiinarab.github.io/zand-ce-event-workshop-zero/index.html";
const BC_URL = "https://shaiinarab.github.io/zand-ce-event-bootcraft/";
const CRYPTO_URL = "https://shaiinarab.github.io/zand-ce-roadmap-web3/";

const BOOT_LINES = [
  { n: "01", sys: "POWER ON", fa: "هویت مشترک — یک نام، یک زبان بصری" },
  { n: "02", sys: "FIRMWARE", fa: "منشور و شورا — تصمیم می‌گیرد چه چیزی بوت شود" },
  { n: "03", sys: "BOOT MANAGER", fa: "همین پورتال — مسیریابی به برنامه‌ها و سندها" },
  { n: "04", sys: "KERNEL + INITRAMFS", fa: "سه برنامه مستقل — هسته اجرایی" },
  { n: "05", sys: "USER SPACE", fa: "دیوار خروجی، منتورها، پادکست" },
];

const PROGRAMS = [
  {
    code: "WZ",
    tag: "AI APPLIED LAB",
    title: "کارگاه صفر",
    desc: "آزمایشگاه کاربردی هوش مصنوعی؛ یک هسته مشترک و سه مسیر تخصصی برای آفرینش دیجیتال، توسعه نرم‌افزار و پژوهش. هر جلسه با یک خروجی قابل بررسی تمام می‌شود.",
    meta: ["هسته مشترک F1 · F2", "۳ مسیر تخصصی", "۱۶ کارگاه"],
    status: { label: "پیشنهاد آماده · پایلوت در انتظار تأیید", live: false },
    href: WZ_URL,
    cta: "ورود به کارگاه صفر",
  },
  {
    code: "BC",
    tag: "SYSTEMS WORKSHOP",
    title: "بوت‌کرفت",
    desc: "از فشردن Power تا کنترل کامل سیستم؛ سه ایستگاه عملی روی فریم‌ور، نصب و بازیابی. قانون طلایی: اول Snapshot، بعد آزمایش.",
    meta: ["۳ ایستگاه آزمایشگاهی", "سیاست ایمنی ۶ بندی", "۱۰ تا ۱۶ نفر در هر گروه"],
    status: { label: "محتوا آماده · اجرا نیازمند تأیید", live: false },
    href: BC_URL,
    cta: "ورود به بوت‌کرفت",
  },
  {
    code: "CRYPTO",
    tag: "BLOCKCHAIN / DEFI LAB",
    title: "آخرین قطرات هایپ ارز دیجیتال",
    desc: "بلاکچین را بعد از فروکش‌کردن هیجان بررسی کن: از اجماع و تراکنش تا DeFi، استخرهای نقدینگی و خواندن داده‌های آن‌چین؛ بدون اتصال کیف پول و بدون سیگنال معاملاتی.",
    meta: ["۲٫۵ ساعت: بنیاد بلاکچین", "۳ ساعت: DeFi و اقتصاد پروتکل", "۲ ساعت اختیاری: هوشمندی آن‌چین"],
    status: { label: "محتوای آموزشی آماده", live: false },
    href: "/programs/crypto-hype/",
    cta: "جزئیات مسیر و تمرین‌ها",
  },
  {
    code: "NEXT",
    tag: "ROADMAP SLOT",
    title: "جایگاه برنامه بعدی",
    desc: "پادکست «خارج از سرفصل» و حلقه‌های منتورینگ فارغ‌التحصیلان؛ طبق نقشه راه ۹۰ روزه، فقط پس از ارزیابی پایلوت و تأیید شورا فعال می‌شود. اینجا جای خالی را صادقانه نگه می‌داریم.",
    meta: ["پادکست پایلوت", "۲ تا ۳ حلقه منتورینگ", "درس‌آموخته‌ها در دیوار خروجی"],
    status: { label: "در انتظار شورا", live: false },
    href: null,
    cta: null,
  },
];

const WALL = [
  { kind: "پوستر", title: "پوستر رویداد علمی دانشگاه", from: "خروجی C1 کارگاه صفر" },
  { kind: "ویدیو", title: "ویدیوی ۳۰ ثانیه‌ای معرفی پروژه", from: "خروجی C4 کارگاه صفر" },
  { kind: "گزارش", title: "گزارش آزمایش قابل تکرار روی داده", from: "خروجی R3 کارگاه صفر" },
  { kind: "لاگ", title: "گزارش Incident بازیابی بوت", from: "ایستگاه D بوت‌کرفت" },
];

export default function HubPage() {
  const groups = getGroupsWithDocs();
  const stats = getStats();
  const roadmap = getRoadmap().slice(0, 3);

  return (
    <>
      {/* ---------- hero: boot sequence ---------- */}
      <section className="relative overflow-hidden border-b border-[#123A3F]/10">
        <div aria-hidden className="grid-bg absolute inset-0" />
        <div aria-hidden className="scan absolute inset-0" />
        <div className="relative mx-auto grid max-w-6xl gap-10 px-5 py-16 md:grid-cols-2 md:items-center md:py-24">
          <div>
            <p className="hub-mono mb-4 text-xs tracking-[0.3em] text-[#123A3F]">
              ZAND CE / PROGRAM HUB — 002
            </p>
            <h1 className="text-4xl font-black leading-[1.3] md:text-5xl">
              سه مسیر عملی؛
              <br />
              یک درگاه مشترک.
            </h1>
            <p className="mt-5 max-w-xl text-base leading-8 text-[#4A4437]">
              ما یک انجمن دانشجویی‌ایم، نه یک واحد اداری. سه تجربهٔ عملی داریم که هر
              کدام با یک خروجی قابل بررسی تمام می‌شود، نه با اسلاید. برای آذر و دی
              پنج کارگاه تازه و چهار آیین هفتگی اضافه کرده‌ایم — با تاریخ، همان‌جا
              زیر همین صفحه، تا مجبور نباشی از گروه پیام‌رسان سراغشان را بگیری.
            </p>
            <div className="mt-8 flex flex-wrap gap-3">
              <a
                href={WZ_URL}
                target="_blank"
                rel="noopener noreferrer"
                className="rounded-md bg-[#123A3F] px-5 py-3 text-sm font-bold text-[#F1E9D8] transition-transform hover:scale-[1.02]"
              >
                مسیر هوش مصنوعی — کارگاه صفر
              </a>
              <a
                href={BC_URL}
                target="_blank"
                rel="noopener noreferrer"
                className="rounded-md border border-[#123A3F]/40 px-5 py-3 text-sm font-bold text-[#123A3F] transition-colors hover:bg-[#123A3F]/10"
              >
                مسیر سیستم‌ها — بوت‌کرفت
              </a>
              <Link
                href="/programs/crypto-hype/"
                className="rounded-md border border-[#123A3F]/30 px-5 py-3 text-sm font-bold text-[#191713] transition-colors hover:border-[#123A3F] hover:bg-[#123A3F]/10"
              >
                مسیر بلاکچین — آخرین قطرات هایپ
              </Link>
              <Link
                href="/docs/"
                className="rounded-md px-5 py-3 text-sm text-[#4A4437] underline-offset-4 hover:text-[#191713] hover:underline"
              >
                بسته کامل سندها
              </Link>
            </div>

            <dl className="mt-10 grid max-w-lg grid-cols-2 gap-3 sm:grid-cols-4">
              {[
                { k: "سند", v: stats.docs },
                { k: "حوزه", v: stats.groups },
                { k: "دروازه", v: stats.gates },
                { k: "تصمیم ثبت‌شده", v: stats.decisions },
              ].map((item) => (
                <div
                  key={item.k}
                  className="rounded-lg border border-[#123A3F]/15 bg-[#F1E9D8] px-3 py-2.5"
                >
                  <dt className="text-[11px] text-[#7A7060]">{item.k}</dt>
                  <dd className="hub-mono mt-0.5 text-xl font-bold text-[#123A3F]">
                    {item.v}
                  </dd>
                </div>
              ))}
            </dl>
          </div>

          {/* boot log */}
          <div
            dir="ltr"
            className="rounded-xl border border-[#123A3F]/20 bg-[#F1E9D8] p-5 font-mono text-[13px] leading-7 shadow-[0_20px_60px_-25px_rgba(25,23,19,0.16)]"
          >
            <p className="text-[#7A7060]">root@zand-ce:~$ boot --chain --verbose</p>
            {BOOT_LINES.map((line, i) => (
              <p key={line.n} className={`text-[#4A4437] bootline bootline-${i + 1}`}>
                <span className="text-[#123A3F]">[{line.n}]</span> {line.sys}
                <span className="text-[#7A7060]"> → </span>
                <span className="text-[#191713]">{line.fa}</span>
              </p>
            ))}
            <p className="mt-2 text-[#123A3F] bootline bootline-5">
              status: chain understood <span className="boot-caret" aria-hidden />
            </p>
          </div>
        </div>
      </section>

      {/* ---------- programs ---------- */}
      <section id="programs" className="mx-auto max-w-6xl px-5 py-16">
        <p className="hub-mono mb-2 text-xs tracking-[0.3em] text-[#123A3F]">01 / PROGRAMS</p>
        <h2 className="text-2xl font-black md:text-3xl">
          سه برنامه اجرایی؛ یک جایگاه آینده صادقانه.
        </h2>
        <p className="mt-3 max-w-2xl text-sm leading-7 text-[#4A4437]">
          سه مسیر مستقل با خروجی‌های مشخص در دسترس‌اند. برنامه‌های آینده فقط پس از
          تعیین مسئول، مجوز و حداقل پشتیبانی به این فهرست اضافه می‌شوند.
        </p>
        <div className="mt-8 grid gap-5 sm:grid-cols-2 xl:grid-cols-4">
          {PROGRAMS.map((program) => (
            <article
              key={program.code}
              className="card-hover flex flex-col rounded-xl border border-[#123A3F]/15 bg-[#FFFDF7] p-6"
            >
              <div className="flex items-center justify-between gap-3">
                <span className="hub-mono text-[11px] tracking-[0.25em] text-[#7A7060]">
                  {program.tag}
                </span>
                <span
                  className={`rounded-full px-2.5 py-1 text-[11px] font-bold ${
                    program.status.live
                      ? "bg-[#123A3F]/15 text-[#123A3F]"
                      : "border border-[#7A7060]/40 text-[#7A7060]"
                  }`}
                >
                  {program.status.label}
                </span>
              </div>
              <h3 className="mt-4 text-xl font-black">{program.title}</h3>
              <p className="mt-3 flex-1 text-sm leading-7 text-[#4A4437]">{program.desc}</p>
              <ul className="mt-4 space-y-1.5 text-[13px] text-[#4A4437]">
                {program.meta.map((item) => (
                  <li key={item} className="flex items-center gap-2">
                    <span aria-hidden className="text-[#123A3F]">
                      ▪
                    </span>
                    {item}
                  </li>
                ))}
              </ul>
              {program.href ? (
                program.href === "/programs/crypto-hype/" ? (
                  <Link
                    href={program.href}
                    className="mt-6 inline-flex items-center gap-2 text-sm font-bold text-[#123A3F] hover:underline"
                  >
                    {program.cta}
                    <span aria-hidden>→</span>
                  </Link>
                ) : (
                  <a
                    href={program.href}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="mt-6 inline-flex items-center gap-2 text-sm font-bold text-[#123A3F] hover:underline"
                  >
                    {program.cta}
                    <span aria-hidden>↗</span>
                  </a>
                )
              ) : (
                <span className="mt-6 inline-flex items-center gap-2 text-sm text-[#7A7060]">
                  پس از تأیید شورا لینک می‌گیرد
                </span>
              )}
            </article>
          ))}
        </div>
      </section>

      {/* ---------- boot chain ---------- */}
      <section id="bootchain" className="border-y border-[#123A3F]/10 bg-[#F1E9D8]">
        <div className="mx-auto max-w-6xl px-5 py-16">
          <p className="hub-mono mb-2 text-xs tracking-[0.3em] text-[#123A3F]">
            02 / BOOT_SEQUENCE.LOG
          </p>
          <h2 className="text-2xl font-black md:text-3xl">اکوسیستم هم مثل کامپیوتر بوت می‌شود.</h2>
          <p className="mt-3 max-w-2xl text-sm leading-7 text-[#4A4437]">
            اگر جایی گیر کرد، همان‌جا عیب‌یابی کن که زنجیره قطع شده؛ بقیه مراحل خودشان
            بازیابی می‌شوند.
          </p>
          <ol className="mt-10 grid gap-4 md:grid-cols-5">
            {BOOT_LINES.map((line) => (
              <li
                key={line.n}
                className="rounded-lg border border-[#123A3F]/15 bg-[#FFFDF7] p-4"
              >
                <p className="hub-mono text-[10px] tracking-[0.2em] text-[#123A3F]">
                  {line.n} / {line.sys}
                </p>
                <p className="mt-2 text-sm font-bold leading-6">{line.fa}</p>
              </li>
            ))}
          </ol>
        </div>
      </section>

      {/* ---------- system map ---------- */}
      <section id="system-map" className="mx-auto max-w-6xl px-5 py-16">
        <p className="hub-mono mb-2 text-xs tracking-[0.3em] text-[#123A3F]">03 / SYSTEM MAP</p>
        <h2 className="text-2xl font-black md:text-3xl">هفت حوزه، یک بسته قابل اجرا.</h2>
        <p className="mt-3 max-w-2xl text-sm leading-7 text-[#4A4437]">
          هر سند همین‌جاست؛ بدون پوشه‌گشتن. شمارنده‌ها از خود فایل‌ها خوانده می‌شوند، نه از
          یک متن بازاریابی.
        </p>
        <div className="mt-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {groups.map((group) => (
            <Link
              key={group.id}
              href={`/docs/#${group.id}`}
              className="card-hover group rounded-xl border border-[#123A3F]/15 bg-[#FFFDF7] p-5"
            >
              <div className="flex items-center justify-between">
                <span aria-hidden className="text-2xl text-[#123A3F]">
                  {group.glyph}
                </span>
                <span className="hub-mono text-[10px] tracking-widest text-[#7A7060]">
                  {group.en}
                </span>
              </div>
              <h3 className="mt-4 text-base font-black group-hover:text-[#123A3F]">
                {group.label}
              </h3>
              <p className="mt-2 text-xs leading-6 text-[#4A4437]">{group.blurb}</p>
              <p className="hub-mono mt-4 text-[11px] text-[#7A7060]">
                {String(group.docs.length).padStart(2, "0")} DOCS →
              </p>
            </Link>
          ))}
          <Link
            href="/terminal/"
            className="card-hover group flex flex-col justify-between rounded-xl border border-[#123A3F]/30 bg-[#F1E9D8] p-5"
          >
            <span aria-hidden className="hub-mono text-lg text-[#123A3F]">
              :~$
            </span>
            <div>
              <h3 className="mt-4 text-base font-black text-[#123A3F]">ترمینال پورتال</h3>
              <p className="mt-2 text-xs leading-6 text-[#4A4437]">
                با `ls` و `open` بین سندها حرکت کن؛ بدون ماوس.
              </p>
              <p className="hub-mono mt-4 text-[11px] text-[#123A3F]">LAUNCH →</p>
            </div>
          </Link>
        </div>
      </section>

      {/* ---------- playbook + terminal ---------- */}
      <section className="border-y border-[#123A3F]/10 bg-[#F1E9D8]">
        <div className="mx-auto grid max-w-6xl gap-8 px-5 py-16 md:grid-cols-2">
          <div className="rounded-xl border border-[#123A3F]/20 bg-[#FFFDF7] p-7">
            <p className="hub-mono mb-3 text-xs tracking-[0.3em] text-[#123A3F]">
              04 / CREATIVE PLAYBOOK
            </p>
            <h2 className="text-2xl font-black">پلی‌بوک خلاقیت، همین‌جا.</h2>
            <p className="mt-3 text-sm leading-7 text-[#4A4437]">
              نسخه PDF پلی‌بوک Zand CE همراه جلد و دارایی‌های بصری در مخزن است تا کارگاه‌ها
              با یک هویت واحد اجرا شوند، نه با اسلایدهای پراکنده.
            </p>
            <div className="mt-6 flex flex-wrap gap-3">
              <a
                href={asset("/Zand-CE-Creative-Playbook.pdf")}
                target="_blank"
                rel="noopener noreferrer"
                className="rounded-md bg-[#123A3F] px-4 py-2.5 text-sm font-bold text-[#F1E9D8]"
              >
                دریافت PDF
              </a>
              <a
                href={asset("/playbook-cover.html")}
                target="_blank"
                rel="noopener noreferrer"
                className="rounded-md border border-[#123A3F]/40 px-4 py-2.5 text-sm font-bold text-[#123A3F]"
              >
                دیدن جلد
              </a>
            </div>
          </div>
          <div className="rounded-xl border border-[#123A3F]/20 bg-[#F1E9D8] p-7">
            <p className="hub-mono mb-3 text-xs tracking-[0.3em] text-[#123A3F]">
              05 / OPERATOR MODE
            </p>
            <h2 className="text-2xl font-black">پورتال را از ترمینال بگرد.</h2>
            <p className="mt-3 text-sm leading-7 text-[#4A4437]">
              یک ترمینال محلی و بدون شبکه: `ls` حوزه‌ها را می‌آورد، `open` سند را باز
              می‌کند و `status` شمارنده‌های زنده را نشان می‌دهد.
            </p>
            <div className="hub-mono mt-6 rounded-lg border border-[#123A3F]/20 bg-[#F7F2E6] p-4 text-[12px] leading-7 text-[#4A4437]">
              <p>
                <span className="text-[#123A3F]">:~$</span> ls governance
              </p>
              <p className="text-[#7A7060]">01. charter-draft — منشور پیشنهادی</p>
              <p className="text-[#7A7060]">02. roles — نقش‌ها و مسئولیت‌ها</p>
              <p>
                <span className="text-[#123A3F]">:~$</span> open charter-draft
              </p>
            </div>
            <Link
              href="/terminal/"
              className="mt-6 inline-flex items-center gap-2 text-sm font-bold text-[#123A3F] hover:underline"
            >
              باز کردن ترمینال کامل <span aria-hidden>→</span>
            </Link>
          </div>
        </div>
      </section>

      {/* ---------- output wall ---------- */}
      <section id="wall" className="mx-auto max-w-6xl px-5 py-16">
        <p className="hub-mono mb-2 text-xs tracking-[0.3em] text-[#123A3F]">06 / OUTPUT WALL</p>
        <h2 className="text-2xl font-black md:text-3xl">هر جلسه، یک ساخته.</h2>
        <p className="mt-3 max-w-2xl text-sm leading-7 text-[#4A4437]">
          این چهار کارت، نمونه اول دیوار خروجی‌اند؛ بعد از پایلوت، همین بخش با خروجی‌های
          واقعی دانشجوها پر می‌شود و لینک هر کارت به اثر اصلی می‌رود.
        </p>
        <div className="mt-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {WALL.map((item) => (
            <article
              key={item.title}
              className="card-hover rounded-lg border border-[#123A3F]/15 bg-[#FFFDF7] p-5"
            >
              <span className="hub-mono inline-block rounded bg-[#123A3F]/10 px-2 py-0.5 text-[10px] tracking-widest text-[#123A3F]">
                {item.kind}
              </span>
              <h3 className="mt-3 text-sm font-bold leading-6">{item.title}</h3>
              <p className="mt-2 text-xs text-[#7A7060]">{item.from}</p>
            </article>
          ))}
        </div>
      </section>

      {/* ---------- calendar ---------- */}
      <section id="calendar" className="border-t border-[#123A3F]/10 bg-[#F1E9D8]">
        <div className="mx-auto max-w-6xl px-5 py-16">
          <p className="hub-mono mb-2 text-xs tracking-[0.3em] text-[#123A3F]">07 / CALENDAR</p>
          <h2 className="text-2xl font-black md:text-3xl">
            آذر و دی: پنج کارگاه، چهار آیین هفتگی.
          </h2>
          <p className="mt-3 max-w-2xl text-sm leading-7 text-[#4A4437]">
            کارگاه‌ها پنجشنبه‌ها برگزار می‌شوند — آخرین روز کاری هفته — و آیین‌ها
            بین‌شان نفس می‌گیرند تا کسی دو تعهد هم‌پوشان نگیرد. تاریخ‌ها پیشنهادی‌اند
            تا شورا تثبیتشان کند؛ هر تغییر همین‌جا به‌روز می‌شود، نه در چت.
          </p>

          <div className="programme-grid mt-8">
            <div className="rounded-xl border border-[#123A3F]/15 bg-[#FFFDF7] p-5">
              <div className="flex items-center justify-between gap-3">
                <p className="hub-mono text-[11px] tracking-[0.25em] text-[#7A7060]">
                  WORKSHOPS / W9—W13
                </p>
                <span className="stamp">پیشنهادی</span>
              </div>
              <ol className="mt-4 divide-y divide-[#123A3F]/10">
                {WORKSHOPS_1405.map((workshop) => (
                  <li
                    key={workshop.code}
                    className="grid gap-1 py-3 sm:grid-cols-[5.5rem_1fr] sm:gap-4"
                  >
                    <div className="hub-mono text-[11px] leading-6 text-[#123A3F]">
                      <span className="block text-[13px] font-bold">{workshop.date}</span>
                      <span className="block text-[#7A7060]">{workshop.iso}</span>
                    </div>
                    <div>
                      <p className="text-sm font-bold leading-6">
                        <span className="hub-mono me-2 text-[10px] tracking-widest text-[#7A7060]">
                          {workshop.code}
                        </span>
                        {workshop.title}
                      </p>
                      <p className="mt-1 text-xs leading-6 text-[#4A4437]">{workshop.note}</p>
                    </div>
                  </li>
                ))}
              </ol>
            </div>

            <div className="rounded-xl border border-[#123A3F]/15 bg-[#F7F2E6] p-5">
              <div className="flex items-center justify-between gap-3">
                <p className="hub-mono text-[11px] tracking-[0.25em] text-[#7A7060]">
                  WEEKLY / G1—G4
                </p>
                <span className="stamp stamp-muted">هر هفته</span>
              </div>
              <ul className="mt-4 space-y-3">
                {GATHERINGS_1405.map((gathering) => (
                  <li key={gathering.code} className="datum-row">
                    <span className="datum-key">{gathering.day}</span>
                    <span className="text-sm font-bold">{gathering.format}</span>
                    <span className="hub-mono text-[11px] text-[#4A4437]">
                      {gathering.time}
                    </span>
                    <span className="col-span-3 text-xs leading-6 text-[#7A7060]">
                      {gathering.note}
                    </span>
                  </li>
                ))}
              </ul>
              <p className="mt-5 text-xs leading-6 text-[#7A7060]">
                آیین‌ها جای آزمون نیستند: کسی برای نیامدن جریمه نمی‌شود و کسی مجبور
                نیست چیزی ارائه کند.
              </p>
            </div>
          </div>

          <p className="hub-mono mt-10 text-[11px] tracking-[0.25em] text-[#7A7060]">
            GATES / 90-DAY ROADMAP
          </p>
          <div className="mt-3 space-y-3">
            {roadmap.map((gate) => (
              <div
                key={gate.range}
                className="flex flex-col gap-1 rounded-lg border border-[#123A3F]/15 bg-[#FFFDF7] p-4 sm:flex-row sm:items-center sm:gap-5"
              >
                <span className="hub-mono w-28 shrink-0 text-xs tracking-[0.2em] text-[#123A3F]">
                  {gate.range}
                </span>
                <span className="flex-1 text-sm font-bold">{gate.priority}</span>
                <span className="text-xs text-[#7A7060]">{gate.gate}</span>
              </div>
            ))}
          </div>
          <p className="mt-4 text-xs leading-6 text-[#7A7060]">
            مطابق قاعده توقف در نقشه راه انجمن: اگر مسئول، مجوز یا حداقل پشتیبانی فراهم
            نباشد، فعالیت عقب می‌افتد، نه اینکه بد اجرا شود.
          </p>
          <Link
            href="/roadmap/"
            className="mt-5 inline-flex text-sm font-bold text-[#123A3F] hover:underline"
          >
            دیدن کل نقشه راه ۹۰ روزه →
          </Link>
        </div>
      </section>

      {/* ---------- join ---------- */}
      <section id="join" className="mx-auto max-w-4xl px-5 py-16">
        <p className="hub-mono mb-2 text-xs tracking-[0.3em] text-[#123A3F]">08 / JOIN</p>
        <h2 className="text-2xl font-black md:text-3xl">یک فرم برای همه برنامه‌ها.</h2>
        <p className="mt-3 text-sm leading-7 text-[#4A4437]">
          فقط سه چیز می‌خواهیم: اسم، یک راه تماس، و اینکه کدام مسیر کنجکاوت کرده. اگر
          دستگاهت آماده نیست، از همان اول بدانیم تا دستگاه جایگزین برنامه‌ریزی شود.
        </p>
        <div className="mt-8">
          <JoinForm />
        </div>
      </section>
    </>
  );
}
