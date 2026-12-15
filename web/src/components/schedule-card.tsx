import type { DayDto, LocationOption } from "@/api/gen/types.gen";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Field, Input, Select } from "@/components/ui/input";
import { formatWeekday } from "@/lib/format";
import { m } from "@/paraglide/messages";

export function ScheduleCard({
  days,
  special,
  countries,
  locations,
  onChange,
}: {
  days: DayDto[];
  special: Set<string>;
  countries: [string, string][];
  locations: LocationOption[];
  onChange: (date: string, patch: Partial<DayDto>) => void;
}) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>{m.schedule_title()}</CardTitle>
        <CardDescription>{m.schedule_hint()}</CardDescription>
      </CardHeader>
      <CardContent className="grid gap-3">
        {days.map((day) => {
          const cities = locations.filter((l) => l.country === day.overrideCountry && l.city);
          const selectCountry = (country: string) =>
            onChange(day.date, {
              overrideCountry: country,
              overrideCity: "",
              ...(country ? {} : { dayType: undefined, overrideReason: "" }),
            });
          return (
            <fieldset key={day.date} className="grid gap-2 rounded-lg border p-3 sm:grid-cols-2">
              <legend className="px-1 text-sm font-medium">{formatWeekday(day.date)}</legend>
              <Field label={m.country()} htmlFor={`country-${day.date}`}>
                <Select
                  id={`country-${day.date}`}
                  value={day.overrideCountry ?? ""}
                  onChange={(e) => selectCountry(e.target.value)}
                >
                  <option value="">{m.choose()}</option>
                  <option value="DE">{m.germany()}</option>
                  {countries.map(([iso, label]) => (
                    <option key={iso} value={iso}>
                      {label}
                    </option>
                  ))}
                </Select>
              </Field>
              <Field label={m.city_optional()} htmlFor={`city-${day.date}`}>
                <Select
                  id={`city-${day.date}`}
                  value={day.overrideCity ?? ""}
                  onChange={(e) => onChange(day.date, { overrideCity: e.target.value })}
                  disabled={!cities.length}
                >
                  <option value="">{m.city_other()}</option>
                  {cities.map((c) => (
                    <option key={c.city} value={c.city}>
                      {c.city}
                    </option>
                  ))}
                </Select>
              </Field>
              {day.overrideCountry ? (
                <>
                  {special.has(day.date) ? (
                    <Field label={m.schedule_day_type()} htmlFor={`type-${day.date}`}>
                      <Select
                        id={`type-${day.date}`}
                        value={day.dayType ?? ""}
                        onChange={(e) =>
                          onChange(day.date, { dayType: e.target.value as NonNullable<DayDto["dayType"]> })
                        }
                        required
                      >
                        <option value="">{m.choose()}</option>
                        <option value="full">{m.day_full()}</option>
                        <option value="partial">{m.day_partial()}</option>
                        <option value="none">{m.day_none()}</option>
                      </Select>
                    </Field>
                  ) : null}
                  <Field label={m.reason()} htmlFor={`reason-${day.date}`}>
                    <Input
                      id={`reason-${day.date}`}
                      value={day.overrideReason ?? ""}
                      onChange={(e) => onChange(day.date, { overrideReason: e.target.value })}
                      required
                    />
                  </Field>
                </>
              ) : null}
            </fieldset>
          );
        })}
      </CardContent>
    </Card>
  );
}
