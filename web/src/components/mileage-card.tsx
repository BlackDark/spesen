import { PlusIcon, Trash2Icon } from "lucide-react";
import { FormField } from "@/components/form-field";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import type { TripFormState } from "@/lib/trip-form";
import { m } from "@/paraglide/messages";

type Journey = TripFormState["journeys"][number];

export function MileageCard({
  journeys,
  tripRange,
  onChange,
}: {
  journeys: Journey[];
  tripRange: { start: string; end: string };
  onChange: (journeys: Journey[]) => void;
}) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>{m.mileage_title()}</CardTitle>
        <CardDescription>{m.mileage_hint()}</CardDescription>
      </CardHeader>
      <CardContent className="grid gap-3">
        {journeys.map((j, i) => {
          const update = (patch: Partial<Journey>) =>
            onChange(journeys.map((x, k) => (k === i ? { ...x, ...patch } : x)));
          return (
            <div
              key={i}
              className="grid gap-2 rounded-lg border p-3 sm:grid-cols-[9rem_10rem_8rem_1fr_auto] sm:items-end"
            >
              <FormField label={m.date()}>
                <Input
                  type="date"
                  value={j.date}
                  min={tripRange.start}
                  max={tripRange.end}
                  onChange={(e) => update({ date: e.target.value })}
                  required
                />
              </FormField>
              <FormField label={m.vehicle()}>
                <NativeSelect
                  value={j.vehicle}
                  onChange={(e) => update({ vehicle: e.target.value as Journey["vehicle"] })}
                >
                  <option value="car">{m.vehicle_car()}</option>
                  <option value="other_motor_vehicle">{m.vehicle_other()}</option>
                </NativeSelect>
              </FormField>
              <FormField label={m.km_total()}>
                <Input
                  inputMode="decimal"
                  value={j.km}
                  onChange={(e) => update({ km: e.target.value })}
                  required
                />
              </FormField>
              <FormField label={m.description_optional()}>
                <Input
                  value={j.description ?? ""}
                  onChange={(e) => update({ description: e.target.value })}
                />
              </FormField>
              <div className="flex items-center justify-end">
                <Button
                  variant="ghost"
                  size="icon"
                  aria-label={m.remove()}
                  onClick={() => onChange(journeys.filter((_, k) => k !== i))}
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
            onChange([...journeys, { date: tripRange.start, vehicle: "car", distanceMeters: 0, km: "" }])
          }
        >
          <PlusIcon />
          {m.add_journey()}
        </Button>
      </CardContent>
    </Card>
  );
}
