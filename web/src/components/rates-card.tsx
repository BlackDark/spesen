import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";
import { listRatesOptions, overrideRateMutation } from "@/api/gen/@tanstack/react-query.gen";
import type { ActiveRate } from "@/api/gen/types.gen";
import { FormField } from "@/components/form-field";
import { ResponsiveDialogContent } from "@/components/responsive-dialog";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Dialog } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { formatCents, minorToInput, parseAmount } from "@/lib/format";
import { m } from "@/paraglide/messages";

const rateName = (r: ActiveRate) => (r.city ? `${r.label}, ${r.city}` : r.label);

/** Lists a year's meal and lodging rates and lets an admin override one (P17). */
export function RatesCard() {
  const [year, setYear] = useState(new Date().getFullYear());
  const [filter, setFilter] = useState("");
  const [editing, setEditing] = useState<ActiveRate | null>(null);
  const { data } = useQuery(listRatesOptions({ query: { year } }));
  const years = data?.years.includes(year) ? data.years : [year, ...(data?.years ?? [])];
  const needle = filter.trim().toLowerCase();
  const rates = (data?.rates ?? []).filter((r) => rateName(r).toLowerCase().includes(needle));
  return (
    <Card>
      <CardHeader>
        <CardTitle>{m.rates_title()}</CardTitle>
        <CardDescription>{m.rates_hint()}</CardDescription>
      </CardHeader>
      <CardContent className="grid gap-3">
        <div className="grid grid-cols-[7rem_1fr] gap-3">
          <FormField label={m.rates_year()} htmlFor="rates-year">
            <NativeSelect id="rates-year" value={year} onChange={(e) => setYear(Number(e.target.value))}>
              {years.map((y) => (
                <option key={y} value={y}>
                  {y}
                </option>
              ))}
            </NativeSelect>
          </FormField>
          <FormField label={m.rates_filter()} htmlFor="rates-filter">
            <Input id="rates-filter" value={filter} onChange={(e) => setFilter(e.target.value)} />
          </FormField>
        </div>
        {rates.length ? (
          <ul className="max-h-96 divide-y overflow-y-auto">
            {rates.map((r) => (
              <li key={r.id} className="flex items-center justify-between gap-3 py-2.5">
                <span className="grid min-w-0 gap-0.5">
                  <span className="flex flex-wrap items-center gap-2 text-sm font-medium">
                    {rateName(r)}
                    {r.reason ? <Badge variant="outline">{m.rates_overridden()}</Badge> : null}
                  </span>
                  <span className="text-xs text-muted-foreground">
                    {m.rates_amounts({
                      full: formatCents(r.full),
                      partial: formatCents(r.partial),
                      lodging: formatCents(r.lodging),
                    })}
                  </span>
                  {r.reason ? (
                    <span className="wrap-anywhere text-xs text-muted-foreground">{r.reason}</span>
                  ) : null}
                </span>
                <Button
                  variant="outline"
                  size="sm"
                  aria-label={m.rates_override_name({ name: rateName(r) })}
                  onClick={() => setEditing(r)}
                >
                  {m.rates_override()}
                </Button>
              </li>
            ))}
          </ul>
        ) : (
          <p className="text-sm text-muted-foreground">{data ? m.rates_empty() : null}</p>
        )}
      </CardContent>
      <Dialog open={!!editing} onOpenChange={(open) => !open && setEditing(null)}>
        {editing ? <OverrideDialog rate={editing} onDone={() => setEditing(null)} /> : null}
      </Dialog>
    </Card>
  );
}

function OverrideDialog({ rate, onDone }: { rate: ActiveRate; onDone: () => void }) {
  const qc = useQueryClient();
  const [f, setF] = useState({
    full: minorToInput(rate.full),
    partial: minorToInput(rate.partial),
    lodging: minorToInput(rate.lodging),
    reason: "",
  });
  const override = useMutation({
    ...overrideRateMutation(),
    onSuccess: () => {
      qc.invalidateQueries();
      toast.success(m.rates_saved());
      onDone();
    },
  });
  const full = parseAmount(f.full);
  const partial = parseAmount(f.partial);
  const lodging = parseAmount(f.lodging);
  const amount = (key: "full" | "partial" | "lodging", label: string, parsed: number | null) => (
    <FormField label={label} htmlFor={`rate-${key}`}>
      <Input
        id={`rate-${key}`}
        inputMode="decimal"
        value={f[key]}
        onChange={(e) => setF({ ...f, [key]: e.target.value })}
        aria-invalid={parsed === null}
        required
      />
    </FormField>
  );
  return (
    <ResponsiveDialogContent title={`${rateName(rate)} ${rate.year}`} description={m.rates_override_hint()}>
      <form
        className="grid gap-4"
        onSubmit={(e) => {
          e.preventDefault();
          if (full === null || partial === null || lodging === null) return;
          override.mutate({ path: { id: rate.id }, body: { full, partial, lodging, reason: f.reason } });
        }}
      >
        <div className="grid gap-3 sm:grid-cols-3">
          {amount("full", m.rates_full(), full)}
          {amount("partial", m.rates_partial(), partial)}
          {amount("lodging", m.rates_lodging(), lodging)}
        </div>
        <FormField label={m.reason()} htmlFor="rate-reason">
          <Input
            id="rate-reason"
            value={f.reason}
            onChange={(e) => setF({ ...f, reason: e.target.value })}
            maxLength={500}
            required
          />
        </FormField>
        <Button type="submit" className="justify-self-end" disabled={override.isPending}>
          {m.rates_override_save()}
        </Button>
      </form>
    </ResponsiveDialogContent>
  );
}
