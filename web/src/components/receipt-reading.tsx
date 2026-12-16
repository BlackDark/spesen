import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Loader2Icon, SparklesIcon } from "lucide-react";
import { readReceiptMutation } from "@/api/gen/@tanstack/react-query.gen";
import type { Receipt, Suggestion } from "@/api/gen/types.gen";
import { costTypeLabel } from "@/components/common";
import { Button } from "@/components/ui/button";
import { Alert } from "@/components/ui/misc";
import { exponentOf, formatDate, formatMinor } from "@/lib/format";
import { useSession } from "@/lib/session";
import { m } from "@/paraglide/messages";

const fieldLabels = {
  date: m.date,
  supplier: m.supplier,
  amount: m.amount_gross,
  costType: m.cost_type,
  vat: m.vat_title,
  recipient: m.recipient,
};

/** Whether the reader found anything that can fill an expense. */
export function hasValues(s: Suggestion | undefined): s is Suggestion {
  return !!s && !!(s.date || s.supplier || s.grossMinor || s.costType);
}

export function ReadingPending() {
  return (
    <p role="status" className="flex items-center gap-2 text-sm text-muted-foreground">
      <Loader2Icon className="size-4 animate-spin" />
      {m.reading_pending()}
    </p>
  );
}

function Uncertain({ suggestion }: { suggestion: Suggestion }) {
  if (!suggestion.uncertain?.length) return null;
  return (
    <p>{m.reading_uncertain({ fields: suggestion.uncertain.map((f) => fieldLabels[f]()).join(", ") })}</p>
  );
}

/** Tells the user that the expense form was filled from a receipt. */
export function FilledFromReceipt({ suggestion }: { suggestion: Suggestion }) {
  return (
    <Alert title={m.reading_filled()}>
      <Uncertain suggestion={suggestion} />
    </Alert>
  );
}

/** State and result of the automatic reading, with a way to start it. */
export function ReceiptReading({ receipt }: { receipt: Receipt }) {
  const { data: session } = useSession();
  const qc = useQueryClient();
  const read = useMutation({
    ...readReceiptMutation(),
    onSettled: () => qc.invalidateQueries({ queryKey: [{ _id: "listReceipts" }] }),
  });
  const { reading, suggestion: s } = receipt;
  if (reading === "pending") return <ReadingPending />;
  if (reading === "done") {
    if (!hasValues(s)) return <p className="text-sm text-muted-foreground">{m.reading_nothing_found()}</p>;
    return (
      <div className="grid gap-1 rounded-lg border p-3 text-sm">
        <p className="font-medium">{m.reading_result()}</p>
        {s.supplier ? <p>{s.supplier}</p> : null}
        {s.date ? <p>{formatDate(s.date)}</p> : null}
        {s.grossMinor && s.currency ? (
          <p>{formatMinor(s.grossMinor, s.currency, exponentOf(s.currency))}</p>
        ) : null}
        {s.costType ? <p>{costTypeLabel(s.costType)}</p> : null}
        <div className="text-muted-foreground">
          <Uncertain suggestion={s} />
        </div>
      </div>
    );
  }
  if (!session?.receiptReader || receipt.kind !== "file" || receipt.status === "void") return null;
  return (
    <div className="grid gap-2">
      {reading === "failed" ? <Alert variant="warning">{m.reading_failed()}</Alert> : null}
      <Button
        variant="outline"
        onClick={() => read.mutate({ path: { id: receipt.id } })}
        disabled={read.isPending}
      >
        <SparklesIcon />
        {m.reading_start()}
      </Button>
    </div>
  );
}
