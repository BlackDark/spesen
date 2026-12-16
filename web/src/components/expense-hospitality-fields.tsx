import type { Hospitality } from "@/api/gen/types.gen";
import { Checkbox, Field, Input, Select, Textarea } from "@/components/ui/input";
import { m } from "@/paraglide/messages";

export type HospitalityEntry = {
  occasion: string;
  place: string;
  participants: string;
  external: string;
  ownMeal: NonNullable<Hospitality["ownMeal"]> | "";
  confirmed: boolean;
};

export const toHospitalityEntry = (h?: Hospitality): HospitalityEntry => ({
  occasion: h?.occasion ?? "",
  place: h?.place ?? "",
  participants: (h?.participants ?? []).join("\n"),
  external: String(h?.externalCount ?? 1),
  ownMeal: h?.ownMeal ?? "",
  confirmed: h?.confirmed ?? false,
});

export const toHospitality = (entry: HospitalityEntry): Hospitality => ({
  occasion: entry.occasion,
  place: entry.place,
  participants: entry.participants
    .split("\n")
    .map((p) => p.trim())
    .filter(Boolean),
  externalCount: Number(entry.external) || 0,
  confirmed: entry.confirmed,
  ownMeal: entry.ownMeal || undefined,
});

export function HospitalityFields({
  value,
  onChange,
}: {
  value: HospitalityEntry;
  onChange: (value: HospitalityEntry) => void;
}) {
  const set = (patch: Partial<HospitalityEntry>) => onChange({ ...value, ...patch });
  return (
    <div className="grid gap-3 rounded-lg border p-3 sm:grid-cols-2">
      <Field label={m.hosp_occasion()}>
        <Input value={value.occasion} onChange={(e) => set({ occasion: e.target.value })} required />
      </Field>
      <Field label={m.hosp_place()}>
        <Input value={value.place} onChange={(e) => set({ place: e.target.value })} required />
      </Field>
      <Field label={m.hosp_participants()} hint={m.hosp_participants_hint()} className="sm:col-span-2">
        <Textarea
          value={value.participants}
          onChange={(e) => set({ participants: e.target.value })}
          required
          rows={3}
        />
      </Field>
      <Field label={m.hosp_external()} className="content-start">
        <Input
          type="number"
          min={1}
          value={value.external}
          onChange={(e) => set({ external: e.target.value })}
          required
        />
      </Field>
      <Field label={m.hosp_own_meal()} htmlFor="ownMeal" hint={m.hosp_own_meal_hint()}>
        <Select
          id="ownMeal"
          value={value.ownMeal}
          onChange={(e) => set({ ownMeal: e.target.value as HospitalityEntry["ownMeal"] })}
          required
        >
          <option value="" disabled>
            {m.choose()}
          </option>
          <option value="breakfast">{m.breakfast()}</option>
          <option value="lunch">{m.lunch()}</option>
          <option value="dinner">{m.dinner()}</option>
          <option value="none">{m.hosp_own_meal_none()}</option>
        </Select>
      </Field>
      <label className="flex items-center gap-2 self-end pb-2 text-sm sm:col-span-2">
        <Checkbox checked={value.confirmed} onChange={(e) => set({ confirmed: e.target.checked })} required />
        {m.hosp_confirm()}
      </label>
    </div>
  );
}
