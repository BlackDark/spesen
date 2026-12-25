import { describe, expect, it } from "vitest";
import {
  datesBetween,
  formatMinor,
  monthRange,
  monthSpanOf,
  parseAmount,
  pickSpan,
  quarterOf,
  quarterRange,
  quarterSpanOf,
} from "./format";

describe("formatMinor", () => {
  it("uses the decimals of the currency", () => {
    const digits = (text: string) => text.replace(/[^\d.,]/g, "");
    expect(digits(formatMinor(100000, "JPY"))).toMatch(/^100[.,]000$/);
    expect(digits(formatMinor(1234, "USD"))).toMatch(/^12[.,]34$/);
    expect(digits(formatMinor(1234, "KWD"))).toMatch(/^1[.,]234$/);
  });
});

describe("parseAmount", () => {
  it("parses German and English decimals", () => {
    expect(parseAmount("12,50")).toBe(1250);
    expect(parseAmount("12.50")).toBe(1250);
    expect(parseAmount("1.234,56")).toBe(123456);
    expect(parseAmount("1,234.56")).toBe(123456);
    expect(parseAmount("178")).toBe(17800);
    expect(parseAmount("178 €")).toBe(17800);
  });
  it("respects the currency exponent", () => {
    expect(parseAmount("1000", 0)).toBe(1000);
    expect(parseAmount("1,5", 0)).toBeNull();
    expect(parseAmount("1.234", 3)).toBe(1234);
  });
  it("rejects garbage", () => {
    expect(parseAmount("abc")).toBeNull();
    expect(parseAmount("")).toBeNull();
    expect(parseAmount("1,234,5")).toBeNull();
  });
});

describe("periods", () => {
  it("finds quarters", () => {
    expect(quarterOf("2026-05-17")).toEqual({ start: "2026-04-01", end: "2026-06-30" });
    expect(quarterOf("2026-12-31")).toEqual({ start: "2026-10-01", end: "2026-12-31" });
    expect(quarterOf("2026-01-01")).toEqual({ start: "2026-01-01", end: "2026-03-31" });
  });
  it("builds quarter and month ranges", () => {
    expect(quarterRange(2026, 1, 2)).toEqual({ start: "2026-01-01", end: "2026-06-30" });
    expect(quarterRange(2025, 4, 4)).toEqual({ start: "2025-10-01", end: "2025-12-31" });
    expect(monthRange(2028, 2, 2)).toEqual({ start: "2028-02-01", end: "2028-02-29" });
    expect(monthRange(2026, 1, 12)).toEqual({ start: "2026-01-01", end: "2026-12-31" });
  });
  it("recognises spans of whole months and quarters", () => {
    const h1 = { start: "2026-01-01", end: "2026-06-30" };
    expect(monthSpanOf(h1, 2026)).toEqual({ first: 1, last: 6 });
    expect(quarterSpanOf(h1, 2026)).toEqual({ first: 1, last: 2 });
    expect(monthSpanOf(h1, 2025)).toBeNull();
    const febMar = { start: "2026-02-01", end: "2026-03-31" };
    expect(monthSpanOf(febMar, 2026)).toEqual({ first: 2, last: 3 });
    expect(quarterSpanOf(febMar, 2026)).toBeNull();
    expect(monthSpanOf({ start: "2026-01-02", end: "2026-06-30" }, 2026)).toBeNull();
    expect(monthSpanOf({ start: "2026-01-01", end: "2026-06-29" }, 2026)).toBeNull();
    expect(monthSpanOf({ start: "2025-12-01", end: "2026-01-31" }, 2026)).toBeNull();
    expect(monthSpanOf({ start: "2026-07-01", end: "2026-03-31" }, 2026)).toBeNull();
    expect(monthSpanOf({ start: "", end: "2026-03-31" }, 2026)).toBeNull();
    expect(monthSpanOf({ start: "2026-xx-01", end: "2026-03-31" }, 2026)).toBeNull();
    expect(monthSpanOf({ start: "2028-02-01", end: "2028-02-28" }, 2028)).toBeNull();
    expect(monthSpanOf({ start: "2028-02-01", end: "2028-02-29" }, 2028)).toEqual({ first: 2, last: 2 });
  });
  it("selects ranges by clicks", () => {
    expect(pickSpan(null, 4)).toEqual({ first: 4, last: 4 });
    expect(pickSpan(1, 2)).toEqual({ first: 1, last: 2 });
    expect(pickSpan(3, 1)).toEqual({ first: 1, last: 3 });
    expect(pickSpan(2, 2)).toEqual({ first: 2, last: 2 });
  });
  it("lists dates across months", () => {
    expect(datesBetween("2026-03-30", "2026-04-01")).toEqual(["2026-03-30", "2026-03-31", "2026-04-01"]);
  });
});
