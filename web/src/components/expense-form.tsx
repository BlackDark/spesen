import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { getEmployerOptions } from "@/api/gen/@tanstack/react-query.gen";
import type { Expense, ExpenseInput, Suggestion, VatPortion } from "@/api/gen/types.gen";
import { costTypeLabel } from "@/components/common";
import { type Fx, FxFields } from "@/components/expense-fx-fields";
import {
  HospitalityFields,
  toHospitality,
  toHospitalityEntry,
} from "@/components/expense-hospitality-fields";
import { toVatRows, VatFields, type VatRow } from "@/components/expense-vat-fields";
import { FormField } from "@/components/form-field";
import { Message } from "@/components/message";
import { useUploadingReceipts } from "@/components/receipt-capture";
import { ReceiptPicker } from "@/components/receipt-picker";
import { FilledFromReceipt, hasValues } from "@/components/receipt-reading";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NativeSelect } from "@/components/ui/native-select";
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
  const [fx, setFx] = useState<Fx>({
    mode: expense?.eurDebit != null ? "debit" : "rate",
    rate: expense?.fxRate ?? "",
    date: expense?.fxDate ?? "",
    debit: minorToInput(expense?.eurDebit),
  });
  const [supplier, setSupplier] = useState(expense?.supplier ?? "");
  const [description, setDescription] = useState(expense?.description ?? "");
  const [covered, setCovered] = useState<string[]>(expense?.nights ?? nights);
  const [breakfast, setBreakfast] = useState(expense?.includesBreakfast ?? false);
  const [fuel, setFuel] = useState(expense?.fuel ?? false);
  const [receiptIds, setReceiptIds] = useState<number[]>(expense?.receiptIds ?? []);
  const [vatRows, setVatRows] = useState<VatRow[]>(toVatRows(expense?.vat ?? [], expense?.currency ?? "EUR"));
  const [hospitality, setHospitality] = useState(() => toHospitalityEntry(expense?.hospitality));
  const [chosenRecipient, setRecipient] = useState<Recipient | "unchecked">(expense?.recipient);
  const [error, setError] = useState<string | null>(null);
  const [filledFrom, setFilledFrom] = useState<Suggestion | null>(null);
  const { data: receipts = [] } = useReceipts();
  const uploading = useUploadingReceipts();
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
    if (currency !== "EUR" && fx.mode === "debit") {
      eurDebit = parseAmount(fx.debit) ?? undefined;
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
      fxRate: currency !== "EUR" && fx.mode === "rate" ? fx.rate : undefined,
      fxDate: currency !== "EUR" && fx.date ? fx.date : undefined,
      eurDebit,
      vatUnknown: vat.length === 0,
      vat,
      nights: costType === "lodging" ? covered : undefined,
      includesBreakfast: costType === "lodging" ? breakfast : undefined,
      fuel: costType === "transport" ? fuel : undefined,
      hospitality: costType === "hospitality" ? toHospitality(hospitality) : undefined,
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
        <FormField label={m.cost_type()} htmlFor="costType">
          <NativeSelect
            id="costType"
            value={costType}
            onChange={(e) => setCostType(e.target.value as ExpenseInput["costType"])}
          >
            {types.map((t) => (
              <option key={t} value={t}>
                {costTypeLabel(t)}
              </option>
            ))}
          </NativeSelect>
        </FormField>
        <FormField label={m.date()} htmlFor="date">
          <Input id="date" type="date" value={date} onChange={(e) => setDate(e.target.value)} required />
        </FormField>
        <FormField label={m.amount_gross()} htmlFor="amount">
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
            <NativeSelect
              aria-label={m.currency()}
              className="w-24 shrink-0"
              value={currency}
              onChange={(e) => setCurrency(e.target.value)}
            >
              {currencies.map((c) => (
                <option key={c}>{c}</option>
              ))}
            </NativeSelect>
          </div>
        </FormField>
        {tripId ? (
          <FormField
            label={m.paid_by()}
            htmlFor="payer"
            hint={payer === "employer" ? m.paid_by_employer_hint() : undefined}
          >
            <NativeSelect
              id="payer"
              value={payer}
              onChange={(e) => setPayer(e.target.value as ExpenseInput["payer"])}
            >
              <option value="user">{m.payer_user()}</option>
              <option value="employer">{m.payer_employer()}</option>
            </NativeSelect>
          </FormField>
        ) : null}
        <FormField label={m.supplier()} htmlFor="supplier">
          <Input
            id="supplier"
            value={supplier}
            onChange={(e) => setSupplier(e.target.value)}
            placeholder={m.supplier_placeholder()}
          />
        </FormField>
        <FormField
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
        </FormField>
      </div>

      {needsRecipient ? (
        <FormField label={m.recipient()} htmlFor="recipient" hint={m.recipient_hint()}>
          <NativeSelect
            id="recipient"
            value={recipient}
            onChange={(e) => setRecipient(e.target.value as Recipient | "unchecked")}
          >
            <option value="unchecked">{m.recipient_unchecked()}</option>
            <option value="employer">{m.recipient_employer()}</option>
            <option value="other">{m.recipient_other()}</option>
          </NativeSelect>
          {filledFrom?.recipient ? (
            <p className="text-sm">{m.recipient_found({ name: filledFrom.recipient })}</p>
          ) : null}
        </FormField>
      ) : null}

      {currency !== "EUR" ? <FxFields currency={currency} value={fx} onChange={setFx} /> : null}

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
                  onCheckedChange={(checked) =>
                    setCovered(checked ? [...covered, n].sort() : covered.filter((x) => x !== n))
                  }
                />
                {formatWeekday(n)}
              </label>
            ))}
          </div>
          <label className="flex items-center gap-2 text-sm">
            <Checkbox checked={breakfast} onCheckedChange={setBreakfast} />
            {m.includes_breakfast()}
          </label>
          {breakfast ? <p className="text-xs text-muted-foreground">{m.includes_breakfast_hint()}</p> : null}
        </div>
      ) : null}

      {costType === "transport" ? (
        <label className="flex items-center gap-2 text-sm">
          <Checkbox checked={fuel} onCheckedChange={setFuel} />
          {m.fuel_receipt()}
        </label>
      ) : null}

      {costType === "hospitality" ? (
        <HospitalityFields value={hospitality} onChange={setHospitality} />
      ) : null}

      <VatFields rows={vatRows} grossAmount={amount} onChange={setVatRows} />

      {error ? <Message variant="error">{error}</Message> : null}
      <Button type="submit" size="lg" disabled={pending || uploading}>
        {m.save()}
      </Button>
    </form>
  );
}
