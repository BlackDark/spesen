import { useQuery } from "@tanstack/react-query";
import { ChevronDownIcon, PlusIcon, Trash2Icon } from "lucide-react";
import { useState } from "react";
import { getEmployerOptions } from "@/api/gen/@tanstack/react-query.gen";
import type { Expense, ExpenseInput, Hospitality, Suggestion, VatPortion } from "@/api/gen/types.gen";
import { costTypeLabel } from "@/components/common";
import { ReceiptPicker } from "@/components/receipt-picker";
import { FilledFromReceipt, hasValues } from "@/components/receipt-reading";
import { Button } from "@/components/ui/button";
import { Checkbox, Field, Input, Label, Select, Textarea } from "@/components/ui/input";
import { Alert } from "@/components/ui/misc";
import { exponentOf, formatWeekday, minorToInput, parseAmount, todayISO } from "@/lib/format";
import { useReceipts } from "@/lib/receipts";
import { type Recipient, recipientFromName } from "@/lib/recipient";
import { m } from "@/paraglide/messages";

const travelTypes = ["transport", "lodging", "meals", "incidental", "hospitality"] as const;
const outlayTypes = ["tools_equipment", "software_services", "other_outlay"] as const;
const currencies = [
  "EUR",
  "USD",
  "GBP",
  "CHF",
  "PLN",
  "CZK",
  "DKK",
  "SEK",
  "NOK",
  "HUF",
  "JPY",
  "CNY",
  "CAD",
  "AUD",
];

/** Invoices up to this amount need not name a recipient (C17). */
const SMALL_INVOICE_CENTS = 250_00;

type VatRow = { rate: string; amount: string };

const toVatRows = (portions: VatPortion[], currency: string): VatRow[] =>
  portions.map((v) => ({
    rate: String(v.rateBp / 100),
    amount: minorToInput(v.grossMinor, exponentOf(currency)),
  }));

export function ExpenseForm({
  tripId,
  nights = [],
  tripRange,
  expense,
  pending,
  onSubmit,
}: {
  tripId?: number;
  nights?: string[];
  tripRange?: { start: string; end: string };
  expense?: Expense;
  pending?: boolean;
  onSubmit: (input: ExpenseInput) => void;
}) {
  const types = tripId ? travelTypes : outlayTypes;
  const [costType, setCostType] = useState<ExpenseInput["costType"]>(expense?.costType ?? types[0]);
  const defaultDate = tripRange?.start ?? todayISO();
  const [date, setDate] = useState(expense?.date ?? defaultDate);
  const [payer, setPayer] = useState<ExpenseInput["payer"]>(expense?.payer ?? "user");
  const [currency, setCurrency] = useState(expense?.currency ?? "EUR");
  const exp = exponentOf(currency);
  const [amount, setAmount] = useState(
    expense ? minorToInput(expense.grossMinor, exponentOf(expense.currency)) : "",
  );
  const [fxMode, setFxMode] = useState<"rate" | "debit">(expense?.eurDebit != null ? "debit" : "rate");
  const [fxRate, setFxRate] = useState(expense?.fxRate ?? "");
  const [fxDate, setFxDate] = useState(expense?.fxDate ?? "");
  const [debit, setDebit] = useState(minorToInput(expense?.eurDebit));
  const [supplier, setSupplier] = useState(expense?.supplier ?? "");
  const [description, setDescription] = useState(expense?.description ?? "");
  const [covered, setCovered] = useState<string[]>(expense?.nights ?? nights);
  const [breakfast, setBreakfast] = useState(expense?.includesBreakfast ?? false);
  const [fuel, setFuel] = useState(expense?.fuel ?? false);
  const [receiptIds, setReceiptIds] = useState<number[]>(expense?.receiptIds ?? []);
  const [vatRows, setVatRows] = useState<VatRow[]>(toVatRows(expense?.vat ?? [], expense?.currency ?? "EUR"));
  const h = expense?.hospitality;
  const [occasion, setOccasion] = useState(h?.occasion ?? "");
  const [place, setPlace] = useState(h?.place ?? "");
  const [participants, setParticipants] = useState((h?.participants ?? []).join("\n"));
  const [external, setExternal] = useState(String(h?.externalCount ?? 1));
  const [ownMeal, setOwnMeal] = useState<NonNullable<Hospitality["ownMeal"]> | "">(h?.ownMeal ?? "");
  const [confirmed, setConfirmed] = useState(h?.confirmed ?? false);
  const [chosenRecipient, setRecipient] = useState<Recipient | "unchecked">(expense?.recipient);
  const [error, setError] = useState<string | null>(null);
  const [filledFrom, setFilledFrom] = useState<Suggestion | null>(null);
  const { data: receipts = [] } = useReceipts();
  const { data: employer } = useQuery(getEmployerOptions());

  /** Takes over suggested values where the user has not entered anything yet. */
  const fill = (s: Suggestion) => {
    if (s.date && date === defaultDate) setDate(s.date);
    if (s.supplier && !supplier) setSupplier(s.supplier);
    const suggestedType = types.find((t) => t === s.costType);
    if (suggestedType && costType === types[0]) setCostType(suggestedType);
    if (s.grossMinor && s.currency && currencies.includes(s.currency) && !amount) {
      setCurrency(s.currency);
      setAmount(minorToInput(s.grossMinor, exponentOf(s.currency)));
      if (s.vat && !vatRows.length) setVatRows(toVatRows(s.vat, s.currency));
    }
  };
  const suggestion = receipts.find((r) => receiptIds.includes(r.id) && hasValues(r.suggestion))?.suggestion;
  if (!expense && !filledFrom && suggestion) {
    setFilledFrom(suggestion);
    fill(suggestion);
  }
  const recipient =
    chosenRecipient ?? recipientFromName(filledFrom?.recipient, employer?.employer?.name) ?? "unchecked";
  const needsRecipient = currency !== "EUR" || (parseAmount(amount) ?? 0) > SMALL_INVOICE_CENTS;

  const submit = (e: React.FormEvent) => {
    e.preventDefault();
    const gross = parseAmount(amount, exp);
    if (!gross || gross <= 0) return setError(m.amount_invalid());
    const vat: VatPortion[] = [];
    for (const r of vatRows) {
      const g = parseAmount(r.amount, exp);
      const rate = Number(r.rate.replace(",", "."));
      if (g == null || !Number.isFinite(rate)) return setError(m.vat_invalid());
      vat.push({ grossMinor: g, rateBp: Math.round(rate * 100), country: "DE" });
    }
    if (vat.length && vat.reduce((a, v) => a + v.grossMinor, 0) !== gross)
      return setError(m.vat_sum_mismatch());
    let eurDebit: number | undefined;
    if (currency !== "EUR" && fxMode === "debit") {
      eurDebit = parseAmount(debit) ?? undefined;
      if (!eurDebit) return setError(m.amount_invalid());
    }
    setError(null);
    onSubmit({
      tripId,
      date,
      costType,
      payer: tripId ? payer : "user",
      supplier: supplier || undefined,
      description: description || undefined,
      currency,
      grossMinor: gross,
      fxRate: currency !== "EUR" && fxMode === "rate" ? fxRate : undefined,
      fxDate: currency !== "EUR" && fxDate ? fxDate : undefined,
      eurDebit,
      vatUnknown: vat.length === 0,
      vat,
      nights: costType === "lodging" ? covered : undefined,
      includesBreakfast: costType === "lodging" ? breakfast : undefined,
      fuel: costType === "transport" ? fuel : undefined,
      hospitality:
        costType === "hospitality"
          ? {
              occasion,
              place,
              participants: participants
                .split("\n")
                .map((p) => p.trim())
                .filter(Boolean),
              externalCount: Number(external) || 0,
              confirmed,
              ownMeal: ownMeal || undefined,
            }
          : undefined,
      recipient: recipient === "unchecked" ? undefined : recipient,
      receiptIds,
      version: expense?.version,
    });
  };

  return (
    <form className="grid gap-4" onSubmit={submit}>
      <ReceiptPicker selected={receiptIds} onChange={setReceiptIds} />
      {filledFrom ? <FilledFromReceipt suggestion={filledFrom} /> : null}

      <div className="grid gap-4 sm:grid-cols-2">
        <Field label={m.cost_type()} htmlFor="costType">
          <Select
            id="costType"
            value={costType}
            onChange={(e) => setCostType(e.target.value as ExpenseInput["costType"])}
          >
            {types.map((t) => (
              <option key={t} value={t}>
                {costTypeLabel(t)}
              </option>
            ))}
          </Select>
        </Field>
        <Field label={m.date()} htmlFor="date">
          <Input id="date" type="date" value={date} onChange={(e) => setDate(e.target.value)} required />
        </Field>
        <Field label={m.amount_gross()} htmlFor="amount">
          <div className="flex gap-2">
            <Input
              id="amount"
              inputMode="decimal"
              value={amount}
              onChange={(e) => setAmount(e.target.value)}
              required
              placeholder={exp === 0 ? "0" : "0,00"}
              data-initial-focus={expense ? undefined : true}
            />
            <Select
              aria-label={m.currency()}
              className="w-24"
              value={currency}
              onChange={(e) => setCurrency(e.target.value)}
            >
              {currencies.map((c) => (
                <option key={c}>{c}</option>
              ))}
            </Select>
          </div>
        </Field>
        {tripId ? (
          <Field
            label={m.paid_by()}
            htmlFor="payer"
            hint={payer === "employer" ? m.paid_by_employer_hint() : undefined}
          >
            <Select
              id="payer"
              value={payer}
              onChange={(e) => setPayer(e.target.value as ExpenseInput["payer"])}
            >
              <option value="user">{m.payer_user()}</option>
              <option value="employer">{m.payer_employer()}</option>
            </Select>
          </Field>
        ) : null}
        <Field label={m.supplier()} htmlFor="supplier">
          <Input
            id="supplier"
            value={supplier}
            onChange={(e) => setSupplier(e.target.value)}
            placeholder={m.supplier_placeholder()}
          />
        </Field>
        <Field
          label={tripId ? m.description_optional() : m.outlay_purpose()}
          htmlFor="description"
          className={tripId ? "" : "sm:col-span-2"}
        >
          <Input
            id="description"
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            required={!tripId}
          />
        </Field>
      </div>

      {needsRecipient ? (
        <Field label={m.recipient()} htmlFor="recipient" hint={m.recipient_hint()}>
          <Select
            id="recipient"
            value={recipient}
            onChange={(e) => setRecipient(e.target.value as Recipient | "unchecked")}
          >
            <option value="unchecked">{m.recipient_unchecked()}</option>
            <option value="employer">{m.recipient_employer()}</option>
            <option value="other">{m.recipient_other()}</option>
          </Select>
          {filledFrom?.recipient ? (
            <p className="text-sm">{m.recipient_found({ name: filledFrom.recipient })}</p>
          ) : null}
        </Field>
      ) : null}

      {currency !== "EUR" ? (
        <div className="grid gap-3 rounded-lg border p-3">
          <Label>{m.fx_title()}</Label>
          <div className="flex gap-4 text-sm">
            <label className="flex items-center gap-2">
              <input type="radio" checked={fxMode === "rate"} onChange={() => setFxMode("rate")} />
              {m.fx_rate_mode()}
            </label>
            <label className="flex items-center gap-2">
              <input type="radio" checked={fxMode === "debit"} onChange={() => setFxMode("debit")} />
              {m.fx_debit_mode()}
            </label>
          </div>
          {fxMode === "rate" ? (
            <div className="grid gap-3 sm:grid-cols-2">
              <Field label={m.fx_rate({ currency })} hint={m.fx_rate_hint()}>
                <Input
                  inputMode="decimal"
                  value={fxRate}
                  onChange={(e) => setFxRate(e.target.value)}
                  placeholder="1,1650"
                  required
                />
              </Field>
              <Field label={m.fx_date()}>
                <Input type="date" value={fxDate} onChange={(e) => setFxDate(e.target.value)} />
              </Field>
            </div>
          ) : (
            <Field label={m.fx_debit()} hint={m.fx_debit_hint()}>
              <Input inputMode="decimal" value={debit} onChange={(e) => setDebit(e.target.value)} required />
            </Field>
          )}
        </div>
      ) : null}

      {costType === "lodging" && nights.length ? (
        <div className="grid gap-2 rounded-lg border p-3">
          <Label>{m.nights_covered()}</Label>
          <div className="flex flex-wrap gap-2">
            {nights.map((n) => (
              <label
                key={n}
                className="flex items-center gap-2 rounded-md border px-2.5 py-1.5 text-sm has-[:checked]:border-primary has-[:checked]:bg-accent"
              >
                <Checkbox
                  checked={covered.includes(n)}
                  onChange={(e) =>
                    setCovered(e.target.checked ? [...covered, n].sort() : covered.filter((x) => x !== n))
                  }
                />
                {formatWeekday(n)}
              </label>
            ))}
          </div>
          <label className="flex items-center gap-2 text-sm">
            <Checkbox checked={breakfast} onChange={(e) => setBreakfast(e.target.checked)} />
            {m.includes_breakfast()}
          </label>
          {breakfast ? <p className="text-xs text-muted-foreground">{m.includes_breakfast_hint()}</p> : null}
        </div>
      ) : null}

      {costType === "transport" ? (
        <label className="flex items-center gap-2 text-sm">
          <Checkbox checked={fuel} onChange={(e) => setFuel(e.target.checked)} />
          {m.fuel_receipt()}
        </label>
      ) : null}

      {costType === "hospitality" ? (
        <div className="grid gap-3 rounded-lg border p-3 sm:grid-cols-2">
          <Field label={m.hosp_occasion()}>
            <Input value={occasion} onChange={(e) => setOccasion(e.target.value)} required />
          </Field>
          <Field label={m.hosp_place()}>
            <Input value={place} onChange={(e) => setPlace(e.target.value)} required />
          </Field>
          <Field label={m.hosp_participants()} hint={m.hosp_participants_hint()} className="sm:col-span-2">
            <Textarea
              value={participants}
              onChange={(e) => setParticipants(e.target.value)}
              required
              rows={3}
            />
          </Field>
          <Field label={m.hosp_external()} className="content-start">
            <Input
              type="number"
              min={1}
              value={external}
              onChange={(e) => setExternal(e.target.value)}
              required
            />
          </Field>
          <Field label={m.hosp_own_meal()} htmlFor="ownMeal" hint={m.hosp_own_meal_hint()}>
            <Select
              id="ownMeal"
              value={ownMeal}
              onChange={(e) => setOwnMeal(e.target.value as typeof ownMeal)}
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
            <Checkbox checked={confirmed} onChange={(e) => setConfirmed(e.target.checked)} required />
            {m.hosp_confirm()}
          </label>
        </div>
      ) : null}

      <details className="group rounded-lg border" open={vatRows.length > 0}>
        <summary className="flex cursor-pointer list-none items-center justify-between px-3 py-2.5 text-sm font-medium">
          {m.vat_title()}
          <span className="flex items-center gap-2 text-xs font-normal text-muted-foreground">
            {vatRows.length ? m.vat_n_rates({ count: String(vatRows.length) }) : m.vat_unknown()}
            <ChevronDownIcon className="size-4 transition-transform group-open:rotate-180" />
          </span>
        </summary>
        <div className="grid gap-2 border-t p-3">
          <p className="text-xs text-muted-foreground">{m.vat_hint()}</p>
          {vatRows.map((r, i) => (
            <div key={i} className="grid grid-cols-[6rem_1fr_auto] items-end gap-2">
              <Field label={m.vat_rate()}>
                <Select
                  value={r.rate}
                  onChange={(e) =>
                    setVatRows(vatRows.map((x, j) => (j === i ? { ...x, rate: e.target.value } : x)))
                  }
                >
                  <option value="19">19 %</option>
                  <option value="7">7 %</option>
                  <option value="0">0 %</option>
                </Select>
              </Field>
              <Field label={m.vat_gross_part()}>
                <Input
                  inputMode="decimal"
                  value={r.amount}
                  onChange={(e) =>
                    setVatRows(vatRows.map((x, j) => (j === i ? { ...x, amount: e.target.value } : x)))
                  }
                />
              </Field>
              <Button
                variant="ghost"
                size="icon"
                aria-label={m.remove()}
                onClick={() => setVatRows(vatRows.filter((_, j) => j !== i))}
              >
                <Trash2Icon />
              </Button>
            </div>
          ))}
          <Button
            variant="outline"
            size="sm"
            className="justify-self-start"
            onClick={() =>
              setVatRows([...vatRows, { rate: "19", amount: vatRows.length === 0 ? amount : "" }])
            }
          >
            <PlusIcon />
            {m.vat_add()}
          </Button>
        </div>
      </details>

      {error ? <Alert variant="error">{error}</Alert> : null}
      <Button type="submit" size="lg" disabled={pending}>
        {m.save()}
      </Button>
    </form>
  );
}
