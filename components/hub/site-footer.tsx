import Link from "next/link";

const WZ_URL = "https://shaiinarab.github.io/zand-ce-event-workshop-zero/index.html";
const BC_URL = "https://shaiinarab.github.io/zand-ce-event-bootcraft/";
const CRYPTO_URL = "https://shaiinarab.github.io/zand-ce-roadmap-web3/";

export function SiteFooter() {
  return (
    <footer className="mt-auto border-t border-[#123A3F]/10 bg-[#F1E9D8] no-print">
      <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-x-8 gap-y-3 px-5 py-8 text-xs text-[#7A7060]">
        <p>ساخته‌شده توسط دانشجوها، برای دانشجوها — آبان ۱۴۰۵</p>
        <nav aria-label="پیوندهای بیرونی" className="flex flex-wrap gap-x-6 gap-y-2">
          <a
            href={WZ_URL}
            target="_blank"
            rel="noopener noreferrer"
            className="hover:text-[#123A3F]"
          >
            کارگاه صفر ↗
          </a>
          <a
            href={BC_URL}
            target="_blank"
            rel="noopener noreferrer"
            className="hover:text-[#123A3F]"
          >
            بوت‌کرفت ↗
          </a>
          <a href={CRYPTO_URL} target="_blank" rel="noopener noreferrer" className="hover:text-[#123A3F]">
            آخرین قطرات هایپ ↗
          </a>
          <Link href="/docs/" className="hover:text-[#123A3F]">
            سندهای انجمن
          </Link>
          <span className="hub-mono">ZAND CE HUB / V0.2</span>
        </nav>
      </div>
    </footer>
  );
}
