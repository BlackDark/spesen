import type { DayDto, JourneyDto, NightDto, StopDto, TripInput } from "@/api/gen/types.gen";
import { datesBetween, minorToInput, parseAmount } from "@/lib/format";
import { specialDays, withoutSchedule } from "@/lib/schedule";

const defaultTZ = "Europe/Berlin";

export type TripFormState = {
  purpose: string;
  destination: string;
  project: string;
  notes: string;
  workLocation: string;
  threeMonthAssessment: string;
  startDate: string;
  startTime: string;
  endDate: string;
  endTime: string;
  tz: string;
  foreign: boolean;
  crossesDateLine: boolean;
  stops: StopDto[];
  days: Record<string, DayDto>;
  nights: Record<string, string>;
  journeys: (JourneyDto & { km: string })[];
};

/** Editable copy of a stored trip, or an empty form. */
export function toFormState(t?: TripInput): TripFormState {
  const days: Record<string, DayDto> = {};
  for (const d of t?.days ?? []) days[d.date] = d;
  const nights: Record<string, string> = {};
  for (const n of t?.nights ?? []) nights[n.date] = n.kind;
  return {
    purpose: t?.purpose ?? "",
    destination: t?.destination ?? "",
    project: t?.project ?? "",
    notes: t?.notes ?? "",
    workLocation: t?.workLocation ?? "",
    threeMonthAssessment: t?.threeMonthAssessment ?? "",
    startDate: t?.start.slice(0, 10) ?? "",
    startTime: t?.start.slice(11, 16) ?? "08:00",
    endDate: t?.end.slice(0, 10) ?? "",
    endTime: t?.end.slice(11, 16) ?? "18:00",
    tz: t?.startTz ?? defaultTZ,
    foreign: (t?.stops?.length ?? 0) > 0,
    crossesDateLine: t?.crossesDateLine ?? false,
    stops: t?.stops ?? [],
    days,
    nights,
    journeys: (t?.journeys ?? []).map((j) => ({
      ...j,
      km: minorToInput(j.distanceMeters, 3).replace(/[.,]?0+$/, ""),
    })),
  };
}

/** Builds the API input; only days with entries are sent. */
export function toTripInput(s: TripFormState, version?: number): TripInput {
  const range = s.startDate && s.endDate ? datesBetween(s.startDate, s.endDate) : [];
  const special = specialDays(range, s);
  const days = range
    .map((d) => s.days[d])
    .map((d) => (d && !special.has(d.date) ? withoutSchedule(d) : d))
    .filter(
      (d): d is DayDto => !!d && (d.breakfast || d.lunch || d.dinner || d.excluded || !!d.overrideCountry),
    );
  const nights: NightDto[] = range
    .slice(0, -1)
    .filter((d) => s.nights[d])
    .map((d) => ({ date: d, kind: s.nights[d] as NightDto["kind"] }));
  return {
    purpose: s.purpose,
    destination: s.destination || undefined,
    project: s.project || undefined,
    notes: s.notes || undefined,
    workLocation: s.workLocation || undefined,
    threeMonthAssessment: s.threeMonthAssessment || undefined,
    start: `${s.startDate}T${s.startTime}`,
    startTz: s.tz,
    end: `${s.endDate}T${s.endTime}`,
    endTz: s.tz,
    stops: s.foreign ? s.stops : [],
    crossesDateLine: s.crossesDateLine,
    days,
    nights,
    journeys: s.journeys
      .filter((j) => j.km)
      .map((j) => ({
        date: j.date || s.startDate,
        vehicle: j.vehicle,
        distanceMeters: parseAmount(j.km, 3) ?? 0,
        description: j.description || undefined,
      })),
    version,
  };
}
