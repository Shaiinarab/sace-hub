import type { Metadata, Viewport } from "next";
import localFont from "next/font/local";
import "@fontsource-variable/vazirmatn";
import "./globals.css";
import { SiteHeader } from "@/components/hub/site-header";
import { SiteFooter } from "@/components/hub/site-footer";

/**
 * Estedad (OFL-1.1) is the display face only: Persian-first, variable 100-900,
 * and its tall ascenders stay legible on a projector. Body copy stays Vazirmatn.
 * Loaded through next/font/local so the exported site keeps working under the
 * GitHub Pages base path — plain /fonts/... URLs would 404 there.
 */
const estedad = localFont({
  src: [
    { path: "../assets/fonts/estedad-arabic-wght-normal.woff2", weight: "100 900", style: "normal" },
    { path: "../assets/fonts/estedad-latin-wght-normal.woff2", weight: "100 900", style: "normal" },
  ],
  variable: "--font-estedad",
  display: "swap",
  preload: false,
});

const siteUrl = (process.env.NEXT_PUBLIC_SITE_URL ?? "https://shaiinarab.github.io/zand-ce-association").replace(
  /\/?$/,
  "/",
);

export const viewport: Viewport = {
  themeColor: "#F7F2E6",
  colorScheme: "light",
};

export const metadata: Metadata = {
  metadataBase: new URL(siteUrl),
  title: {
    default: "انجمن مهندسی کامپیوتر زند — پورتال برنامه‌ها",
    template: "%s | انجمن مهندسی کامپیوتر زند",
  },
  description:
    "پورتال انجمن مهندسی کامپیوتر زند شیراز؛ سه مسیر عملی در هوش مصنوعی، مهندسی سیستم و بلاکچین، همراه با سندهای حاکمیت، کارگاه‌ها و عملیات انجمن.",
  keywords: [
    "انجمن مهندسی کامپیوتر",
    "کارگاه صفر",
    "بوت‌کرفت",
    "موسسه آموزش عالی زند",
    "شیراز",
    "Zand CE",
  ],
  authors: [{ name: "انجمن مهندسی کامپیوتر زند" }],
  openGraph: {
    title: "انجمن مهندسی کامپیوتر زند — پورتال برنامه‌ها",
    description:
      "کارگاه صفر، بوت‌کرفت و آخرین قطرات هایپ؛ سه مسیر عملی در یک اکوسیستم دانشجومحور.",
    images: ["og.png"],
    locale: "fa_IR",
    type: "website",
  },
  twitter: {
    card: "summary_large_image",
    title: "انجمن مهندسی کامپیوتر زند",
    description: "کارگاه صفر · بوت‌کرفت · آخرین قطرات هایپ",
    images: ["og.png"],
  },
  robots: { index: true, follow: true },
};

export default function RootLayout({
  children,
}: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="fa" dir="rtl" className={estedad.variable} suppressHydrationWarning>
      <body className="min-h-screen bg-[#F7F2E6] text-[#191713] antialiased">
        <a href="#main" className="skip-link">
          پرش به محتوای اصلی
        </a>
        <SiteHeader />
        <main id="main">{children}</main>
        <SiteFooter />
      </body>
    </html>
  );
}
