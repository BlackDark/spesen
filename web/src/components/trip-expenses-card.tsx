import { PlusIcon, ReceiptIcon } from "lucide-react";
import { useState } from "react";
import type { Expense, ExpenseResult, Issue, TripDetail } from "@/api/gen/types.gen";
import { costTypeLabel, Money } from "@/components/common";
import { ExpenseDialog } from "@/components/expense-dialog";
import { Hint } from "@/components/hint";
import { IssueCounts } from "@/components/issues";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardAction, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Item } from "@/components/ui/item";
import { issueText } from "@/lib/api";
import { datesBetween, formatCents, formatMinor, formatWeekday } from "@/lib/format";
import { m } from "@/paraglide/messages";

const RECEIPT_MISSING = "receipt.missing";
const RECEIPT_UNCONFIRMED = "receipt.unconfirmed";

export function TripExpensesCard({ data }: { data: TripDetail }) {
  const { trip, result } = data;
  const [editing, setEditing] = useState<Expense | "new" | null>(null);
  const nights = datesBetween(trip.startDate, trip.endDate).slice(0, -1);
  const results = new Map<number, ExpenseResult>(result.expenses.map((r) => [r.expenseId, r]));
  const issuesOf = (e: Expense) => data.issues.filter((i) => i.expenseId === e.id);
  return (
    <Card>
      <CardHeader className="items-center">
        <CardTitle>{m.expenses()}</CardTitle>
        {!trip.locked ? (
          <CardAction>
            <Button size="sm" onClick={() => setEditing("new")}>
              <PlusIcon />
              {m.add_expense()}
            </Button>
          </CardAction>
        ) : null}
      </CardHeader>
      <CardContent>
        {data.expenses.length === 0 ? (
          <p className="text-sm text-muted-foreground">{m.no_expenses()}</p>
        ) : (
          <ul className="divide-y">
            {data.expenses.map((e) => {
              const r = results.get(e.id);
              return (
                <li key={e.id}>
                  <Item
                    render={trip.locked ? undefined : <button type="button" onClick={() => setEditing(e)} />}
                    className="-mx-2 w-[calc(100%+1rem)] flex-nowrap gap-3 rounded-md px-2 text-left [button]:hover:bg-accent"
                  >
                    <div className="grid min-w-0 flex-1 gap-0.5">
                      <span className="truncate text-sm font-medium">
                        {e.supplier || costTypeLabel(e.costType)}
                      </span>
                      <span className="flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground">
                        {formatWeekday(e.date)} · {costTypeLabel(e.costType)}
                        {e.payer === "employer" ? (
                          <Badge variant="outline">{m.payer_employer()}</Badge>
                        ) : null}
                        <ReceiptBadges expense={e} issues={issuesOf(e)} />
                        <IssueCounts
                          issues={issuesOf(e).filter(
                            (i) => i.code !== RECEIPT_MISSING && i.code !== RECEIPT_UNCONFIRMED,
                          )}
                        />
                      </span>
                    </div>
                    <div className="grid text-right">
                      <Money cents={r?.reimbursable} strong />
                      {r && r.reimbursable !== r.grossEur ? (
                        <span className="text-xs text-muted-foreground line-through">
                          {formatCents(r.grossEur)}
                        </span>
                      ) : e.currency !== "EUR" ? (
                        <span className="text-xs text-muted-foreground">
                          {formatMinor(e.grossMinor, e.currency)}
                        </span>
                      ) : null}
                    </div>
                  </Item>
                </li>
              );
            })}
          </ul>
        )}
      </CardContent>
      <ExpenseDialog
        editing={editing}
        issues={editing && editing !== "new" ? issuesOf(editing) : undefined}
        onClose={() => setEditing(null)}
        titles={{ create: m.add_expense(), edit: m.edit_expense() }}
        trip={{ tripId: trip.id, nights, tripRange: { start: trip.startDate, end: trip.endDate } }}
      />
    </Card>
  );
}

/** The linked receipts, or that none is linked; a warning only where the calculation raises one. */
function ReceiptBadges({ expense, issues }: { expense: Expense; issues: Issue[] }) {
  if (!expense.receipts.length) {
    return issues.some((i) => i.code === RECEIPT_MISSING) ? (
      <Hint text={issueText(RECEIPT_MISSING)}>
        <Badge variant="warning">{m.receipt_missing()}</Badge>
      </Hint>
    ) : (
      <Badge variant="outline">{m.receipt_missing()}</Badge>
    );
  }
  return expense.receipts.map((rc) =>
    rc.status === "confirmed" ? (
      <Badge key={rc.id} variant="secondary">
        <ReceiptIcon className="size-3" />
        {rc.number}
      </Badge>
    ) : (
      <Hint key={rc.id} text={issueText(RECEIPT_UNCONFIRMED)}>
        <Badge variant="warning">
          <ReceiptIcon className="size-3" />
          {m.receipt_unconfirmed()}
        </Badge>
      </Hint>
    ),
  );
}
