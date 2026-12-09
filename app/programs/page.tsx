import type { Metadata } from "next";
import Link from "next/link";
import { getGroupsWithDocs, hrefFor } from "@/lib/content";
import { GATHERINGS_1405, WORKSHOPS_1405 } from "@/lib/programme";

export const metadata: Metadata = {
  title: "کارگاه‌ها و آیین‌های آذر و دی",
  description:
    "پنج کارگاه فراسرفصل و چهار آیین هفتگی انجمن مهندسی کامپیوتر زند در آذر و دی ۱۴۰۵؛ با تاریخ، پیش‌نیاز، خروجی و طرح کامل هر جلسه.",
};

export default function ProgramsPage() {
  const workshopsGroup = getGroupsWithDocs().find((group) => group.id === "workshops");
  const docsBySlug = new Map((workshopsGroup?.docs ?? []).map((doc) => [doc.slug, doc]));

  return (
    <div className="mx-auto max-w-6xl px-5 py-14">
      <header className="max-w-3xl">
        <p className="hub-mono mb-2 text-xs tracking-[0.3em] text-[#123A3F]">
          ZAND CE / PROGRAMME 1405
        </p>
        <h1 className="text-3xl font-black leading-[1.4] md:text-4xl">
          پنج کارگاه، چهار آیین؛ آذر و دی.
        </h1>
        <p className="mt-4 text-sm leading-8 text-[#4A4437]">
          این‌ها <strong className="text-[#191713]">فراسرفصل</strong> هستند، نه جایگزین
          سرفصل رسمی. سرفصل وزارت علوم تعیین می‌کند چه چیزی مدرک می‌دهد؛ ما تعیین می‌کنیم
          با آن مدرک چه کاری می‌شود کرد. کارگاه‌ها پنجشنبه‌هاست — آخرین روز کاری هفته —
          و آیین‌ها بین‌شان، تا کسی دو تعهد هم‌پوشان نگیرد.
        </p>
      </header>

      <div className="mt-6 flex flex-wrap items-center gap-3">
        <span className="stamp">تاریخ‌ها پیشنهادی</span>
        <p className="text-xs leading-6 text-[#7A7060]">
          تثبیت نهایی با شوراست؛ هر تغییر همین‌جا به‌روز می‌شود، نه در گروه پیام‌رسان.
        </p>
      </div>

      <section aria-labelledby="workshops" className="mt-12">
        <h2 id="workshops" className="text-xl font-black">
          کارگاه‌ها
        </h2>
        <ol className="mt-5 divide-y divide-[#123A3F]/10 rounded-xl border border-[#123A3F]/15 bg-[#FFFDF7]">
          {WORKSHOPS_1405.map((workshop) => {
            const doc = workshop.doc ? docsBySlug.get(workshop.doc) : undefined;
            return (
              <li
                key={workshop.code}
                id={workshop.code.toLowerCase()}
                className="scroll-mt-24 p-5 sm:p-6"
              >
                <div className="grid gap-3 sm:grid-cols-[6rem_1fr] sm:gap-6">
                  <div className="hub-mono text-[11px] leading-6 text-[#123A3F]">
                    <span className="block text-sm font-bold">{workshop.date}</span>
                    <span className="block text-[#7A7060]">{workshop.iso}</span>
                    <span className="mt-2 block text-[#7A7060]">{workshop.code}</span>
                  </div>
                  <div>
                    <h3 className="text-base font-bold leading-7">{workshop.title}</h3>
                    <p className="mt-1 text-sm leading-7 text-[#4A4437]">{workshop.note}</p>

                    <dl className="mt-4 grid gap-x-6 gap-y-2 text-xs leading-6 sm:grid-cols-3">
                      <div>
                        <dt className="text-[#7A7060]">مدت</dt>
                        <dd className="text-[#191713]">{workshop.duration}</dd>
                      </div>
                      <div>
                        <dt className="text-[#7A7060]">پیش‌نیاز</dt>
                        <dd className="text-[#191713]">{workshop.prereq}</dd>
                      </div>
                      <div>
                        <dt className="text-[#7A7060]">خروجی</dt>
                        <dd className="text-[#191713]">{workshop.output}</dd>
                      </div>
                    </dl>

                    {doc ? (
                      <Link
                        href={hrefFor(doc)}
                        className="mt-4 inline-flex items-center gap-2 text-sm font-bold text-[#123A3F] hover:underline"
                      >
                        طرح کامل کارگاه
                        <span aria-hidden>→</span>
                        <span className="hub-mono text-[10px] text-[#7A7060]">
                          {doc.minutes} MIN
                        </span>
                      </Link>
                    ) : (
                      <span className="mt-4 inline-flex text-xs text-[#7A7060]">
                        طرح کامل هنوز منتشر نشده
                      </span>
                    )}
                  </div>
                </div>
              </li>
            );
          })}
        </ol>
      </section>

      <section aria-labelledby="gatherings" className="mt-14">
        <h2 id="gatherings" className="text-xl font-black">
          آیین‌های هفتگی
        </h2>
        <p className="mt-3 max-w-2xl text-sm leading-7 text-[#4A4437]">
          کارگاه مهارت می‌دهد؛ آیین عادت می‌سازد. رایگان، بدون ثبت‌نام قبلی و بدون
          اسلاید. کسی برای نیامدن جریمه نمی‌شود و کسی مجبور نیست چیزی ارائه کند.
        </p>
        <div className="mt-5 grid gap-4 sm:grid-cols-2">
          {GATHERINGS_1405.map((gathering) => (
            <article
              key={gathering.code}
              className="rounded-xl border border-[#123A3F]/15 bg-[#F1E9D8] p-5"
            >
              <div className="flex items-center justify-between gap-3">
                <p className="hub-mono text-[10px] tracking-[0.25em] text-[#7A7060]">
                  {gathering.code} / {gathering.day}
                </p>
                <span className="hub-mono text-[11px] text-[#123A3F]">{gathering.time}</span>
              </div>
              <h3 className="mt-3 text-sm font-bold">{gathering.format}</h3>
              <p className="mt-2 text-xs leading-6 text-[#4A4437]">{gathering.note}</p>
            </article>
          ))}
        </div>
      </section>

      <section aria-labelledby="all-docs" className="mt-14">
        <div className="flex flex-wrap items-end justify-between gap-3">
          <h2 id="all-docs" className="text-xl font-black">
            همهٔ طرح‌های کارگاه
          </h2>
          <Link href="/docs/#workshops" className="text-xs font-bold text-[#123A3F] hover:underline">
            دیدن در بخش سندها →
          </Link>
        </div>
        <ul className="mt-5 grid gap-3 md:grid-cols-2">
          {(workshopsGroup?.docs ?? []).map((doc) => (
            <li key={doc.slug}>
              <Link
                href={hrefFor(doc)}
                className="card-hover group flex h-full flex-col rounded-lg border border-[#123A3F]/15 bg-[#FFFDF7] p-4"
              >
                <div className="flex items-center justify-between gap-3">
                  <span className="hub-mono text-[10px] text-[#7A7060]">{doc.slug}</span>
                  <span className="hub-mono text-[10px] text-[#7A7060]">{doc.minutes} MIN</span>
                </div>
                <h3 className="mt-2 text-sm font-bold leading-6 group-hover:text-[#123A3F]">
                  {doc.title}
                </h3>
                <p className="mt-1.5 line-clamp-2 text-xs leading-6 text-[#4A4437]">
                  {doc.excerpt}
                </p>
              </Link>
            </li>
          ))}
        </ul>
      </section>

      <p className="mt-12 rounded-lg border border-[#123A3F]/15 bg-[#F1E9D8] p-4 text-xs leading-6 text-[#7A7060]">
        قاعدهٔ ترتیب: هر کارگاه فقط به پیش‌نیاز خودش وابسته است. W9، W10 و W13 هیچ
        پیش‌نیازی ندارند؛ W11 بعد از رویداد ۶ (مهندسی نرم‌افزار) و W12 بعد از رویداد ۵
        (داده) معنا پیدا می‌کنند.
      </p>
    </div>
  );
}
