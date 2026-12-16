import { useQuery } from "@tanstack/react-query";
import { ChevronDownIcon, InfoIcon } from "lucide-react";
import { useMemo, useState } from "react";
import { listLocationsOptions, listTripsOptions } from "@/api/gen/@tanstack/react-query.gen";
import type { DayDto, TripInput } from "@/api/gen/types.gen";
import { FormField } from "@/components/form-field";
import { ItineraryCard } from "@/components/itinerary-card";
import { LodgingCard } from "@/components/lodging-card";
import { MileageCard } from "@/components/mileage-card";
import { ProvidedMealsCard } from "@/components/provided-meals-card";
import { ScheduleCard } from "@/components/schedule-card";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { datesBetween, formatWeekday } from "@/lib/format";
import { specialDays } from "@/lib/schedule";
import { type TripFormState, toFormState, toTripInput } from "@/lib/trip-form";
import { m } from "@/paraglide/messages";

/** Longer ranges are typing errors, such as a half-entered year, and get no day lists. */
const maxTripDays = 366;

export function TripForm({
  initial,
  version,
  pending,
  onSubmit,
  submitLabel,
}: {
  initial?: TripInput;
  version?: number;
  pending?: boolean;
  onSubmit: (input: TripInput) => void;
  submitLabel: string;
}) {
  const [s, setS] = useState<TripFormState>(() => toFormState(initial));
  const set = <K extends keyof TripFormState>(k: K, v: TripFormState[K]) =>
    setS((prev) => ({ ...prev, [k]: v }));
  const range = useMemo(
    () => (s.startDate && s.endDate && s.endDate >= s.startDate ? datesBetween(s.startDate, s.endDate) : []),
    [s.startDate, s.endDate],
  );
  const nightDates = range.slice(0, -1);
  const special = useMemo(() => specialDays(range, s), [range, s]);
  const scheduleDates = range.filter(
    (d) => special.has(d) || (!!s.days[d]?.overrideCountry && !s.days[d].dayType),
  );
  const year = Number((s.startDate || new Date().toISOString()).slice(0, 4));
  const { data: locations = [] } = useQuery({
    ...listLocationsOptions({ query: { year } }),
    enabled: s.foreign || scheduleDates.length > 0,
  });
  const { data: trips = [] } = useQuery(listTripsOptions());
  const workLocations = [...new Set(trips.map((t) => t.workLocation).filter(Boolean))];
  const countries = useMemo(() => {
    const map = new Map<string, string>();
    for (const l of locations) if (l.country !== "DE") map.set(l.country, l.label);
    return [...map.entries()].sort((a, b) => a[1].localeCompare(b[1]));
  }, [locations]);

  const day = (d: string): DayDto => s.days[d] ?? { date: d };
  const setDay = (d: string, patch: Partial<DayDto>) =>
    set("days", { ...s.days, [d]: { ...day(d), ...patch } });

  const tooLong = range.length > maxTripDays;
  return (
    <form
      className="grid gap-5"
      onSubmit={(e) => {
        e.preventDefault();
        onSubmit(toTripInput(s, version));
      }}
    >
      <Card>
        <CardHeader>
          <CardTitle>{m.trip_basics()}</CardTitle>
        </CardHeader>
        <CardContent className="grid gap-4 sm:grid-cols-2">
          <FormField label={m.trip_purpose()} htmlFor="purpose" className="sm:col-span-2">
            <Input
              id="purpose"
              value={s.purpose}
              onChange={(e) => set("purpose", e.target.value)}
              required
              placeholder={m.trip_purpose_placeholder()}
            />
          </FormField>
          <FormField label={m.trip_destination()} htmlFor="destination">
            <Input
              id="destination"
              value={s.destination}
              onChange={(e) => set("destination", e.target.value)}
              placeholder={m.trip_destination_placeholder()}
            />
          </FormField>
          <FormField label={m.trip_project()} htmlFor="project">
            <Input id="project" value={s.project} onChange={(e) => set("project", e.target.value)} />
          </FormField>
          <FormField
            label={m.work_location()}
            htmlFor="workLocation"
            hint={m.work_location_hint()}
            className="sm:col-span-2"
          >
            <Input
              id="workLocation"
              list="work-locations"
              value={s.workLocation}
              onChange={(e) => set("workLocation", e.target.value)}
              maxLength={200}
            />
          </FormField>
          <datalist id="work-locations">
            {workLocations.map((name) => (
              <option key={name} value={name} />
            ))}
          </datalist>
          <div className="grid gap-2 sm:col-span-2">
            <div className="grid grid-cols-[1fr_7rem] gap-2 sm:grid-cols-[1fr_8rem_1fr_8rem]">
              <FormField label={m.trip_departure()} htmlFor="startDate">
                <Input
                  id="startDate"
                  type="date"
                  value={s.startDate}
                  onChange={(e) =>
                    setS({
                      ...s,
                      startDate: e.target.value,
                      endDate: s.endDate && s.endDate >= e.target.value ? s.endDate : e.target.value,
                    })
                  }
                  required
                />
              </FormField>
              <FormField label={m.time()} htmlFor="startTime">
                <Input
                  id="startTime"
                  type="time"
                  value={s.startTime}
                  onChange={(e) => set("startTime", e.target.value)}
                  required
                />
              </FormField>
              <FormField label={m.trip_return()} htmlFor="endDate">
                <Input
                  id="endDate"
                  type="date"
                  min={s.startDate}
                  value={s.endDate}
                  onChange={(e) => set("endDate", e.target.value)}
                  required
                />
              </FormField>
              <FormField label={m.time()} htmlFor="endTime">
                <Input
                  id="endTime"
                  type="time"
                  value={s.endTime}
                  onChange={(e) => set("endTime", e.target.value)}
                  required
                />
              </FormField>
            </div>
            <p className="flex gap-1.5 text-xs text-muted-foreground">
              <InfoIcon className="mt-0.5 size-3.5 shrink-0" />
              {m.trip_times_hint()}
            </p>
          </div>
          <label className="flex items-center gap-2 text-sm sm:col-span-2">
            <Checkbox checked={s.foreign} onCheckedChange={(checked) => set("foreign", checked)} />
            {m.trip_foreign()}
          </label>
          <label className="flex items-center gap-2 text-sm sm:col-span-2">
            <Checkbox
              checked={s.crossesDateLine}
              onCheckedChange={(checked) => set("crossesDateLine", checked)}
            />
            {m.trip_crosses_date_line()}
          </label>
        </CardContent>
      </Card>

      {s.foreign ? (
        <ItineraryCard
          stops={s.stops}
          departure={`${s.startDate}T${s.startTime}`}
          arrival={`${s.endDate}T${s.endTime}`}
          tz={s.tz}
          countries={countries}
          locations={locations}
          onChange={(stops) => set("stops", stops)}
        />
      ) : null}

      {nightDates.length > 0 && !tooLong ? (
        <LodgingCard dates={nightDates} nights={s.nights} onChange={(nights) => set("nights", nights)} />
      ) : null}

      {scheduleDates.length > 0 && !tooLong ? (
        <ScheduleCard
          days={scheduleDates.map(day)}
          special={special}
          countries={countries}
          locations={locations}
          onChange={setDay}
        />
      ) : null}

      {range.length > 0 && !tooLong ? <ProvidedMealsCard days={range.map(day)} onChange={setDay} /> : null}

      <MileageCard
        journeys={s.journeys}
        tripRange={{ start: s.startDate, end: s.endDate }}
        onChange={(journeys) => set("journeys", journeys)}
      />

      <details className="group rounded-xl border bg-card">
        <summary className="flex cursor-pointer list-none items-center justify-between px-4 py-3 text-sm font-medium sm:px-5">
          {m.advanced()}
          <ChevronDownIcon className="size-4 transition-transform group-open:rotate-180" />
        </summary>
        <div className="grid gap-4 border-t px-4 py-4 sm:px-5">
          <FormField label={m.notes()} htmlFor="notes">
            <Input id="notes" value={s.notes} onChange={(e) => set("notes", e.target.value)} />
          </FormField>
          <FormField label={m.time_zone()} htmlFor="tz" hint={m.time_zone_hint()}>
            <Input id="tz" value={s.tz} onChange={(e) => set("tz", e.target.value)} required />
          </FormField>
          <FormField
            label={m.three_month_assessment()}
            htmlFor="threeMonthAssessment"
            hint={m.three_month_assessment_hint()}
          >
            <Input
              id="threeMonthAssessment"
              value={s.threeMonthAssessment}
              onChange={(e) => set("threeMonthAssessment", e.target.value)}
              maxLength={500}
            />
          </FormField>
          {range.length > 0 && !tooLong ? (
            <div className="grid gap-2">
              <Label>{m.exclude_days()}</Label>
              <p className="text-xs text-muted-foreground">{m.exclude_days_hint()}</p>
              {range.map((d) => (
                <div key={d} className="grid gap-2 sm:grid-cols-[12rem_1fr] sm:items-center">
                  <label className="flex items-center gap-2 text-sm">
                    <Checkbox
                      checked={!!day(d).excluded}
                      onCheckedChange={(checked) => setDay(d, { excluded: checked })}
                    />
                    {formatWeekday(d)}
                  </label>
                  {day(d).excluded ? (
                    <Input
                      placeholder={m.reason()}
                      value={day(d).excludeReason ?? ""}
                      onChange={(e) => setDay(d, { excludeReason: e.target.value })}
                      required
                    />
                  ) : null}
                </div>
              ))}
            </div>
          ) : null}
        </div>
      </details>

      <div className="sticky bottom-20 z-10 flex justify-end md:bottom-4">
        <Button type="submit" size="lg" disabled={pending} className="shadow-lg">
          {submitLabel}
        </Button>
      </div>
    </form>
  );
}
