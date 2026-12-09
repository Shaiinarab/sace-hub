"use client";

import { useState } from "react";
import { INTERESTS } from "@/lib/programme";
import { createSignup, signupsConfigured } from "@/lib/signups";

type Status = "idle" | "sending" | "done" | "error";

const INPUT =
  "w-full rounded-md border border-[#123A3F]/20 bg-[#F1E9D8] px-3 py-2.5 text-sm text-[#191713] outline-none transition-colors focus:border-[#123A3F]";

export function JoinForm() {
  const [name, setName] = useState("");
  const [contact, setContact] = useState("");
  const [interest, setInterest] = useState(INTERESTS[0].value);
  const [device, setDevice] = useState(false);
  const [consent, setConsent] = useState(false);
  const [honeypot, setHoneypot] = useState("");
  const [status, setStatus] = useState<Status>("idle");
  const [copied, setCopied] = useState(false);

  const interestLabel = INTERESTS.find((item) => item.value === interest)?.label ?? interest;
  const payload = `ثبت‌نام انجمن مهندسی کامپیوتر زند\nنام: ${name}\nتماس: ${contact}\nعلاقه: ${interestLabel}\nدستگاه شخصی ندارم: ${device ? "بله" : "خیر"}`;

  async function onSubmit(event: React.FormEvent) {
    event.preventDefault();
    if (honeypot) return; // ربات پر کرده؛ بی‌صدا رد کن
    if (!consent) return;

    if (!signupsConfigured) {
      // بدون کلید سرور، صادقانه می‌گوییم چیزی ذخیره نشده.
      setStatus("done");
      return;
    }

    setStatus("sending");
    try {
      await createSignup({
        name: name.trim(),
        contact: contact.trim(),
        interest,
        needs_device: device,
        consent: true,
      });
      setStatus("done");
    } catch {
      setStatus("error");
    }
  }

  async function copyPayload() {
    try {
      await navigator.clipboard.writeText(payload);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2500);
    } catch {
      setCopied(false);
    }
  }

  if (status === "done") {
    return (
      <div
        dir="rtl"
        className="rounded-xl border border-[#123A3F]/30 bg-[#F1E9D8] p-6"
        role="status"
        aria-live="polite"
      >
        <p className="text-lg font-bold text-[#123A3F]">
          {signupsConfigured ? "ثبت شد. ممنون که آمدی." : "پیش‌نمایش محلی؛ چیزی ارسال نشد."}
        </p>
        {signupsConfigured ? (
          <p className="mt-2 text-sm leading-7 text-[#4A4437]">
            {name ? `${name} عزیز، ` : ""}علاقه‌ات ثبت شد: {interestLabel}. یک نفر از
            انجمن پیش از جلسه اول با همین راه تماسی که دادی هماهنگ می‌کند. اگر دستگاه
            شخصی نداری، همان‌جا برایت دستگاه جایگزین یا کار دونفره می‌گذاریم.
          </p>
        ) : (
          <p className="mt-2 text-sm leading-7 text-[#4A4437]">
            این نسخه از سایت به سرور ثبت‌نام وصل نیست، پس هیچ داده‌ای ذخیره یا ارسال
            نشد. متن زیر را کپی کن و برای دبیر انجمن بفرست — یا منتظر اعلان رسمی همان
            برنامه باش.
          </p>
        )}
        {!signupsConfigured && (
          <pre
            dir="rtl"
            className="mt-4 whitespace-pre-wrap rounded-lg border border-[#123A3F]/15 bg-[#FFFDF7] p-3 text-xs leading-6 text-[#191713]"
          >
            {payload}
          </pre>
        )}
        <button
          type="button"
          onClick={() => setStatus("idle")}
          className="mt-5 rounded-md border border-[#123A3F]/30 px-4 py-2 text-xs font-bold text-[#123A3F] hover:bg-[#123A3F]/10"
        >
          {signupsConfigured ? "ثبت‌نام یک نفر دیگر" : "بازگشت به فرم"}
        </button>
      </div>
    );
  }

  return (
    <form
      dir="rtl"
      onSubmit={onSubmit}
      className="rounded-xl border border-[#123A3F]/20 bg-[#FFFDF7] p-6"
      aria-label="فرم عضویت و علاقه‌مندی برنامه‌ها"
    >
      <div className="grid gap-4 md:grid-cols-2">
        <div>
          <label htmlFor="hub-name" className="mb-1.5 block text-sm text-[#4A4437]">
            نام (یا هر اسمی که با آن صدایت می‌زنیم)
          </label>
          <input
            id="hub-name"
            value={name}
            onChange={(event) => setName(event.target.value)}
            autoComplete="name"
            required
            maxLength={80}
            className={INPUT}
            placeholder="مثلاً: سارا"
          />
        </div>
        <div>
          <label htmlFor="hub-contact" className="mb-1.5 block text-sm text-[#4A4437]">
            یک راه تماس (آیدی تلگرام یا ایمیل)
          </label>
          <input
            id="hub-contact"
            value={contact}
            onChange={(event) => setContact(event.target.value)}
            type="text"
            required
            maxLength={120}
            autoComplete="off"
            dir="ltr"
            className={`${INPUT} text-start`}
            placeholder="@username"
          />
        </div>
        <div className="md:col-span-2">
          <label htmlFor="hub-interest" className="mb-1.5 block text-sm text-[#4A4437]">
            کدام مسیر کنجکاوت کرده؟
          </label>
          <select
            id="hub-interest"
            value={interest}
            onChange={(event) => setInterest(event.target.value)}
            className={INPUT}
          >
            {INTERESTS.map((item) => (
              <option key={item.value} value={item.value} className="bg-[#F1E9D8]">
                {item.label}
              </option>
            ))}
          </select>
        </div>
      </div>

      {/* تلهٔ ربات: از دید کاربر پنهان است، از دید ربات یک فیلد معمولی. */}
      <div aria-hidden className="absolute -left-[9999px] h-0 w-0 overflow-hidden">
        <label htmlFor="hub-website">Website</label>
        <input
          id="hub-website"
          tabIndex={-1}
          autoComplete="off"
          value={honeypot}
          onChange={(event) => setHoneypot(event.target.value)}
        />
      </div>

      <label className="mt-5 flex items-start gap-3 text-sm leading-6 text-[#4A4437]">
        <input
          type="checkbox"
          checked={device}
          onChange={(event) => setDevice(event.target.checked)}
          className="mt-1 h-4 w-4 accent-[#123A3F]"
        />
        <span>
          دستگاه شخصی‌ام برای تمرین آماده نیست؛ برای دستگاه جایگزین یا کار دونفره برنامه
          ریزی کنید.
        </span>
      </label>

      <label className="mt-3 flex items-start gap-3 text-sm leading-6 text-[#4A4437]">
        <input
          type="checkbox"
          checked={consent}
          onChange={(event) => setConsent(event.target.checked)}
          required
          className="mt-1 h-4 w-4 accent-[#123A3F]"
        />
        <span>
          موافقم اسم و راه تماسم برای هماهنگی همین برنامه‌ها ذخیره شود. هر وقت بخواهم،
          با یک پیام پاک می‌شود. هیچ داده‌ای به سرویس تبلیغاتی یا شخص سوم نمی‌رود.
        </span>
      </label>

      {status === "error" && (
        <p className="mt-4 rounded-md border border-[#C1462A]/40 bg-[#C1462A]/10 p-3 text-xs leading-6 text-[#C1462A]">
          ارسال نشد. دو احتمال: اینترنت قطع بوده، یا سرور ثبت‌نام موقتاً در دسترس نیست.
          یک بار دیگر امتحان کن؛ اگر باز نشد، متن را کپی کن و مستقیم بفرست.
        </p>
      )}

      <div className="mt-6 flex flex-col gap-3 sm:flex-row">
        <button
          type="submit"
          disabled={!consent || status === "sending" || !name.trim() || !contact.trim()}
          className="w-full rounded-md bg-[#123A3F] px-5 py-3 text-sm font-black text-[#F1E9D8] transition-colors hover:bg-[#1D5560] disabled:cursor-not-allowed disabled:opacity-40"
        >
          {status === "sending"
            ? "در حال ارسال…"
            : signupsConfigured
              ? "ثبت علاقه‌مندی"
              : "ساخت متن ثبت‌نام"}
        </button>
        <button
          type="button"
          onClick={copyPayload}
          className="w-full rounded-md border border-[#123A3F]/30 px-5 py-3 text-sm font-bold text-[#123A3F] hover:bg-[#123A3F]/10 sm:w-auto"
        >
          {copied ? "کپی شد" : "کپی متن"}
        </button>
      </div>

      <p className="mt-3 text-xs leading-6 text-[#7A7060]">
        حداقل‌گرایی داده: فقط همین سه فیلد و یک موافقت صریح. آدرس IP ذخیره نمی‌شود.
        {signupsConfigured
          ? " خواندن این فهرست فقط با ورود مدیر انجمن ممکن است."
          : " در این نسخه هیچ چیزی ذخیره نمی‌شود؛ فرم فقط متن آماده می‌کند."}
      </p>
    </form>
  );
}
