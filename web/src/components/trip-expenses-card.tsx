import { PlusIcon, ReceiptIcon } from "lucide-react";
import { useState } from "react";
import type { Expense, ExpenseResult, TripDetail } from "@/api/gen/types.gen";
import { costTypeLabel, Money } from "@/components/common";
import { ExpenseDialog } from "@/components/expense-dialog";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { datesBetween, formatCents, formatMinor, formatWeekday } from "@/lib/format";
import { m } from "@/paraglide/messages";

export function TripExpensesCard({ data }: { data: TripDetail }) {
  const { trip, result } = data;
  const [editing, setEditing] = useState<Expense | "new" | null>(null);
  const nights = datesBetween(trip.startDate, trip.endDate).slice(0, -1);
  const results = new Map<number, ExpenseResult>(result.expenses.map((r) => [r.expenseId, r]));
  return (
    <Card>
      <CardHeader className="flex-row items-center justify-between">
        <CardTitle>{m.expenses()}</CardTitle>
        {!trip.locked ? (
          <Button size="sm" onClick={() => setEditing("new")}>
            <PlusIcon />
            {m.add_expense()}
          </Button>
        ) : null}
      </CardHeader>
      <CardContent className="pt-2">
        {data.expenses.length === 0 ? (
          <p className="text-sm text-muted-foreground">{m.no_expenses()}</p>
        ) : (
          <ul className="divide-y">
            {data.expenses.map((e) => {
              const r = results.get(e.id);
              return (
                <li key={e.id}>
                  <button
                    type="button"
                    disabled={trip.locked}
                    onClick={() => setEditing(e)}
                    className="-mx-2 flex w-[calc(100%+1rem)] items-center gap-3 rounded-md px-2 py-2.5 text-left hover:bg-accent disabled:hover:bg-transparent"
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
                        {e.receipts.length ? (
                          e.receipts.map((rc) => (
                            <Badge key={rc.id} variant={rc.status === "confirmed" ? "default" : "warning"}>
                              <ReceiptIcon className="size-3" />
                              {rc.number || m.receipt_unconfirmed()}
                            </Badge>
                          ))
                        ) : (
                          <Badge variant="warning">{m.receipt_missing()}</Badge>
                        )}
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
                  </button>
                </li>
              );
            })}
          </ul>
        )}
      </CardContent>
      <ExpenseDialog
        editing={editing}
        onClose={() => setEditing(null)}
        titles={{ create: m.add_expense(), edit: m.edit_expense() }}
        trip={{ tripId: trip.id, nights, tripRange: { start: trip.startDate, end: trip.endDate } }}
      />
    </Card>
  );
}
