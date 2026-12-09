/**
 * ذخیرهٔ ثبت‌نام‌ها — بدون کتابخانه، فقط `fetch`.
 *
 * چرا Supabase و چرا fetch خالی: سایت یک اکسپورت کامل ایستاست و سروری ندارد؛
 * پس ذخیره باید از سمت مرورگر به یک REST انجام شود. برای سه فیلد، افزودن یک
 * SDK چند صد کیلوبایتی به زنجیرهٔ تأمین پروژه صرف نمی‌کند.
 *
 * امنیت واقعی در RLS است، نه در این فایل: کلید anon عمومی است و هیچ‌کس با آن
 * نمی‌تواند ردیف‌ها را بخواند (`supabase/schema.sql`). صفحهٔ /admin/ فقط برای
 * راحتی است؛ اگر RLS درست باشد، منتشر شدنِ آن صفحه چیزی لو نمی‌دهد.
 */

const URL = process.env.NEXT_PUBLIC_SUPABASE_URL ?? "";
const ANON_KEY = process.env.NEXT_PUBLIC_SUPABASE_ANON_KEY ?? "";

/** اگر کلیدها تنظیم نشده باشند، فرم به حالت صادقانهٔ «چیزی ارسال نشد» برمی‌گردد. */
export const signupsConfigured = Boolean(URL && ANON_KEY);

export type SignupInput = {
  name: string;
  contact: string;
  interest: string;
  needs_device: boolean;
  consent: boolean;
};

export type SignupRow = SignupInput & {
  id: string;
  created_at: string;
};

function authHeaders(token?: string): HeadersInit {
  return {
    apikey: ANON_KEY,
    Authorization: `Bearer ${token ?? ANON_KEY}`,
    "Content-Type": "application/json",
  };
}

export async function createSignup(input: SignupInput): Promise<void> {
  if (!signupsConfigured) throw new Error("signups-disabled");

  const response = await fetch(`${URL}/rest/v1/signups`, {
    method: "POST",
    headers: { ...authHeaders(), Prefer: "return=minimal" },
    body: JSON.stringify(input),
  });

  if (!response.ok) {
    // پیام سرور را نگه می‌داریم تا در کنسول قابل تشخیص باشد، ولی به کاربر
    // متن انگلیسی نشان نمی‌دهیم.
    const detail = await response.text();
    throw new Error(`signup-failed:${response.status}:${detail.slice(0, 200)}`);
  }
}

/** ورود مدیر با ایمیل/رمز؛ توکن کوتاه‌عمر در sessionStorage می‌ماند. */
export async function signInAdmin(email: string, password: string): Promise<string> {
  if (!signupsConfigured) throw new Error("signups-disabled");

  const response = await fetch(`${URL}/auth/v1/token?grant_type=password`, {
    method: "POST",
    headers: { apikey: ANON_KEY, "Content-Type": "application/json" },
    body: JSON.stringify({ email, password }),
  });

  if (!response.ok) throw new Error("bad-credentials");
  const data: unknown = await response.json();
  const token =
    typeof data === "object" && data !== null && "access_token" in data
      ? String((data as { access_token: unknown }).access_token)
      : "";
  if (!token) throw new Error("bad-credentials");
  return token;
}

export async function listSignups(token: string): Promise<SignupRow[]> {
  const response = await fetch(
    `${URL}/rest/v1/signups?select=*&order=created_at.desc&limit=1000`,
    { headers: authHeaders(token) },
  );
  if (!response.ok) throw new Error(`list-failed:${response.status}`);
  return (await response.json()) as SignupRow[];
}

/** CSV با BOM، تا اکسل فارسی را درست باز کند. */
export function signupsToCsv(rows: SignupRow[]): string {
  const header = ["created_at", "name", "contact", "interest", "needs_device", "consent"];
  const escape = (value: unknown) => {
    const text = String(value ?? "");
    return /[",\n]/.test(text) ? `"${text.replace(/"/g, '""')}"` : text;
  };
  const lines = rows.map((row) =>
    [row.created_at, row.name, row.contact, row.interest, row.needs_device, row.consent]
      .map(escape)
      .join(","),
  );
  return `\ufeff${header.join(",")}\n${lines.join("\n")}\n`;
}
