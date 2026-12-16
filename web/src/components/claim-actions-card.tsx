import { useMutation } from "@tanstack/react-query";
import {
  BanknoteIcon,
  FileArchiveIcon,
  FileTextIcon,
  Loader2Icon,
  LockOpenIcon,
  SendIcon,
  Undo2Icon,
} from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";
import {
  markClaimPaidMutation,
  submitClaimMutation,
  undoClaimPaidMutation,
  unlockClaimMutation,
} from "@/api/gen/@tanstack/react-query.gen";
import type { Preview } from "@/api/gen/types.gen";
import { Button, buttonVariants } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Dialog, DialogContent } from "@/components/ui/dialog";
import { Checkbox, Field, Input, Textarea } from "@/components/ui/input";
import { Alert } from "@/components/ui/misc";
import { errorText } from "@/lib/api";
import { formatDate, todayISO } from "@/lib/format";
import { m } from "@/paraglide/messages";

export function ClaimActionsCard({ p, onDone }: { p: Preview; onDone: () => void }) {
  const c = p.claim;
  const [ack, setAck] = useState(false);
  const [dialog, setDialog] = useState<"unlock" | "paid" | "unpaid" | null>(null);
  const [reason, setReason] = useState("");
  const [paidDate, setPaidDate] = useState(todayISO());
  const close = () => {
    setDialog(null);
    setReason("");
  };
  const finish = () => {
    onDone();
    close();
  };
  const submit = useMutation({
    ...submitClaimMutation(),
    onError: (e) => toast.error(errorText(e)),
    onSuccess: (r) => {
      onDone();
      toast.success(m.claim_submitted({ number: r.number }));
    },
  });
  const unlock = useMutation({
    ...unlockClaimMutation(),
    onSuccess: finish,
  });
  const paid = useMutation({
    ...markClaimPaidMutation(),
    onSuccess: finish,
  });
  const unpaid = useMutation({
    ...undoClaimPaidMutation(),
    onSuccess: finish,
  });
  const id = c.id;
  const latest = c.versions[0];

  return (
    <Card>
      <CardContent className="grid gap-3">
        {c.status === "draft" ? (
          <>
            {p.warnings.length ? (
              <label className="flex items-start gap-2 text-sm">
                <Checkbox className="mt-0.5" checked={ack} onChange={(e) => setAck(e.target.checked)} />
                {m.acknowledge_warnings({ count: String(p.warnings.length) })}
              </label>
            ) : null}
            <Button
              size="lg"
              disabled={p.blockers.length > 0 || (p.warnings.length > 0 && !ack) || submit.isPending}
              onClick={() =>
                submit.mutate({
                  path: { id },
                  body: { revision: p.revision, acknowledgeWarnings: ack || p.warnings.length === 0 },
                })
              }
            >
              {submit.isPending ? <Loader2Icon className="animate-spin" /> : <SendIcon />}
              {c.currentVersion ? m.resubmit() : m.submit()}
            </Button>
            <p className="text-xs text-muted-foreground">{m.submit_hint()}</p>
          </>
        ) : null}
        {latest && c.status !== "draft" ? (
          <>
            <a
              href={`/api/claims/${id}/versions/${latest.version}/pdf`}
              className={buttonVariants({ size: "lg" })}
            >
              <FileTextIcon />
              {m.download_pdf()}
            </a>
            <a
              href={`/api/claims/${id}/versions/${latest.version}/zip`}
              className={buttonVariants({ variant: "outline" })}
            >
              <FileArchiveIcon />
              {m.download_zip()}
            </a>
          </>
        ) : null}
        {c.status === "submitted" ? (
          <>
            <Button variant="secondary" onClick={() => setDialog("paid")}>
              <BanknoteIcon />
              {m.mark_paid()}
            </Button>
            <Button variant="ghost" onClick={() => setDialog("unlock")}>
              <LockOpenIcon />
              {m.unlock_for_correction()}
            </Button>
          </>
        ) : null}
        {c.status === "paid" ? (
          <>
            <Alert title={m.paid_on({ date: formatDate(c.paidAt) })}>{c.paidNote}</Alert>
            <Button variant="ghost" onClick={() => setDialog("unpaid")}>
              <Undo2Icon />
              {m.undo_paid()}
            </Button>
          </>
        ) : null}
      </CardContent>

      <Dialog open={dialog !== null} onOpenChange={(o) => !o && close()}>
        {dialog === "unlock" || dialog === "unpaid" ? (
          <DialogContent
            title={dialog === "unlock" ? m.unlock_for_correction() : m.undo_paid()}
            description={dialog === "unlock" ? m.unlock_hint() : undefined}
          >
            <form
              className="grid gap-3"
              onSubmit={(e) => {
                e.preventDefault();
                (dialog === "unlock" ? unlock : unpaid).mutate({ path: { id }, body: { reason } });
              }}
            >
              <Field label={m.reason()}>
                <Textarea value={reason} onChange={(e) => setReason(e.target.value)} required rows={3} />
              </Field>
              <Button type="submit">{m.confirm()}</Button>
            </form>
          </DialogContent>
        ) : null}
        {dialog === "paid" ? (
          <DialogContent title={m.mark_paid()} description={m.mark_paid_hint()}>
            <form
              className="grid gap-3"
              onSubmit={(e) => {
                e.preventDefault();
                paid.mutate({ path: { id }, body: { date: paidDate, note: reason || undefined } });
              }}
            >
              <Field label={m.payment_date()}>
                <Input type="date" value={paidDate} onChange={(e) => setPaidDate(e.target.value)} required />
              </Field>
              <Field label={m.note_optional()}>
                <Input value={reason} onChange={(e) => setReason(e.target.value)} />
              </Field>
              <Button type="submit">{m.mark_paid()}</Button>
            </form>
          </DialogContent>
        ) : null}
      </Dialog>
    </Card>
  );
}
