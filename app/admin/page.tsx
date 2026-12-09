"use client";

import { useCallback, useEffect, useState } from "react";
import {
  listSignups,
  signInAdmin,
  signupsConfigured,
  signupsToCsv,
  type SignupRow,
} from "@/lib/signups";

/**
 * نمای مدیر — کلید امنیتی در RLS است، نه در این صفحه.
 *
 * این صفحه در اکسپورت ایستا هم منتشر می‌شود و این عمدی است: بدون ورود، هیچ
 * داده‌ای برنمی‌گردد، چون سیاست `admins can read signups` در دیتابیس جلوی
 * کلید anon را می‌گیرد. اگر روزی RLS را خاموش کنی، این صفحه لو می‌رود — پس
 * `supabase/schema.sql` را دست نزن.
 */

const TOKEN_KEY = "zand-admin-token";

export default function AdminPage() {
  const [token, setToken] = useState<string | null>(null);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [rows, setRows] = useState<SignupRow[]>([]);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const load = useCallback(async (authToken: string) => {
    setBusy(true);
    setError("");
    try {
      setRows(await listSignups(authToken));
    } catch {
      setError("خواندن فهرست نشد. توکن منقضی شده یا حساب مدیر در فهرست admins نیست.");
      setRows([]);
    } finally {
      setBusy(false);
    }
  }, []);

  useEffect(() => {
    const saved = window.sessionStorage.getItem(TOKEN_KEY);
    if (saved) {
      setToken(saved);
      void load(saved);
    }
  }, [load]);

  async function onLogin(event: React.FormEvent) {
    event.preventDefault();
    setBusy(true);
    setError("");
    try {
      const next = await signInAdmin(email.trim(), password);
      window.sessionStorage.setItem(TOKEN_KEY, next);
      setToken(next);
      setPassword("");
      await load(next);
    } catch {
      setError("ورود نشد. ایمیل یا رمز درست نیست.");
      setBusy(false);
    }
  }

  function signOut() {
    window.sessionStorage.removeItem(TOKEN_KEY);
    setToken(null);
    setRows([]);
  }

  function downloadCsv() {
    const blob = new Blob([signupsToCsv(rows)], { type: "text/csv;charset=utf-8" });
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = `zand-signups-${new Date().toISOString().slice(0, 10)}.csv`;
    link.click();
    URL.revokeObjectURL(url);
  }

  const deviceNeeded = rows.filter((row) => row.needs_device).length;

  if (!signupsConfigured) {
    return (
      <div className="mx-auto max-w-2xl px-5 py-16">
        <h1 className="text-2xl font-black">نمای مدیر فعال نیست</h1>
        <p className="mt-3 text-sm leading-7 text-[#4A4437]">
          متغیرهای <code className="hub-mono text-[#123A3F]">NEXT_PUBLIC_SUPABASE_URL</code> و{" "}
          <code className="hub-mono text-[#123A3F]">NEXT_PUBLIC_SUPABASE_ANON_KEY</code> در
          زمان ساخت تنظیم نشده‌اند. تا آن موقع فرم عضویت هم چیزی ذخیره نمی‌کند.
        </p>
        <p className="mt-3 text-sm leading-7 text-[#7A7060]">
          راه‌اندازی: `supabase/schema.sql` را در SQL Editor اجرا کن، کاربر مدیر را بساز و
          ایمیلش را در جدول `admins` بگذار.
        </p>
      </div>
    );
  }

  if (!token) {
    return (
      <div className="mx-auto max-w-md px-5 py-16">
        <p className="hub-mono mb-2 text-xs tracking-[0.3em] text-[#123A3F]">ZAND CE / ADMIN</p>
        <h1 className="text-2xl font-black">ورود مدیر انجمن</h1>
        <p className="mt-2 text-sm leading-7 text-[#4A4437]">
          این صفحه فقط با حساب مدیر کار می‌کند. اگر حساب داری، وارد شو؛ اگر نه، همین‌جا
          بمان — چیزی برای دیدن نیست.
        </p>
        <form onSubmit={onLogin} className="mt-6 space-y-3">
          <input
            type="email"
            required
            dir="ltr"
            autoComplete="username"
            value={email}
            onChange={(event) => setEmail(event.target.value)}
            placeholder="head@example.org"
            className="hub-mono w-full rounded-md border border-[#123A3F]/20 bg-[#F1E9D8] px-3 py-2.5 text-sm text-[#191713] outline-none focus:border-[#123A3F]"
          />
          <input
            type="password"
            required
            dir="ltr"
            autoComplete="current-password"
            value={password}
            onChange={(event) => setPassword(event.target.value)}
            placeholder="••••••••"
            className="hub-mono w-full rounded-md border border-[#123A3F]/20 bg-[#F1E9D8] px-3 py-2.5 text-sm text-[#191713] outline-none focus:border-[#123A3F]"
          />
          <button
            type="submit"
            disabled={busy}
            className="w-full rounded-md bg-[#123A3F] px-5 py-3 text-sm font-black text-[#F1E9D8] hover:bg-[#1D5560] disabled:opacity-40"
          >
            {busy ? "در حال بررسی…" : "ورود"}
          </button>
        </form>
        {error && (
          <p className="mt-4 rounded-md border border-[#C1462A]/40 bg-[#C1462A]/10 p-3 text-xs leading-6 text-[#C1462A]">
            {error}
          </p>
        )}
      </div>
    );
  }

  return (
    <div className="mx-auto max-w-6xl px-5 py-12">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <p className="hub-mono mb-2 text-xs tracking-[0.3em] text-[#123A3F]">
            ZAND CE / ADMIN
          </p>
          <h1 className="text-2xl font-black">ثبت‌نام‌ها</h1>
          <p className="mt-2 text-sm leading-7 text-[#4A4437]">
            {rows.length} نفر · {deviceNeeded} نفر بدون دستگاه تمرین
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          <button
            type="button"
            onClick={() => void load(token)}
            disabled={busy}
            className="rounded-md border border-[#123A3F]/30 px-3 py-2 text-xs font-bold text-[#123A3F] hover:bg-[#123A3F]/10 disabled:opacity-40"
          >
            {busy ? "…" : "تازه‌سازی"}
          </button>
          <button
            type="button"
            onClick={downloadCsv}
            disabled={rows.length === 0}
            className="rounded-md border border-[#123A3F]/30 px-3 py-2 text-xs font-bold text-[#123A3F] hover:bg-[#123A3F]/10 disabled:opacity-40"
          >
            خروجی CSV
          </button>
          <button
            type="button"
            onClick={signOut}
            className="rounded-md border border-[#C1462A]/40 px-3 py-2 text-xs font-bold text-[#C1462A] hover:bg-[#C1462A]/10"
          >
            خروج
          </button>
        </div>
      </div>

      {error && (
        <p className="mt-5 rounded-md border border-[#C1462A]/40 bg-[#C1462A]/10 p-3 text-xs leading-6 text-[#C1462A]">
          {error}
        </p>
      )}

      {rows.length === 0 && !busy ? (
        <p className="mt-8 rounded-lg border border-[#123A3F]/15 bg-[#F1E9D8] p-5 text-sm leading-7 text-[#4A4437]">
          هنوز ثبت‌نامی نیامده. اگر مطمئنی کسی فرم پر کرده، دو چیز را چک کن: سیاست insert
          در دیتابیس فعال باشد، و کاربر خطای شبکه ندیده باشد.
        </p>
      ) : (
        <div className="mt-6 overflow-x-auto rounded-xl border border-[#123A3F]/15 bg-[#FFFDF7]">
          <table className="w-full min-w-[44rem] text-start text-sm">
            <thead>
              <tr className="border-b border-[#123A3F]/15 text-xs text-[#7A7060]">
                <th className="p-3 text-start font-normal">تاریخ</th>
                <th className="p-3 text-start font-normal">نام</th>
                <th className="p-3 text-start font-normal">تماس</th>
                <th className="p-3 text-start font-normal">علاقه</th>
                <th className="p-3 text-start font-normal">دستگاه</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((row) => (
                <tr key={row.id} className="border-b border-[#123A3F]/10 last:border-0">
                  <td className="hub-mono whitespace-nowrap p-3 text-xs text-[#7A7060]">
                    {new Date(row.created_at).toLocaleString("fa-IR")}
                  </td>
                  <td className="p-3 font-bold">{row.name}</td>
                  <td className="hub-mono p-3 text-xs text-[#4A4437]">{row.contact}</td>
                  <td className="p-3 text-xs text-[#4A4437]">{row.interest}</td>
                  <td className="p-3 text-xs">
                    {row.needs_device ? (
                      <span className="rounded-full bg-[#C1462A]/15 px-2 py-0.5 text-[#C1462A]">
                        نیاز دارد
                      </span>
                    ) : (
                      <span className="text-[#7A7060]">دارد</span>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      <p className="mt-6 text-xs leading-6 text-[#7A7060]">
        این فهرست شخصی است. با کسی به اشتراک نگذار و در مخزن کامیت نکن. توکن ورود فقط تا
        بسته شدن این تب می‌ماند.
      </p>
    </div>
  );
}
