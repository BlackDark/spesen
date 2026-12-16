import { useQuery } from "@tanstack/react-query";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { LockIcon, PlusIcon, ReceiptIcon, WalletIcon } from "lucide-react";
import { useState } from "react";
import { listOutlaysOptions } from "@/api/gen/@tanstack/react-query.gen";
import type { OutlayListItem } from "@/api/gen/types.gen";
import { costTypeLabel, Money, PageHeader } from "@/components/common";
import { EmptyState } from "@/components/empty-state";
import { ExpenseDialog } from "@/components/expense-dialog";
import { Hint } from "@/components/hint";
import { IssueCounts } from "@/components/issues";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Item } from "@/components/ui/item";
import { Skeleton } from "@/components/ui/skeleton";
import { formatDate, formatMinor } from "@/lib/format";
import { m } from "@/paraglide/messages";

export const Route = createFileRoute("/_app/outlays/")({
  validateSearch: (s: Record<string, unknown>): { new?: boolean } => ({
    new: s.new === true || s.new === "true" ? true : undefined,
  }),
  component: Outlays,
});

function Outlays() {
  const search = Route.useSearch();
  const navigate = useNavigate();
  const { data, isLoading } = useQuery(listOutlaysOptions());
  const [editing, setEditing] = useState<OutlayListItem | "new" | null>(search.new ? "new" : null);
  const close = () => {
    setEditing(null);
    if (search.new) navigate({ to: "/outlays", search: {}, replace: true });
  };
  const newButton = (
    <Button onClick={() => setEditing("new")}>
      <PlusIcon />
      {m.new_outlay()}
    </Button>
  );
  return (
    <>
      <PageHeader title={m.nav_outlays()} description={m.outlays_subtitle()} actions={newButton} />
      {isLoading ? (
        <Skeleton className="h-40" />
      ) : !data?.length ? (
        <EmptyState icon={WalletIcon} title={m.no_outlays()} text={m.no_outlays_text()} action={newButton} />
      ) : (
        <Card className="gap-0 divide-y py-0">
          {data.map((o) => (
            <Item
              key={o.id}
              render={o.locked ? undefined : <button type="button" onClick={() => setEditing(o)} />}
              className="flex-nowrap gap-3 rounded-none px-4 py-3.5 text-left sm:px-5 [button]:hover:bg-accent/60"
            >
              <div className="grid min-w-0 flex-1 gap-1">
                <span className="truncate font-medium">{o.description || o.supplier}</span>
                <span className="flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground">
                  {formatDate(o.date)} · {costTypeLabel(o.costType)}
                  {o.supplier && o.description ? ` · ${o.supplier}` : ""}
                  {o.locked ? (
                    <Hint text={m.trip_locked_text()}>
                      <Badge variant="outline">
                        <LockIcon className="size-3" />
                        {m.locked()}
                      </Badge>
                    </Hint>
                  ) : o.claimId ? (
                    <Badge variant="outline">{m.in_claim()}</Badge>
                  ) : (
                    <Badge variant="secondary">{m.not_claimed()}</Badge>
                  )}
                  {o.receipts.length ? (
                    <Badge variant="secondary">
                      <ReceiptIcon className="size-3" />
                      {o.receipts.map((r) => r.number || m.receipt_unconfirmed()).join(", ")}
                    </Badge>
                  ) : null}
                  <IssueCounts issues={o.issues} />
                </span>
              </div>
              <div className="grid text-right">
                <Money cents={o.result.reimbursable} strong />
                {o.currency !== "EUR" ? (
                  <span className="text-xs text-muted-foreground">
                    {formatMinor(o.grossMinor, o.currency)}
                  </span>
                ) : null}
              </div>
            </Item>
          ))}
        </Card>
      )}
      <ExpenseDialog
        editing={editing}
        issues={editing && editing !== "new" ? data?.find((o) => o.id === editing.id)?.issues : undefined}
        onClose={close}
        titles={{ create: m.new_outlay(), edit: m.edit_outlay() }}
        description={m.outlay_dialog_hint()}
      />
    </>
  );
}
