-- ثبت‌نام‌های انجمن — Supabase/Postgres
--
-- مدل امنیتی: کلید anon در مرورگر عمومی است، پس *هر* محافظتی باید در همین
-- فایل باشد. دو قاعده:
--   1. anon فقط INSERT دارد؛ SELECT ندارد. بدون این، هر بازدیدکننده می‌تواند
--      همهٔ شماره‌ها و آیدی‌ها را بخواند.
--   2. خواندن فقط برای ایمیل‌های فهرست `admins`. نقش «authenticated» به‌تنهایی
--      کافی نیست — هر کسی می‌تواند در پروژه ثبت‌نام کند.
--
-- اجرا: Supabase Dashboard → SQL Editor → این فایل را کامل اجرا کن.

create table if not exists public.signups (
  id uuid primary key default gen_random_uuid(),
  created_at timestamptz not null default now(),
  name text not null check (char_length(trim(name)) between 1 and 80),
  contact text not null check (char_length(trim(contact)) between 3 and 120),
  interest text not null check (char_length(interest) between 1 and 60),
  needs_device boolean not null default false,
  consent boolean not null default false,
  -- IP را عمداً ذخیره نمی‌کنیم: حداقل‌گرایی داده، و همین در فرم به کاربر گفته می‌شود.
  constraint consent_required check (consent)
);

comment on table public.signups is 'ثبت‌نام برنامه‌های انجمن؛ درج عمومی، خواندن فقط برای admins.';

create index if not exists signups_created_at_idx on public.signups (created_at desc);

-- فهرست مدیران. پر کردنش فقط از SQL Editor یا سرویس‌رول انجام می‌شود.
create table if not exists public.admins (
  email text primary key
);

comment on table public.admins is 'ایمیل‌های مجاز به خواندن ثبت‌نام‌ها.';

alter table public.signups enable row level security;
alter table public.admins enable row level security;

-- هیچ policy‌ای روی admins نیست: نه anon و نه authenticated نمی‌توانند بخوانند
-- یا بنویسند. تابع زیر با security definer فقط «آیا این ایمیل مدیر است؟» را
-- جواب می‌دهد و فهرست را لو نمی‌دهد.

create or replace function public.is_admin()
returns boolean
language sql
stable
security definer
set search_path = public
as $$
  select exists (
    select 1 from public.admins a
    where lower(a.email) = lower(coalesce(auth.jwt() ->> 'email', ''))
  );
$$;

revoke all on function public.is_admin() from anon;
grant execute on function public.is_admin() to authenticated;

-- درج عمومی. کاربر فقط می‌تواند ردیف بسازد، و نمی‌تواند ردیفی را که ساخته بخواند.
drop policy if exists "public can insert signups" on public.signups;
create policy "public can insert signups"
  on public.signups
  for insert
  to anon, authenticated
  with check (consent is true);

-- خواندن فقط برای مدیرِ فهرست‌شده.
drop policy if exists "admins can read signups" on public.signups;
create policy "admins can read signups"
  on public.signups
  for select
  to authenticated
  using (public.is_admin());

-- حذف/ویرایش عمداً هیچ policy ندارد: ردیف ثبت‌نام باید تغییرناپذیر بماند.
-- اگر لازم شد، از داشبورد یا سرویس‌رول انجام شود تا رد پا داشته باشد.

-- ---------------------------------------------------------------------------
-- پس از اجرا، دو کار دستی:
--   1. در Authentication → Users یک کاربر با ایمیل مدیر بساز (رمز قوی).
--   2. همان ایمیل را اینجا اضافه کن:
--        insert into public.admins (email) values ('head@example.org');
--   3. در Authentication → Providers، ثبت‌نام آزاد (Sign-ups) را خاموش کن.
--
-- آزمون پذیرش (باید هر سه درست باشند):
--   a) درج با کلید anon موفق شود.
--   b) همان کلید با GET /rest/v1/signups آرایهٔ خالی بدهد، نه ردیف‌ها.
--   c) با توکن کاربرِ غیرمدیر هم آرایهٔ خالی بدهد.
-- ---------------------------------------------------------------------------
