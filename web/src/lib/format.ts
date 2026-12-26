import { getLocale } from "@/paraglide/runtime";

const intlLocale = () => (getLocale() === "de" ? "de-DE" : "en-GB");

/** Formats EUR cents, e.g. 18280 → "182,80 €" (de) or "€182.80" (en). */
export function formatCents(cents: number | undefined | null, currency = "EUR"): string {
  return new Intl.NumberFormat(intlLocale(), { style: "currency", currency }).format((cents ?? 0) / 100);
}

const exponents: Record<string, number> = {
  JPY: 0,
  KRW: 0,
  ISK: 0,
  CLP: 0,
  VND: 0,
  BHD: 3,
  KWD: 3,
  OMR: 3,
  JOD: 3,
  TND: 3,
};

/** Number of decimals of a currency's minor unit. */
export function exponentOf(currency: string) {
  return exponents[currency] ?? 2;
}

/** Country name of an ISO code in the UI language. */
export function formatCountry(iso: string): string {
  return new Intl.DisplayNames(intlLocale(), { type: "region" }).of(iso) ?? iso;
}

/** Formats an amount in minor units of any currency. */
export function formatMinor(minor: number, currency: string): string {
  const exponent = exponentOf(currency);
  return new Intl.NumberFormat(intlLocale(), {
    style: "currency",
    currency,
    minimumFractionDigits: exponent,
    maximumFractionDigits: exponent,
  }).format(minor / 10 ** exponent);
}

/** ISO date (YYYY-MM-DD…) → locale date without time-zone shifts. */
export function formatDate(iso: string | undefined | null, opts: Intl.DateTimeFormatOptions = {}): string {
  if (!iso) return "";
  const [y, m, d] = iso.slice(0, 10).split("-").map(Number);
  const date = new Date(Date.UTC(y!, m! - 1, d!));
  return new Intl.DateTimeFormat(intlLocale(), {
    day: "2-digit",
    month: "2-digit",
    year: "numeric",
    timeZone: "UTC",
    ...opts,
  }).format(date);
}

export function formatWeekday(iso: string): string {
  return formatDate(iso, { weekday: "short", day: "2-digit", month: "2-digit", year: undefined });
}

/** Local "YYYY-MM-DDTHH:MM" → "13.04.2026, 08:00". */
export function formatLocalDateTime(local: string): string {
  return `${formatDate(local)}, ${local.slice(11, 16)}`;
}

/** UTC timestamp → date and time in the user's time zone. */
export function formatTimestamp(iso: string): string {
  return new Intl.DateTimeFormat(intlLocale(), { dateStyle: "medium", timeStyle: "short" }).format(
    new Date(iso),
  );
}

/** 1234 ms as "1,2". */
export function formatSeconds(ms: number): string {
  return new Intl.NumberFormat(intlLocale(), { minimumFractionDigits: 1, maximumFractionDigits: 1 }).format(
    ms / 1000,
  );
}

export function formatRange(a: string, b: string): string {
  return a.slice(0, 10) === b.slice(0, 10) ? formatDate(a) : `${formatDate(a)} – ${formatDate(b)}`;
}

/**
 * Parses a user-entered amount ("12,50", "1.234,5", "12.50") into minor
 * units. With both separators the last one is decimal; a single separator
 * that occurs once is decimal. Returns null for invalid input.
 */
export function parseAmount(input: string, exponent = 2): number | null {
  let s = input.trim().replace(/[\s€]/g, "");
  if (!s) return null;
  const neg = s.startsWith("-");
  if (neg) s = s.slice(1);
  const commas = s.split(",").length - 1;
  const dots = s.split(".").length - 1;
  let decimal: string | null = null;
  if (commas && dots) decimal = s.lastIndexOf(",") > s.lastIndexOf(".") ? "," : ".";
  else if (commas === 1) decimal = ",";
  else if (dots === 1) decimal = ".";
  const thousands = decimal === "," ? "." : decimal === "." ? "," : commas ? "," : ".";
  const intPart = decimal ? s.slice(0, s.lastIndexOf(decimal)) : s;
  const groups = intPart.split(thousands);
  if (groups.length > 1 && groups.slice(1).some((g) => g.length !== 3)) return null;
  s = s.split(thousands).join("");
  if (decimal) s = s.replace(decimal, ".");
  if (!/^\d+(\.\d+)?$/.test(s)) return null;
  const [int = "0", frac = ""] = s.split(".");
  if (frac.length > exponent) return null;
  const minor = Number(int) * 10 ** exponent + Number(frac.padEnd(exponent, "0") || "0");
  if (!Number.isSafeInteger(minor)) return null;
  return neg ? -minor : minor;
}

/** Minor units → editable string ("12,50"). */
export function minorToInput(minor: number | undefined | null, exponent = 2): string {
  if (minor == null) return "";
  const s = (minor / 10 ** exponent).toFixed(exponent);
  return getLocale() === "de" ? s.replace(".", ",") : s;
}

export function todayISO(): string {
  const d = new Date();
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
}

/** Inclusive list of ISO dates between a and b. */
export function datesBetween(a: string, b: string): string[] {
  const out: string[] = [];
  const end = Date.parse(`${b.slice(0, 10)}T00:00:00Z`);
  for (let t = Date.parse(`${a.slice(0, 10)}T00:00:00Z`); t <= end; t += 86_400_000) {
    out.push(new Date(t).toISOString().slice(0, 10));
  }
  return out;
}

/** An inclusive date range of ISO dates. */
export type Period = { start: string; end: string };

/** An inclusive, ordered run of 1-based months or quarters. */
export type Span = { first: number; last: number };

const isoDay = (y: number, monthIndex: number, day: number) =>
  new Date(Date.UTC(y, monthIndex, day)).toISOString().slice(0, 10);

/** Months first..last (1–12) of a year, e.g. (2026, 1, 6) → 01.01.–30.06.2026. */
export function monthRange(year: number, first: number, last: number): Period {
  return { start: isoDay(year, first - 1, 1), end: isoDay(year, last, 0) };
}

/** Quarters first..last (1–4) of a year, e.g. (2026, 1, 2) → 01.01.–30.06.2026. */
export function quarterRange(year: number, first: number, last: number): Period {
  return monthRange(year, (first - 1) * 3 + 1, last * 3);
}

/** Quarter containing the date. */
export function quarterOf(iso: string): Period {
  const q = Math.ceil(Number(iso.slice(5, 7)) / 3);
  return quarterRange(Number(iso.slice(0, 4)), q, q);
}

/** The whole months of `year` the period covers exactly, or null. */
export function monthSpanOf(p: Period, year: number): Span | null {
  if (!p.start.startsWith(`${year}-`) || !p.end.startsWith(`${year}-`)) return null;
  const span = { first: Number(p.start.slice(5, 7)), last: Number(p.end.slice(5, 7)) };
  if (!(span.first >= 1 && span.last <= 12 && span.first <= span.last)) return null;
  const exact = monthRange(year, span.first, span.last);
  return exact.start === p.start && exact.end === p.end ? span : null;
}

/** The whole quarters of `year` the period covers exactly, or null. */
export function quarterSpanOf(p: Period, year: number): Span | null {
  const months = monthSpanOf(p, year);
  if (!months || months.first % 3 !== 1 || months.last % 3 !== 0) return null;
  return { first: (months.first + 2) / 3, last: months.last / 3 };
}

/**
 * Range selection by two clicks: without an anchor the click selects one
 * item; with one (the item picked by the previous click) it selects the run
 * between both.
 */
export function pickSpan(anchor: number | null, n: number): Span {
  return anchor === null ? { first: n, last: n } : { first: Math.min(anchor, n), last: Math.max(anchor, n) };
}

/** Month names in the UI locale without abbreviation dots, January first. */
export function monthNames(width: "short" | "long"): string[] {
  const fmt = new Intl.DateTimeFormat(intlLocale(), { month: width, timeZone: "UTC" });
  return Array.from({ length: 12 }, (_, i) => fmt.format(new Date(Date.UTC(2000, i, 1))).replace(".", ""));
}
