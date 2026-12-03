import { ChevronLeftIcon, ChevronRightIcon } from "lucide-react";
import type * as React from "react";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import {
  monthRange,
  monthSpanOf,
  type Period,
  pickSpan,
  quarterRange,
  quarterSpanOf,
  type Span,
  shortMonthNames,
} from "@/lib/format";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages";

const QUARTERS = [1, 2, 3, 4];

type Unit = "quarter" | "month";

/**
 * Year stepper with quarter and month toggles. Highlights follow the
 * period, so dates edited by hand clear them unless they match exactly.
 */
export function PeriodPicker({
  value,
  onChange,
  today,
}: {
  value: Period;
  onChange: (p: Period) => void;
  today: string;
}) {
  const currentYear = Number(today.slice(0, 4));
  const [year, setYear] = useState(() => Number(value.start.slice(0, 4)));
  const quarters = quarterSpanOf(value, year);
  const months = monthSpanOf(value, year);
  const monthNames = shortMonthNames();
  const [anchor, setAnchor] = useState<{ unit: Unit; n: number } | null>(null);
  const pick = (unit: Unit, n: number) => {
    const current = unit === "quarter" ? quarters : months;
    const live = anchor?.unit === unit && current?.first === anchor.n && current.last === anchor.n;
    const s = pickSpan(live ? anchor.n : null, n);
    setAnchor(live ? null : { unit, n });
    onChange((unit === "quarter" ? quarterRange : monthRange)(year, s.first, s.last));
  };
  return (
    <div className="grid gap-3">
      <div className="flex items-center justify-between">
        <span className="text-sm font-medium">{m.claim_period()}</span>
        <div className="flex items-center gap-1">
          <Button
            variant="ghost"
            size="icon"
            className="size-8"
            aria-label={m.previous_year()}
            onClick={() => setYear(year - 1)}
          >
            <ChevronLeftIcon />
          </Button>
          <span className="w-12 text-center text-sm font-semibold tabular" aria-live="polite">
            {year}
          </span>
          <Button
            variant="ghost"
            size="icon"
            className="size-8"
            aria-label={m.next_year()}
            disabled={year >= currentYear}
            onClick={() => setYear(year + 1)}
          >
            <ChevronRightIcon />
          </Button>
        </div>
      </div>
      <fieldset className="grid grid-cols-4 rounded-lg border bg-card p-1">
        <legend className="sr-only">{m.quarter()}</legend>
        {QUARTERS.map((q) => {
          const band = bandOf(q, quarters);
          return (
            <SpanButton
              key={q}
              band={band}
              strong
              onClick={() => pick("quarter", q)}
              className="grid gap-0.5 px-1 py-2"
            >
              <span className="text-sm font-semibold">Q{q}</span>
              <span className={cn("text-xs", band === "none" ? "text-muted-foreground" : "opacity-80")}>
                {monthNames[(q - 1) * 3]}–{monthNames[q * 3 - 1]}
              </span>
            </SpanButton>
          );
        })}
      </fieldset>
      <fieldset>
        <legend className="mb-1.5 text-xs font-medium text-muted-foreground">{m.month()}</legend>
        <div className="grid grid-cols-6 gap-y-1">
          {monthNames.map((name, i) => (
            <SpanButton
              key={name}
              band={bandOf(i + 1, months, i < 6 ? 1 : 7, i < 6 ? 6 : 12)}
              onClick={() => pick("month", i + 1)}
              className="h-9 text-xs font-medium"
            >
              {name}
            </SpanButton>
          ))}
        </div>
      </fieldset>
    </div>
  );
}

type Band = "none" | "single" | "start" | "middle" | "end";

/** Position of n in the span; a row break (rowStart/rowEnd) rounds the band's corners there. */
function bandOf(n: number, span: Span | null, rowStart = 0, rowEnd = Number.POSITIVE_INFINITY): Band {
  if (!span || n < span.first || n > span.last) return "none";
  const start = n === span.first || n === rowStart;
  const end = n === span.last || n === rowEnd;
  if (start && end) return "single";
  if (start) return "start";
  if (end) return "end";
  return "middle";
}

const bandShape: Record<Band, string> = {
  none: "rounded-md hover:bg-accent",
  single: "rounded-md",
  start: "rounded-l-md",
  middle: "",
  end: "rounded-r-md",
};

function SpanButton({
  band,
  strong,
  className,
  ...props
}: { band: Band; strong?: boolean } & React.ComponentProps<"button">) {
  const selected = band !== "none";
  return (
    <button
      type="button"
      aria-pressed={selected}
      className={cn(
        "text-center outline-none transition-colors focus-visible:ring-[3px] focus-visible:ring-ring/50",
        bandShape[band],
        selected && (strong ? "bg-primary text-primary-foreground" : "bg-primary/20 text-foreground"),
        className,
      )}
      {...props}
    />
  );
}
