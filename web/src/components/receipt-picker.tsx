import { useMutation, useQueryClient } from "@tanstack/react-query";
import { CheckIcon, ExternalLinkIcon, FileIcon, PlusIcon } from "lucide-react";
import { useEffect, useState } from "react";
import { toast } from "sonner";
import { confirmReceiptMutation } from "@/api/gen/@tanstack/react-query.gen";
import type { Receipt } from "@/api/gen/types.gen";
import { ReceiptCapture, ReceiptFilePicker } from "@/components/receipt-capture";
import { ReadingPending } from "@/components/receipt-reading";
import { SelfIssuedDialog } from "@/components/self-issued";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/input";
import { Alert } from "@/components/ui/misc";
import { formatDate } from "@/lib/format";
import { useReceipts } from "@/lib/receipts";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages";

/** Lets the user attach existing inbox/confirmed receipts or capture new ones. */
export function ReceiptPicker({
  selected,
  onChange,
}: {
  selected: number[];
  onChange: (ids: number[]) => void;
}) {
  const { data: receipts = [] } = useReceipts();
  const usable = receipts.filter((r) => r.status !== "void");
  const chosen = usable.filter((r) => selected.includes(r.id));
  const available = usable.filter((r) => !selected.includes(r.id) && r.expenses.length === 0);
  const pending = chosen.filter((r) => r.status === "inbox");
  const add = (ids: number[]) => onChange([...new Set([...selected, ...ids])]);
  // After a confirm the pending block disappears; keep keyboard focus on that receipt's chip.
  const [focusId, setFocusId] = useState<number | null>(null);
  const focusReady = focusId !== null && chosen.some((r) => r.id === focusId && r.status !== "inbox");
  useEffect(() => {
    if (!focusReady) return;
    document.querySelector<HTMLElement>(`[data-receipt-id="${focusId}"]`)?.focus();
    setFocusId(null);
  }, [focusReady, focusId]);
  return (
    <div className="grid gap-2">
      <Label>{m.receipts()}</Label>
      <div className="flex flex-wrap gap-2">
        {chosen.map((r) => (
          <ReceiptChip
            key={r.id}
            receipt={r}
            selected
            onClick={() => onChange(selected.filter((x) => x !== r.id))}
          />
        ))}
        {available.slice(0, 8).map((r) => (
          <ReceiptChip key={r.id} receipt={r} onClick={() => add([r.id])} />
        ))}
      </div>
      <div className="flex flex-wrap gap-2">
        <ReceiptCapture variant="outline" onUploaded={add} />
        <ReceiptFilePicker onUploaded={add} />
        <SelfIssuedDialog onCreated={(id) => add([id])} />
      </div>
      {chosen.some((r) => r.reading === "pending") ? <ReadingPending /> : null}
      {pending.length > 0 ? (
        <div className="grid gap-2">
          <p className="text-sm text-muted-foreground">{m.confirm_receipt_text()}</p>
          {pending.map((r) => (
            <PendingReceipt key={r.id} receipt={r} onConfirmed={() => setFocusId(r.id)} />
          ))}
        </div>
      ) : null}
    </div>
  );
}

/** Large preview with the confirm action, so a receipt can be checked while the expense is entered. */
function PendingReceipt({ receipt, onConfirmed }: { receipt: Receipt; onConfirmed: () => void }) {
  const qc = useQueryClient();
  const confirmR = useMutation({
    ...confirmReceiptMutation(),
    onSuccess: (r) => {
      qc.invalidateQueries({ queryKey: [{ _id: "getDashboard" }] });
      qc.invalidateQueries({ queryKey: [{ _id: "listOutlays" }] });
      qc.invalidateQueries({ queryKey: [{ _id: "getTrip" }] });
      qc.invalidateQueries({ queryKey: [{ _id: "listTrips" }] });
      toast.success(m.receipt_confirmed({ number: r.number }));
      onConfirmed();
    },
    // Also after an error (e.g. confirmed elsewhere) so the block reflects the real state.
    onSettled: () => qc.invalidateQueries({ queryKey: [{ _id: "listReceipts" }] }),
  });
  const name = receipt.filename || formatDate(receipt.createdAt);
  return (
    <div className="flex items-center gap-3 rounded-lg border p-2">
      {receipt.hasPreview ? (
        <img
          src={`/api/receipts/${receipt.id}/preview`}
          alt={m.receipt_preview()}
          className="h-28 w-20 shrink-0 rounded object-cover object-top"
        />
      ) : null}
      <div className="grid min-w-0 gap-2 text-sm">
        <span className="truncate text-xs text-muted-foreground">{name}</span>
        {receipt.kind === "file" ? (
          <a
            href={`/api/receipts/${receipt.id}/file`}
            target="_blank"
            rel="noreferrer"
            className="inline-flex items-center gap-1.5 text-primary hover:underline"
          >
            <ExternalLinkIcon className="size-4" />
            {receipt.mime === "application/pdf"
              ? m.open_pdf({ pages: String(receipt.pages) })
              : m.open_original()}
          </a>
        ) : null}
        {receipt.duplicate ? <Alert variant="warning">{m.duplicate_text()}</Alert> : null}
        <Button
          variant="outline"
          aria-label={m.confirm_receipt_for({ name })}
          className="justify-self-start"
          onClick={() => confirmR.mutate({ path: { id: receipt.id } })}
          disabled={confirmR.isPending}
        >
          <CheckIcon />
          {m.confirm_receipt()}
        </Button>
      </div>
    </div>
  );
}

function ReceiptChip({
  receipt,
  selected,
  onClick,
}: {
  receipt: Receipt;
  selected?: boolean;
  onClick: () => void;
}) {
  return (
    <button
      type="button"
      data-receipt-id={receipt.id}
      onClick={onClick}
      aria-pressed={selected}
      className={cn(
        "flex items-center gap-2 rounded-lg border p-1.5 pr-3 text-left text-xs transition-colors",
        selected ? "border-primary bg-accent" : "border-dashed opacity-80 hover:opacity-100",
      )}
    >
      {receipt.hasPreview ? (
        <img
          src={`/api/receipts/${receipt.id}/preview`}
          alt=""
          className="size-10 rounded object-cover object-top"
          loading="lazy"
        />
      ) : (
        <span className="grid size-10 place-items-center rounded bg-muted">
          <FileIcon className="size-4" />
        </span>
      )}
      <span className="grid">
        <span className="font-medium">{receipt.number || m.receipt_unconfirmed()}</span>
        <span className="max-w-32 truncate text-muted-foreground">
          {receipt.filename || formatDate(receipt.createdAt)}
        </span>
      </span>
      {selected ? <span className="text-primary">✓</span> : <PlusIcon className="size-3.5" />}
    </button>
  );
}
