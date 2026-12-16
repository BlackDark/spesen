import { Link } from "@tanstack/react-router";
import { MinusIcon, PlusIcon } from "lucide-react";
import type { ClaimItemBody, Preview } from "@/api/gen/types.gen";
import { costTypeLabel, Money } from "@/components/common";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { formatDate, formatRange } from "@/lib/format";
import { m } from "@/paraglide/messages";

/** The trips, outlays and advances of a claim and, for a draft, what could be added. */
export function ClaimItems({
  p,
  onToggle,
}: {
  p: Preview;
  onToggle: (kind: ClaimItemBody["kind"], id: number, include: boolean) => void;
}) {
  const draft = p.claim.status === "draft";
  return (
    <>
      <Card>
        <CardHeader>
          <CardTitle>{m.travel_reimbursement()}</CardTitle>
        </CardHeader>
        <CardContent className="pt-2">
          {p.trips.length === 0 ? (
            <p className="text-sm text-muted-foreground">{m.no_trips_in_claim()}</p>
          ) : null}
          <ul className="divide-y">
            {p.trips.map((t) => (
              <li key={t.trip.id} className="flex items-center gap-3 py-2.5">
                <Link
                  to="/trips/$tripId"
                  params={{ tripId: String(t.trip.id) }}
                  className="grid min-w-0 flex-1 hover:underline"
                >
                  <span className="truncate text-sm font-medium">{t.trip.purpose}</span>
                  <span className="text-xs text-muted-foreground">
                    {formatRange(t.trip.start, t.trip.end)}
                  </span>
                </Link>
                <Money cents={t.result.totals.total} strong />
                {draft ? <RemoveButton onClick={() => onToggle("trip", t.trip.id, false)} /> : null}
              </li>
            ))}
          </ul>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>{m.standalone_outlays()}</CardTitle>
        </CardHeader>
        <CardContent className="pt-2">
          {p.outlays.length === 0 ? (
            <p className="text-sm text-muted-foreground">{m.no_outlays_in_claim()}</p>
          ) : null}
          <ul className="divide-y">
            {p.outlays.map((o) => (
              <li key={o.expense.id} className="flex items-center gap-3 py-2.5">
                <div className="grid min-w-0 flex-1">
                  <span className="truncate text-sm font-medium">
                    {o.expense.description || o.expense.supplier}
                  </span>
                  <span className="text-xs text-muted-foreground">
                    {formatDate(o.expense.date)} · {costTypeLabel(o.expense.costType)}
                  </span>
                </div>
                <Money cents={o.result.reimbursable} strong />
                {draft ? <RemoveButton onClick={() => onToggle("outlay", o.expense.id, false)} /> : null}
              </li>
            ))}
          </ul>
        </CardContent>
      </Card>

      {p.advances.length ? (
        <Card>
          <CardHeader>
            <CardTitle>{m.advances()}</CardTitle>
          </CardHeader>
          <CardContent className="pt-2">
            <ul className="divide-y">
              {p.advances.map((a) => (
                <li key={a.id} className="flex items-center gap-3 py-2.5 text-sm">
                  <span className="flex-1">
                    {formatDate(a.date)}
                    {a.note ? ` · ${a.note}` : ""}
                  </span>
                  <Money cents={-a.amount} />
                  {draft ? <RemoveButton onClick={() => onToggle("advance", a.id, false)} /> : null}
                </li>
              ))}
            </ul>
          </CardContent>
        </Card>
      ) : null}

      {draft &&
      (p.suggestions.trips.length || p.suggestions.outlays.length || p.suggestions.advances.length) ? (
        <Card className="border-dashed">
          <CardHeader>
            <CardTitle>{m.suggestions()}</CardTitle>
            <CardDescription>{m.suggestions_hint()}</CardDescription>
          </CardHeader>
          <CardContent className="grid gap-1 pt-2">
            {p.suggestions.trips.map((t) => (
              <SuggestionRow
                key={`t${t.id}`}
                label={t.purpose}
                detail={formatRange(t.start, t.end)}
                onAdd={() => onToggle("trip", t.id, true)}
              />
            ))}
            {p.suggestions.outlays.map((o) => (
              <SuggestionRow
                key={`o${o.id}`}
                label={o.description || o.supplier || ""}
                detail={formatDate(o.date)}
                onAdd={() => onToggle("outlay", o.id, true)}
              />
            ))}
            {p.suggestions.advances.map((a) => (
              <SuggestionRow
                key={`a${a.id}`}
                label={`${m.advance()} ${a.note ?? ""}`}
                detail={formatDate(a.date)}
                onAdd={() => onToggle("advance", a.id, true)}
              />
            ))}
          </CardContent>
        </Card>
      ) : null}
    </>
  );
}

function RemoveButton({ onClick }: { onClick: () => void }) {
  return (
    <Button variant="ghost" size="icon" aria-label={m.remove_from_claim()} onClick={onClick}>
      <MinusIcon />
    </Button>
  );
}

function SuggestionRow({ label, detail, onAdd }: { label: string; detail: string; onAdd: () => void }) {
  return (
    <div className="flex items-center gap-3 py-1.5 text-sm">
      <span className="flex-1 truncate">
        {label} <span className="text-muted-foreground">· {detail}</span>
      </span>
      <Button variant="outline" size="sm" onClick={onAdd}>
        <PlusIcon />
        {m.add()}
      </Button>
    </div>
  );
}
