import { PlusIcon, Trash2Icon } from "lucide-react";
import type { LocationOption, StopDto } from "@/api/gen/types.gen";
import { FormField } from "@/components/form-field";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { m } from "@/paraglide/messages";

export function ItineraryCard({
  stops,
  departure,
  arrival,
  tz,
  countries,
  locations,
  onChange,
}: {
  stops: StopDto[];
  departure: string;
  arrival: string;
  tz: string;
  countries: [string, string][];
  locations: LocationOption[];
  onChange: (stops: StopDto[]) => void;
}) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>{m.trip_itinerary()}</CardTitle>
        <CardDescription>{m.trip_itinerary_hint()}</CardDescription>
      </CardHeader>
      <CardContent className="grid gap-3">
        {stops.map((st, i) => {
          const cities = locations.filter((l) => l.country === st.country && l.city);
          const update = (patch: Partial<StopDto>) =>
            onChange(stops.map((x, j) => (j === i ? { ...x, ...patch } : x)));
          return (
            <div
              key={i}
              className="grid gap-2 rounded-lg border p-3 sm:grid-cols-[1fr_1fr_1fr_auto] sm:items-end"
            >
              <FormField label={m.stop_arrival()}>
                <Input
                  type="datetime-local"
                  value={st.arrival}
                  min={departure}
                  max={arrival}
                  onChange={(e) => update({ arrival: e.target.value })}
                  required
                />
              </FormField>
              <FormField label={m.country()}>
                <NativeSelect
                  value={st.country}
                  onChange={(e) => update({ country: e.target.value, city: "" })}
                  required
                >
                  <option value="">{m.choose()}</option>
                  <option value="DE">{m.germany()}</option>
                  {countries.map(([iso, label]) => (
                    <option key={iso} value={iso}>
                      {label}
                    </option>
                  ))}
                </NativeSelect>
              </FormField>
              <FormField label={m.city_optional()}>
                <NativeSelect
                  value={st.city ?? ""}
                  onChange={(e) => update({ city: e.target.value })}
                  disabled={!cities.length}
                >
                  <option value="">{m.city_other()}</option>
                  {cities.map((c) => (
                    <option key={c.city} value={c.city}>
                      {c.city}
                    </option>
                  ))}
                </NativeSelect>
              </FormField>
              <div className="flex items-center justify-between gap-3 sm:justify-end">
                <label className="flex items-center gap-2 text-sm">
                  <Checkbox
                    checked={st.business ?? true}
                    onCheckedChange={(checked) => update({ business: checked })}
                  />
                  {m.stop_business()}
                </label>
                <Button
                  variant="ghost"
                  size="icon"
                  aria-label={m.remove()}
                  onClick={() => onChange(stops.filter((_, j) => j !== i))}
                >
                  <Trash2Icon />
                </Button>
              </div>
            </div>
          );
        })}
        <Button
          variant="outline"
          className="justify-self-start"
          onClick={() =>
            onChange([
              ...stops,
              {
                arrival: stops.at(-1)?.arrival ?? departure,
                tz,
                country: "",
                city: "",
                business: true,
              },
            ])
          }
        >
          <PlusIcon />
          {m.add_stop()}
        </Button>
      </CardContent>
    </Card>
  );
}
