/**
 * برنامهٔ آذر–دی ۱۴۰۵: پنج کارگاه + چهار آیین هفتگی.
 *
 * این فایل تنها منبع این داده است؛ هم صفحهٔ خانه و هم /programs/ از همین
 * می‌خوانند تا دو نسخهٔ متن با هم اختلاف پیدا نکنند. تاریخ‌ها پیشنهادی‌اند و
 * تا شورا تثبیتشان نکند «پیشنهادی» می‌مانند.
 */

export type Workshop = {
  code: string;
  /** تاریخ شمسی، همان‌طور که در اعلان می‌آید. */
  date: string;
  /** معادل میلادی، برای تقویم گوگل و هم‌زمان‌سازی. */
  iso: string;
  title: string;
  note: string;
  /** نام فایل طرح کامل در 02-workshops (بدون .md)، اگر نوشته شده باشد. */
  doc?: string;
  duration: string;
  prereq: string;
  output: string;
};

export type Gathering = {
  code: string;
  day: string;
  time: string;
  format: string;
  note: string;
};

export const WORKSHOPS_1405: Workshop[] = [
  {
    code: "W9",
    date: "۱۲ آذر",
    iso: "3 Dec",
    title: "آزمایشگاه هوش مصنوعی محلی",
    note: "مدل کوچک روی لپ‌تاپ خودت؛ بدون API و بدون کارت بانکی",
    doc: "workshop-09-local-ai-lab",
    duration: "۴ ساعت",
    prereq: "هیچ",
    output: "نوت‌بوک با سه پرسش و پاسخ ثبت‌شده + جدول زمان و کیفیت",
  },
  {
    code: "W10",
    date: "۱۹ آذر",
    iso: "10 Dec",
    title: "وب مقاوم و آفلاین",
    note: "سایتی که وقتی اینترنت قطع می‌شود هم باز می‌شود",
    doc: "workshop-10-resilient-web",
    duration: "۳ ساعت",
    prereq: "HTML پایه",
    output: "صفحهٔ آفلاین‌کار با کش صریح و تست حالت هوایی‌پلین",
  },
  {
    code: "W11",
    date: "۲۶ آذر",
    iso: "17 Dec",
    title: "زنجیرهٔ تأمین نرم‌افزار",
    note: "قبل از نصب هر بسته بدان چه چیزی وارد پروژه می‌شود",
    doc: "workshop-11-supply-chain",
    duration: "۳ ساعت",
    prereq: "Git",
    output: "lockfile قابل توضیح + گزارش یک بستهٔ مشکوک",
  },
  {
    code: "W12",
    date: "۱۰ دی",
    iso: "31 Dec",
    title: "دادهٔ شهر و محیط",
    note: "از دادهٔ باز شهرداری تا یک نقشهٔ قابل استناد",
    doc: "workshop-12-civic-data",
    duration: "۴ ساعت",
    prereq: "رویداد ۵ (داده برای غیرمتخصص)",
    output: "نقشه یا نمودار + سه جمله با ارجاع به ردیف منبع",
  },
  {
    code: "W13",
    date: "۱۷ دی",
    iso: "7 Jan",
    title: "سخت‌افزار بدون آزمایشگاه",
    note: "با برد ارزان و شبیه‌ساز، بدون تجهیزات گران",
    doc: "workshop-13-hardware-without-lab",
    duration: "۴ ساعت",
    prereq: "هیچ",
    output: "شماتیک + اندازه‌گیری شبیه‌سازی‌شده + فهرست هزینه",
  },
];

export const GATHERINGS_1405: Gathering[] = [
  {
    code: "G1",
    day: "شنبه",
    time: "۱۰–۱۲",
    format: "کارگاه باز",
    note: "هر کس چیزی می‌آورد که خراب است؛ صاحب مشکل دستش روی کیبورد است",
  },
  {
    code: "G2",
    day: "دوشنبه",
    time: "۱۶–۱۷:۱۵",
    format: "کاغذخوان",
    note: "یک متن، از قبل خوانده‌شده؛ جلسه برای دعوا سر روش است، نه خواندن",
  },
  {
    code: "G3",
    day: "چهارشنبه",
    time: "۱۷–۱۸",
    format: "دموی چهارشنبه",
    note: "سه دمو ۱۰ دقیقه‌ای؛ هرکس چیزی ساخته — حتی نیمه‌کاره",
  },
  {
    code: "G4",
    day: "پنجشنبه",
    time: "۹–۱۲",
    format: "ساختن در جمع",
    note: "سه ساعت بی‌برنامه؛ قبل از نشستن یک جمله بنویس که تا ۱۲ چه تمام می‌شود",
  },
];

/** فهرست علاقه‌مندی‌ها برای فرم عضویت — کد کوتاه، نه متن آزاد، تا شمارش ممکن باشد. */
export const INTERESTS = [
  { value: "wz-creative", label: "کارگاه صفر — مسیر Creative" },
  { value: "wz-builder", label: "کارگاه صفر — مسیر Builder" },
  { value: "wz-research", label: "کارگاه صفر — مسیر Research" },
  { value: "bootcraft", label: "بوت‌کرفت — نصب و بازیابی سیستم" },
  { value: "crypto", label: "آخرین قطرات هایپ — بلاکچین و DeFi" },
  { value: "w9-local-ai", label: "W9 — آزمایشگاه هوش مصنوعی محلی" },
  { value: "w10-offline-web", label: "W10 — وب مقاوم و آفلاین" },
  { value: "w11-supply-chain", label: "W11 — زنجیرهٔ تأمین نرم‌افزار" },
  { value: "w12-civic-data", label: "W12 — دادهٔ شهر و محیط" },
  { value: "w13-hardware", label: "W13 — سخت‌افزار بدون آزمایشگاه" },
  { value: "gatherings", label: "فقط آیین‌های هفتگی" },
  { value: "mentoring", label: "منتورینگ یا پادکست" },
  { value: "unsure", label: "هنوز مطمئن نیستم" },
];
