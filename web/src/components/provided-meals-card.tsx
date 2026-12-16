import { useState } from "react";
import type { DayDto } from "@/api/gen/types.gen";
import { FormField } from "@/components/form-field";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { formatWeekday, minorToInput, parseAmount } from "@/lib/format";
import { m } from "@/paraglide/messages";

export function ProvidedMealsCard({
  days,
  onChange,
}: {
  days: DayDto[];
  onChange: (date: string, patch: Partial<DayDto>) => void;
}) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>{m.meals_title()}</CardTitle>
        <CardDescription>{m.meals_hint()}</CardDescription>
      </CardHeader>
      <CardContent className="grid gap-1">
        <div className="hidden grid-cols-[1fr_repeat(3,5.5rem)] gap-2 pb-1 text-xs font-medium text-muted-foreground sm:grid">
          <span />
          <span className="text-center">{m.breakfast()}</span>
          <span className="text-center">{m.lunch()}</span>
          <span className="text-center">{m.dinner()}</span>
        </div>
        {days.map((d) => (
          <DayRow key={d.date} day={d} onChange={(patch) => onChange(d.date, patch)} />
        ))}
      </CardContent>
    </Card>
  );
}

function DayRow({ day, onChange }: { day: DayDto; onChange: (p: Partial<DayDto>) => void }) {
  const [showContrib, setShowContrib] = useState(
    !!(day.contribBreakfast || day.contribLunch || day.contribDinner),
  );
  const meal = (key: "breakfast" | "lunch" | "dinner", label: string) => (
    <label className="flex items-center justify-center gap-2 rounded-md border px-2 py-2 text-sm has-[:checked]:border-primary has-[:checked]:bg-accent sm:border-0 sm:py-1.5 sm:has-[:checked]:bg-transparent">
      <Checkbox
        checked={!!day[key]}
        onCheckedChange={(checked) =>
          onChange({ [key]: checked, ...(checked ? {} : { [`${key}Origin`]: "" }) })
        }
      />
      <span className="sm:sr-only">{label}</span>
    </label>
  );
  const contrib = (key: "contribBreakfast" | "contribLunch" | "contribDinner", label: string) => (
    <FormField label={label}>
      <Input
        inputMode="decimal"
        placeholder="0,00"
        defaultValue={minorToInput(day[key] || null)}
        onBlur={(e) => onChange({ [key]: parseAmount(e.target.value) ?? 0 })}
      />
    </FormField>
  );
  const origins = [day.breakfastOrigin, day.lunchOrigin, day.dinnerOrigin];
  const suggestedFrom = [
    origins.some((o) => o?.startsWith("hotel:")) && m.meal_from_hotel(),
    origins.some((o) => o?.startsWith("hospitality:")) && m.meal_from_hospitality(),
  ].filter(Boolean);
  return (
    <div className="grid gap-2 border-b py-2 last:border-0">
      <div className="grid grid-cols-3 items-center gap-2 sm:grid-cols-[1fr_repeat(3,5.5rem)]">
        <div className="col-span-3 flex items-center justify-between gap-2 sm:col-span-1">
          <span className="text-sm font-medium">{formatWeekday(day.date)}</span>
          <span className="flex items-center gap-2">
            {suggestedFrom.length ? (
              <span className="text-xs text-muted-foreground">{suggestedFrom.join(", ")}</span>
            ) : null}
            <Button
              variant="link"
              className="h-auto border-0 p-0 text-xs font-normal"
              aria-expanded={showContrib}
              onClick={() => setShowContrib(!showContrib)}
            >
              {m.contribution()}
            </Button>
          </span>
        </div>
        {meal("breakfast", m.breakfast())}
        {meal("lunch", m.lunch())}
        {meal("dinner", m.dinner())}
      </div>
      {showContrib ? (
        <div className="grid grid-cols-3 gap-2">
          {contrib("contribBreakfast", m.breakfast())}
          {contrib("contribLunch", m.lunch())}
          {contrib("contribDinner", m.dinner())}
        </div>
      ) : null}
    </div>
  );
}
