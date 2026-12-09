import Link from "next/link";

export default function NotFound() {
  return (
    <div className="mx-auto flex min-h-[60vh] max-w-3xl flex-col items-center justify-center px-5 py-16 text-center">
      <p className="hub-mono text-xs tracking-[0.3em] text-[#123A3F]">404 / KERNEL PANIC?</p>
      <h1 className="mt-4 text-3xl font-black">این مسیر بوت نمی‌شود.</h1>
      <p className="mt-3 max-w-lg text-sm leading-7 text-[#4A4437]">
        سند یا صفحه پیدا نشد. از نقشه سندها شروع کن یا با ترمینال مسیر را پیدا کن؛
        زنجیره بوت اینجا قطع شده، نه در جای دیگری.
      </p>
      <div className="mt-7 flex flex-wrap justify-center gap-3">
        <Link
          href="/docs/"
          className="rounded-md bg-[#123A3F] px-4 py-2.5 text-sm font-bold text-[#F1E9D8]"
        >
          نقشه سندها
        </Link>
        <Link
          href="/terminal/"
          className="rounded-md border border-[#123A3F]/40 px-4 py-2.5 text-sm font-bold text-[#123A3F]"
        >
          ترمینال
        </Link>
        <Link
          href="/"
          className="rounded-md px-4 py-2.5 text-sm text-[#4A4437] hover:text-[#191713]"
        >
          خانه
        </Link>
      </div>
    </div>
  );
}
