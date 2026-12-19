const YEAR_RE = /^(\d{4})/;

/** Extracts a 4-digit year prefix from an ISO date or timestamp, or null. */
export function yearOf(date?: string | null): number | null {
  if (!date) return null;
  const m = YEAR_RE.exec(date);
  return m ? Number(m[1]) : null;
}

/** Validates a URL search param as a 4-digit year number (avoids quoted `?year="2025"` in TanStack Router). */
export function parseYearParam(value: unknown): number | undefined {
  const n =
    typeof value === "number"
      ? value
      : typeof value === "string" && /^\d{4}$/.test(value)
        ? Number(value)
        : NaN;
  return Number.isInteger(n) && n >= 1000 && n <= 9999 ? n : undefined;
}

/** Collects unique years from items, sorted newest first. */
export function collectYears<T>(
  items: readonly T[],
  getDates: (item: T) => readonly (string | undefined | null)[],
): number[] {
  const years = new Set<number>();
  for (const item of items) {
    for (const d of getDates(item)) {
      const y = yearOf(d);
      if (y !== null) years.add(y);
    }
  }
  return Array.from(years).sort((a, b) => b - a);
}

/** Reports whether every whitespace-separated token in query matches at least one field (case-insensitive). */
export function matchesQuery(query: string, fields: readonly (string | undefined | null)[]): boolean {
  const tokens = query.trim().toLowerCase().split(/\s+/).filter(Boolean);
  if (tokens.length === 0) return true;
  const haystack = fields
    .filter((f): f is string => Boolean(f))
    .join(" ")
    .toLowerCase();
  return tokens.every((t) => haystack.includes(t));
}

/** Filters items by optional year and free-text query. */
export function filterItems<T>(
  items: readonly T[],
  opts: {
    year?: number;
    query: string;
    getDates: (item: T) => readonly (string | undefined | null)[];
    getFields: (item: T) => readonly (string | undefined | null)[];
  },
): T[] {
  const { year, query, getDates, getFields } = opts;
  const hasQuery = query.trim().length > 0;
  if (year === undefined && !hasQuery) return [...items];
  return items.filter((item) => {
    if (year !== undefined && !getDates(item).some((d) => yearOf(d) === year)) return false;
    if (hasQuery && !matchesQuery(query, getFields(item))) return false;
    return true;
  });
}
