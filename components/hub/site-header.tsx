"use client";

import Link from "next/link";
import { useState } from "react";

const NAV = [
  { href: "/#programs", label: "برنامه‌ها" },
  { href: "/programs/", label: "کارگاه‌ها و آیین‌ها" },
  { href: "/#calendar", label: "تقویم آذر و دی" },
  { href: "/#bootchain", label: "زنجیره بوت" },
  { href: "/docs/", label: "سندها" },
  { href: "/roadmap/", label: "نقشه راه" },
  { href: "/terminal/", label: "ترمینال" },
  { href: "/#join", label: "عضویت" },
];

export function SiteHeader() {
  const [menuOpen, setMenuOpen] = useState(false);

  function closeMenu() {
    setMenuOpen(false);
  }

  return (
    <header className="sticky top-0 z-40 border-b border-[#123A3F]/15 bg-[#F7F2E6]/95 backdrop-blur no-print">
      <div className="mx-auto flex max-w-6xl flex-wrap items-center gap-x-6 gap-y-2 px-5 py-3">
        <Link href="/" onClick={closeMenu} className="flex items-center gap-3" aria-label="خانه انجمن">
          <span
            aria-hidden
            className="hub-mono rounded border border-[#123A3F]/40 px-2 py-0.5 text-xs text-[#123A3F]"
          >
            ZAND/CE
          </span>
          <span className="text-sm font-bold">انجمن مهندسی کامپیوتر زند</span>
        </Link>

        <nav
          aria-label="ناوبری اصلی"
          className="ms-auto hidden items-center gap-x-5 gap-y-1 text-sm text-[#4A4437] md:flex"
        >
          {NAV.map((item) => (
            <Link
              key={item.href}
              href={item.href}
              className="transition-colors hover:text-[#123A3F]"
            >
              {item.label}
            </Link>
          ))}
          <span className="hub-mono inline-flex items-center gap-2 rounded bg-[#F1E9D8] px-2 py-1 text-[10px] tracking-widest text-[#7A7060]">
            <span className="live-dot inline-block h-1.5 w-1.5 rounded-full bg-[#123A3F]" />
            FALL 2026
          </span>
        </nav>

        <button
          type="button"
          className="ms-auto inline-flex min-h-10 items-center gap-2 rounded-md border border-[#123A3F]/25 px-3 text-xs font-bold text-[#191713] hover:border-[#123A3F] md:hidden"
          aria-expanded={menuOpen}
          aria-controls="mobile-site-nav"
          onClick={() => setMenuOpen((open) => !open)}
        >
          <span aria-hidden className="text-[#123A3F]">{menuOpen ? "×" : "☰"}</span>
          {menuOpen ? "بستن منو" : "فهرست"}
        </button>
      </div>

      {menuOpen && (
        <nav
          id="mobile-site-nav"
          aria-label="ناوبری موبایل"
          className="border-t border-[#123A3F]/10 bg-[#F1E9D8] px-5 py-3 md:hidden"
        >
          <div className="mx-auto grid max-w-6xl grid-cols-2 gap-2">
            {NAV.map((item) => (
              <Link
                key={item.href}
                href={item.href}
                onClick={closeMenu}
                className="rounded-md border border-[#123A3F]/10 px-3 py-2.5 text-sm text-[#3B372F] hover:border-[#123A3F]/40 hover:text-[#123A3F]"
              >
                {item.label}
              </Link>
            ))}
            <Link
              href="/programs/crypto-hype/"
              onClick={closeMenu}
              className="col-span-2 rounded-md border border-[#123A3F]/25 px-3 py-2.5 text-sm font-bold text-[#123A3F]"
            >
              آخرین قطرات هایپ ارز دیجیتال
            </Link>
          </div>
        </nav>
      )}
    </header>
  );
}
