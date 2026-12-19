import { describe, expect, it } from "vitest";
import { collectYears, filterItems, matchesQuery, parseYearParam, yearOf } from "./list-filter";

describe("yearOf", () => {
  it("extracts the 4-digit year from ISO dates and timestamps", () => {
    expect(yearOf("2026-05-04")).toBe(2026);
    expect(yearOf("2025-12-31T23:59:00Z")).toBe(2025);
    expect(yearOf("")).toBeNull();
    expect(yearOf(undefined)).toBeNull();
    expect(yearOf("invalid")).toBeNull();
  });
});

describe("parseYearParam", () => {
  it("accepts 4-digit year numbers and strings", () => {
    expect(parseYearParam(2026)).toBe(2026);
    expect(parseYearParam("2026")).toBe(2026);
    expect(parseYearParam("26")).toBeUndefined();
    expect(parseYearParam("2026-01")).toBeUndefined();
    expect(parseYearParam(999)).toBeUndefined();
    expect(parseYearParam(undefined)).toBeUndefined();
  });
});

describe("collectYears", () => {
  it("returns unique years sorted newest first, including multi-year spans", () => {
    const trips = [
      { start: "2024-03-01", end: "2024-03-02" },
      { start: "2025-12-30", end: "2026-01-02" },
      { start: "2026-05-10", end: "2026-05-12" },
    ];
    expect(collectYears(trips, (t) => [t.start, t.end])).toEqual([2026, 2025, 2024]);
  });
});

describe("matchesQuery", () => {
  it("matches case-insensitively across multiple tokens and fields", () => {
    expect(matchesQuery("", ["Hamburg"])).toBe(true);
    expect(matchesQuery("   ", ["Hamburg"])).toBe(true);
    expect(matchesQuery("hamburg", ["Kundentermin", "Hamburg"])).toBe(true);
    expect(matchesQuery("kunde hamburg", ["Kundentermin", "Hamburg"])).toBe(true);
    expect(matchesQuery("kunde berlin", ["Kundentermin", "Hamburg"])).toBe(false);
    expect(matchesQuery("db", [undefined, null, "Deutsche Bahn (DB)"])).toBe(true);
  });
});

describe("filterItems", () => {
  const items = [
    { id: 1, date: "2025-11-10", title: "Messe Berlin", supplier: "DB" },
    { id: 2, date: "2026-02-14", title: "Kundentermin Hamburg", supplier: "Hotel Nord" },
    { id: 3, date: "2026-04-01", title: "Messe München", supplier: "DB" },
  ];

  it("filters by year and query together", () => {
    const out = filterItems(items, {
      year: 2026,
      query: "messe",
      getDates: (i) => [i.date],
      getFields: (i) => [i.title, i.supplier],
    });
    expect(out.map((i) => i.id)).toEqual([3]);
  });

  it("returns all items when no filters are active", () => {
    const out = filterItems(items, {
      year: undefined,
      query: "",
      getDates: (i) => [i.date],
      getFields: (i) => [i.title, i.supplier],
    });
    expect(out.map((i) => i.id)).toEqual([1, 2, 3]);
  });
});
