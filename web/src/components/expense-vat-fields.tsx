import { ChevronDownIcon, PlusIcon, Trash2Icon } from "lucide-react";
import type { VatPortion } from "@/api/gen/types.gen";
import { FormField } from "@/components/form-field";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { exponentOf, minorToInput } from "@/lib/format";
import { m } from "@/paraglide/messages";

export type VatRow = { rate: string; amount: string };

export const toVatRows = (portions: VatPortion[], currency: string): VatRow[] =>
  portions.map((v) => ({
    rate: String(v.rateBp / 100),
    amount: minorToInput(v.grossMinor, exponentOf(currency)),
  }));

export function VatFields({
  rows,
  grossAmount,
  onChange,
}: {
  rows: VatRow[];
  grossAmount: string;
  onChange: (rows: VatRow[]) => void;
}) {
  const update = (i: number, patch: Partial<VatRow>) =>
    onChange(rows.map((x, j) => (j === i ? { ...x, ...patch } : x)));
  return (
    <details className="group rounded-lg border" open={rows.length > 0}>
      <summary className="flex cursor-pointer list-none items-center justify-between px-3 py-2.5 text-sm font-medium">
        {m.vat_title()}
        <span className="flex items-center gap-2 text-xs font-normal text-muted-foreground">
          {rows.length ? m.vat_n_rates({ count: String(rows.length) }) : m.vat_unknown()}
          <ChevronDownIcon className="size-4 transition-transform group-open:rotate-180" />
        </span>
      </summary>
      <div className="grid gap-2 border-t p-3">
        <p className="text-xs text-muted-foreground">{m.vat_hint()}</p>
        {rows.map((r, i) => (
          <div key={i} className="grid grid-cols-[6rem_1fr_auto] items-end gap-2">
            <FormField label={m.vat_rate()}>
              <NativeSelect value={r.rate} onChange={(e) => update(i, { rate: e.target.value })}>
                <option value="19">19 %</option>
                <option value="7">7 %</option>
                <option value="0">0 %</option>
              </NativeSelect>
            </FormField>
            <FormField label={m.vat_gross_part()}>
              <Input
                inputMode="decimal"
                value={r.amount}
                onChange={(e) => update(i, { amount: e.target.value })}
              />
            </FormField>
            <Button
              variant="ghost"
              size="icon"
              aria-label={m.remove()}
              onClick={() => onChange(rows.filter((_, j) => j !== i))}
            >
              <Trash2Icon />
            </Button>
          </div>
        ))}
        <Button
          variant="outline"
          size="sm"
          className="justify-self-start"
          onClick={() => onChange([...rows, { rate: "19", amount: rows.length === 0 ? grossAmount : "" }])}
        >
          <PlusIcon />
          {m.vat_add()}
        </Button>
      </div>
    </details>
  );
}
