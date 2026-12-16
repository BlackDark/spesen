import { FormField } from "@/components/form-field";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { m } from "@/paraglide/messages";

export type Fx = { mode: "rate" | "debit"; rate: string; date: string; debit: string };

export function FxFields({
  currency,
  value,
  onChange,
}: {
  currency: string;
  value: Fx;
  onChange: (value: Fx) => void;
}) {
  const set = (patch: Partial<Fx>) => onChange({ ...value, ...patch });
  return (
    <div className="grid gap-3 rounded-lg border p-3">
      <Label>{m.fx_title()}</Label>
      <div className="flex gap-4 text-sm">
        <label className="flex items-center gap-2">
          <input type="radio" checked={value.mode === "rate"} onChange={() => set({ mode: "rate" })} />
          {m.fx_rate_mode()}
        </label>
        <label className="flex items-center gap-2">
          <input type="radio" checked={value.mode === "debit"} onChange={() => set({ mode: "debit" })} />
          {m.fx_debit_mode()}
        </label>
      </div>
      {value.mode === "rate" ? (
        <div className="grid gap-3 sm:grid-cols-2">
          <FormField label={m.fx_rate({ currency })} hint={m.fx_rate_hint()}>
            <Input
              inputMode="decimal"
              value={value.rate}
              onChange={(e) => set({ rate: e.target.value })}
              placeholder="1,1650"
              required
            />
          </FormField>
          <FormField label={m.fx_date()}>
            <Input type="date" value={value.date} onChange={(e) => set({ date: e.target.value })} />
          </FormField>
        </div>
      ) : (
        <FormField label={m.fx_debit()} hint={m.fx_debit_hint()}>
          <Input
            inputMode="decimal"
            value={value.debit}
            onChange={(e) => set({ debit: e.target.value })}
            required
          />
        </FormField>
      )}
    </div>
  );
}
