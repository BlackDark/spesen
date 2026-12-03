import { ChevronLeftIcon, ChevronRightIcon } from "lucide-react";
import type * as React from "react";
import { useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import {
  monthNames,
  monthRange,
  monthSpanOf,
  type Period,
  pickSpan,
  quarterRange,
  quarterSpanOf,
  type Span,
} from "@/lib/format";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages";

const QUARTERS = [1, 2, 3, 4];

type Unit = "quarter" | "month";

/**
 * Year stepper with quarter and month toggles. Highlights follow the
 * period, so dates edited by hand clear them unless they match exactly;
 * a start date in another year moves the stepper to that year.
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
  const [year, setYear] = useState(() => Number(value.start.slice(0, 4)) || currentYear);
  const [anchor, setAnchor] = useState<{ unit: Unit; n: number } | null>(null);
  const [seenStart, setSeenStart] = useState(value.start);
  if (value.start !== seenStart) {
    setSeenStart(value.start);
    const startYear = Number(value.start.slice(0, 4));
    if (startYear && startYear !== year) {
      setYear(startYear);
      setAnchor(null);
    }
  }
  const quarters = quarterSpanOf(value, year);
  const months = monthSpanOf(value, year);
  const pick = (unit: Unit, n: number) => {
    const current = unit === "quarter" ? quarters : months;
    const live = anchor?.unit === unit && current?.first === anchor.n && current.last === anchor.n;
    const s = pickSpan(live ? anchor.n : null, n);
    setAnchor(live ? null : { unit, n });
    onChange((unit === "quarter" ? quarterRange : monthRange)(year, s.first, s.last));
  };
  const stepYear = (y: number) => {
    setYear(y);
    setAnchor(null);
  };
  return (
    <div className="grid gap-3">
      <div className="flex items-center justify-between">
        <span className="text-sm font-medium">{m.claim_period()}</span>
        <YearStepper year={year} max={currentYear} onChange={stepYear} />
      </div>
      <QuarterChips span={quarters} onPick={(q) => pick("quarter", q)} />
      <MonthGrid year={year} span={months} strong={!quarters} onPick={(n) => pick("month", n)} />
    </div>
  );
}

function YearStepper({ year, max, onChange }: { year: number; max: number; onChange: (y: number) => void }) {
  const previous = useRef<HTMLButtonElement>(null);
  const next = () => {
    onChange(year + 1);
    // The next button disables itself at the last year; keep keyboard focus in the stepper.
    if (year + 1 >= max) previous.current?.focus();
  };
  return (
    <div className="-mr-2 flex items-center gap-1">
      <Button
        ref={previous}
        variant="ghost"
        size="icon"
        className="size-8"
        aria-label={m.previous_year()}
        onClick={() => onChange(year - 1)}
      >
        <ChevronLeftIcon />
      </Button>
      <span className="w-12 text-center text-sm font-semibold tabular" aria-live="polite" aria-atomic="true">
        {year}
      </span>
      <Button
        variant="ghost"
        size="icon"
        className="size-8 disabled:opacity-30"
        aria-label={m.next_year()}
        disabled={year >= max}
        onClick={next}
      >
        <ChevronRightIcon />
      </Button>
    </div>
  );
}

function QuarterChips({ span, onPick }: { span: Span | null; onPick: (q: number) => void }) {
  const names = monthNames("short");
  return (
    <fieldset>
      <legend className="sr-only">{m.quarter()}</legend>
      <div className="grid grid-cols-4 rounded-lg border bg-card p-1">
        {QUARTERS.map((q) => {
          const band = bandOf(q, span);
          return (
            <SpanButton
              key={q}
              band={band}
              strong
              onClick={() => onPick(q)}
              className="grid gap-0.5 px-1 py-2"
            >
              <span className="text-sm font-semibold">Q{q}</span>{" "}
              <span className={cn("text-xs", band === "none" ? "text-muted-foreground" : "opacity-80")}>
                {names[(q - 1) * 3]}–{names[q * 3 - 1]}
              </span>
            </SpanButton>
          );
        })}
      </div>
    </fieldset>
  );
}

/** Two rows of six months; `strong` when no quarter carries the selection. */
function MonthGrid({
  year,
  span,
  strong,
  onPick,
}: {
  year: number;
  span: Span | null;
  strong: boolean;
  onPick: (n: number) => void;
}) {
  const short = monthNames("short");
  const long = monthNames("long");
  return (
    <fieldset>
      <legend className="mb-1.5 text-xs font-medium text-muted-foreground">{m.month()}</legend>
      <div className="grid grid-cols-6 gap-y-1">
        {short.map((name, i) => {
          const n = i + 1;
          return (
            <SpanButton
              key={n}
              band={bandOf(n, span, n <= 6 ? 1 : 7, n <= 6 ? 6 : 12)}
              strong={strong}
              aria-label={`${long[i]} ${year}`}
              onClick={() => onPick(n)}
              className="h-9 text-xs font-medium"
            >
              {name}
            </SpanButton>
          );
        })}
      </div>
    </fieldset>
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
        "relative text-center outline-none transition-colors focus-visible:z-10 focus-visible:ring-[3px] focus-visible:ring-ring/50",
        bandShape[band],
        selected &&
          (strong
            ? "bg-primary text-primary-foreground hover:bg-primary/90"
            : "bg-primary/20 text-foreground hover:bg-primary/30"),
        className,
      )}
      {...props}
    />
  );
}
