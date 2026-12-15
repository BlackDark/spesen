import type { DayDto } from "@/api/gen/types.gen";

/** The trip dates for which the server requires a confirmed schedule (C09). */
export function specialDays(
  range: string[],
  trip: { crossesDateLine: boolean; nights: Record<string, string> },
): Set<string> {
  if (trip.crossesDateLine) return new Set(range);
  const inTransit = (d?: string) => !!d && trip.nights[d] === "in_transit";
  return new Set(range.slice(1, -1).filter((d, i) => inTransit(range[i]) && inTransit(d)));
}

/** Removes a confirmed schedule; a location override without day type stays. */
export function withoutSchedule(day: DayDto): DayDto {
  if (!day.dayType) return day;
  return { ...day, dayType: undefined, overrideCountry: "", overrideCity: "", overrideReason: "" };
}
