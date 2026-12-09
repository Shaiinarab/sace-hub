import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { CopyLink } from "@/components/hub/copy-link";
import { ScrollProgress } from "@/components/hub/scroll-progress";
import {
  getAllDocs,
  getDoc,
  getGroup,
  getNeighbors,
  hrefFor,
  renderMarkdown,
} from "@/lib/content";

type Params = { slug: string[] };

export function generateStaticParams(): Params[] {
  return getAllDocs().map((doc) => ({ slug: [doc.group, doc.slug] }));
}

export async function generateMetadata({
  params,
}: {
  params: Promise<Params>;
}): Promise<Metadata> {
  const { slug } = await params;
  const doc = getDoc(slug[0], slug[1]);
  if (!doc) return { title: "سند پیدا نشد" };
  return {
    title: doc.title,
    description: doc.excerpt,
    openGraph: { title: doc.title, description: doc.excerpt },
  };
}

export default async function DocPage({ params }: { params: Promise<Params> }) {
  const { slug } = await params;
  const doc = getDoc(slug[0], slug[1]);
  if (!doc) notFound();

  const group = getGroup(doc.group);
  const { prev, next } = getNeighbors(doc);
  const { html, headings } = renderMarkdown(doc.markdown);

  return (
    <>
      <ScrollProgress />
      <div className="mx-auto max-w-6xl px-5 py-10">
        <nav aria-label="مسیر" className="mb-6 flex flex-wrap items-center gap-2 text-xs text-[#7A7060]">
          <Link href="/" className="hover:text-[#123A3F]">
            خانه
          </Link>
          <span aria-hidden>/</span>
          <Link href="/docs/" className="hover:text-[#123A3F]">
            سندها
          </Link>
          <span aria-hidden>/</span>
          <Link href={`/docs/#${doc.group}`} className="hover:text-[#123A3F]">
            {group?.label}
          </Link>
          <span aria-hidden>/</span>
          <span className="hub-mono text-[#4A4437]">{doc.slug}</span>
        </nav>

        <div className="grid gap-10 lg:grid-cols-[minmax(0,1fr)_16rem]">
          <article>
            <header className="border-b border-[#123A3F]/15 pb-6">
              <p className="hub-mono text-[10px] tracking-[0.3em] text-[#123A3F]">
                {group?.en} / {doc.slug.toUpperCase()}
              </p>
              <h1 className="mt-3 text-3xl font-black leading-tight md:text-4xl">
                {doc.title}
              </h1>
              <div className="mt-4 flex flex-wrap items-center gap-3 text-xs text-[#7A7060]">
                <span className="hub-mono">{doc.minutes} MIN READ</span>
                <span aria-hidden>·</span>
                <span className="hub-mono">{doc.words} WORDS</span>
                <span aria-hidden>·</span>
                <span className="hub-mono" dir="ltr">
                  {doc.file}
                </span>
                <CopyLink className="ms-auto" />
              </div>
            </header>

            <div
              className="prose-hub mt-8"
              dangerouslySetInnerHTML={{ __html: html }}
            />

            <nav
              aria-label="سندهای قبلی و بعدی"
              className="mt-12 grid gap-3 border-t border-[#123A3F]/15 pt-6 sm:grid-cols-2"
            >
              {prev ? (
                <Link
                  href={hrefFor(prev)}
                  className="card-hover rounded-lg border border-[#123A3F]/15 bg-[#FFFDF7] p-4"
                >
                  <p className="text-[10px] text-[#7A7060]">قبلی</p>
                  <p className="mt-1 text-sm font-bold">{prev.title}</p>
                </Link>
              ) : (
                <span />
              )}
              {next ? (
                <Link
                  href={hrefFor(next)}
                  className="card-hover rounded-lg border border-[#123A3F]/15 bg-[#FFFDF7] p-4 sm:text-end"
                >
                  <p className="text-[10px] text-[#7A7060]">بعدی</p>
                  <p className="mt-1 text-sm font-bold">{next.title}</p>
                </Link>
              ) : (
                <span />
              )}
            </nav>
          </article>

          <aside className="no-print lg:sticky lg:top-24 lg:self-start">
            {headings.length > 0 && (
              <nav
                aria-label="فهرست بخش‌ها"
                className="rounded-xl border border-[#123A3F]/15 bg-[#F1E9D8] p-4"
              >
                <p className="hub-mono mb-3 text-[10px] tracking-[0.25em] text-[#7A7060]">
                  ON THIS PAGE
                </p>
                <ul className="space-y-1.5 text-xs leading-6">
                  {headings.map((heading) => (
                    <li
                      key={heading.id}
                      className={heading.level === 3 ? "ps-3" : ""}
                    >
                      <a
                        href={`#${heading.id}`}
                        className="text-[#4A4437] hover:text-[#123A3F]"
                      >
                        {heading.text}
                      </a>
                    </li>
                  ))}
                </ul>
              </nav>
            )}
            <div className="mt-4 rounded-xl border border-[#123A3F]/15 bg-[#F1E9D8] p-4 text-xs leading-6 text-[#7A7060]">
              <p className="mb-2 font-bold text-[#4A4437]">یادآوری انتشار</p>
              <p>
                محتوای این مخزن پیش‌نویس است. نقل از آن باید وضعیت «تأییدنشده» را حفظ
                کند. داده شخصی و رضایت‌نامه‌ها جای دیگری نگه‌داری می‌شوند.
              </p>
              <Link
                href="/docs/operations/privacy-and-ai/"
                className="mt-3 inline-block font-bold text-[#123A3F] hover:underline"
              >
                سیاست داده و AI →
              </Link>
            </div>
          </aside>
        </div>
      </div>
    </>
  );
}
