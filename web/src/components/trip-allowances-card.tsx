import type { Day } from "@/api/gen/types.gen";
import { Money } from "@/components/common";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { formatCents, formatWeekday } from "@/lib/format";
import { m } from "@/paraglide/messages";

const dayTypeLabel = (t: string): string =>
  ({
    full: m.day_full(),
    partial: m.day_partial(),
    one_day: m.day_one_day(),
    none: m.day_none(),
    assigned_elsewhere: m.day_assigned(),
  })[t] ?? t;

const mealLabel = (meal: string): string =>
  ({ breakfast: m.breakfast(), lunch: m.lunch(), dinner: m.dinner() })[meal] ?? meal;

/** The meal allowance of every travel day with its deductions. */
export function TripAllowancesCard({ days, total }: { days: Day[]; total: number }) {
  return (
    <Card>
      <CardHeader className="flex-row items-center justify-between">
        <div className="grid gap-1">
          <CardTitle>{m.meals_allowance()}</CardTitle>
          <CardDescription>{m.meals_allowance_hint()}</CardDescription>
        </div>
        <Money cents={total} strong />
      </CardHeader>
      <CardContent className="grid gap-0 pt-2">
        {days.map((d) => (
          <div key={d.date} className="grid gap-1 border-b py-2.5 text-sm last:border-0">
            <div className="flex items-center justify-between gap-3">
              <div className="grid">
                <span className="font-medium">{formatWeekday(d.date)}</span>
                <span className="text-xs text-muted-foreground">
                  {dayTypeLabel(d.type)} · {d.location.city ? `${d.location.city}, ` : ""}
                  {d.location.country}
                  {d.type === "one_day" || d.type === "none"
                    ? ` · ${Math.floor(d.absenceMinutes / 60)}:${String(d.absenceMinutes % 60).padStart(2, "0")} h`
                    : ""}
                </span>
              </div>
              <Money cents={d.payable} strong />
            </div>
            {d.overrideReason ? (
              <span className="wrap-anywhere text-xs text-muted-foreground">
                {m.location_confirmed({ reason: d.overrideReason })}
              </span>
            ) : null}
            {d.base > 0 || d.deductions.length ? (
              <div className="flex flex-wrap gap-x-3 gap-y-0.5 text-xs text-muted-foreground">
                <span>
                  {m.allowance()} {formatCents(d.base)}
                </span>
                {d.deductions.map((x) => (
                  <span key={x.meal}>
                    − {mealLabel(x.meal)} {formatCents(x.amount)}
                    {x.contribution > 0 ? ` (${m.contribution()} ${formatCents(x.contribution)})` : ""}
                  </span>
                ))}
                {d.excluded ? <span>{m.excluded()}</span> : null}
                {d.allocatedTo ? <span>{m.allocated_to_other()}</span> : null}
                {d.frozenElsewhere > 0 ? (
                  <span>{m.frozen_elsewhere({ amount: formatCents(d.frozenElsewhere) })}</span>
                ) : null}
                <span className="opacity-70">[{d.ruleIds.join(", ")}]</span>
              </div>
            ) : null}
          </div>
        ))}
      </CardContent>
    </Card>
  );
}
