import { describe, expect, it } from "vitest";
import { specialDays, withoutSchedule } from "./schedule";

const range = ["2025-09-01", "2025-09-02", "2025-09-03", "2025-09-04"];
const inTransit = (...dates: string[]) => Object.fromEntries(dates.map((d) => [d, "in_transit"]));

describe("specialDays", () => {
  it("finds the day between two nights in transit", () => {
    const nights = inTransit("2025-09-01", "2025-09-02");
    expect([...specialDays(range, { crossesDateLine: false, nights })]).toEqual(["2025-09-02"]);
  });
  it("ignores nights outside the trip", () => {
    const nights = inTransit("2025-08-31", "2025-09-01", "2025-09-03", "2025-09-04");
    expect(specialDays(range, { crossesDateLine: false, nights }).size).toBe(0);
  });
  it("covers every day across the date line", () => {
    expect([...specialDays(range, { crossesDateLine: true, nights: {} })]).toEqual(range);
  });
});

describe("withoutSchedule", () => {
  it("drops the confirmed location together with the day type", () => {
    const day = {
      date: "2025-09-02",
      lunch: true,
      dayType: "full",
      overrideCountry: "FR",
      overrideReason: "Flug",
    } as const;
    expect(withoutSchedule(day)).toMatchObject({ lunch: true, dayType: undefined, overrideCountry: "" });
  });
  it("keeps a plain location override", () => {
    const day = { date: "2025-09-02", overrideCountry: "FR", overrideReason: "Termin" };
    expect(withoutSchedule(day)).toBe(day);
  });
});
