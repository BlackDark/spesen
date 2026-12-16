import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Label } from "@/components/ui/label";
import { NativeSelect } from "@/components/ui/native-select";
import { formatWeekday } from "@/lib/format";
import { m } from "@/paraglide/messages";

export const nightKinds = () =>
  [
    { value: "private_actual", label: m.night_private_actual(), hint: m.night_private_actual_hint() },
    {
      value: "private_allowance",
      label: m.night_private_allowance(),
      hint: m.night_private_allowance_hint(),
    },
    { value: "employer", label: m.night_employer(), hint: m.night_employer_hint() },
    { value: "in_transit", label: m.night_in_transit(), hint: m.night_in_transit_hint() },
    { value: "none", label: m.night_none(), hint: m.night_none_hint() },
    { value: "private_none", label: m.night_private_none(), hint: m.night_private_none_hint() },
  ] as const;

export function LodgingCard({
  dates,
  nights,
  onChange,
}: {
  dates: string[];
  nights: Record<string, string>;
  onChange: (nights: Record<string, string>) => void;
}) {
  const options = (
    <>
      <option value="">{m.choose()}</option>
      {nightKinds().map((k) => (
        <option key={k.value} value={k.value}>
          {k.label}
        </option>
      ))}
    </>
  );
  return (
    <Card>
      <CardHeader>
        <CardTitle>{m.lodging_title()}</CardTitle>
        <CardDescription>{m.lodging_hint()}</CardDescription>
      </CardHeader>
      <CardContent className="grid gap-3">
        {dates.length > 1 ? (
          <div className="flex flex-wrap items-center gap-2 text-sm">
            <Label htmlFor="all-nights" className="font-normal text-muted-foreground">
              {m.set_all_nights()}
            </Label>
            <NativeSelect
              id="all-nights"
              className="w-auto"
              value=""
              onChange={(e) =>
                e.target.value && onChange(Object.fromEntries(dates.map((d) => [d, e.target.value])))
              }
            >
              {options}
            </NativeSelect>
          </div>
        ) : null}
        {dates.map((d) => (
          <div key={d} className="grid gap-1.5 sm:grid-cols-[12rem_1fr] sm:items-center">
            <Label htmlFor={`night-${d}`}>{m.night_of({ date: formatWeekday(d) })}</Label>
            <NativeSelect
              id={`night-${d}`}
              value={nights[d] ?? ""}
              onChange={(e) => onChange({ ...nights, [d]: e.target.value })}
              aria-invalid={!nights[d]}
              required
            >
              {options}
            </NativeSelect>
          </div>
        ))}
      </CardContent>
    </Card>
  );
}
