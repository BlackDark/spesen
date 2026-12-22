import { useMutation } from "@tanstack/react-query";
import { Trash2Icon } from "lucide-react";
import { toast } from "sonner";
import {
  getCreateExpenseMutationOptions,
  getDeleteExpenseMutationOptions,
  getUpdateExpenseMutationOptions,
} from "@/api/gen/api";
import type { Expense, Issue } from "@/api/gen/model";
import { ExpenseForm } from "@/components/expense-form";
import { IssueAlerts } from "@/components/issues";
import { ResponsiveDialogContent } from "@/components/responsive-dialog";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { invalidate } from "@/lib/api";
import { m } from "@/paraglide/messages";

/** Creates, changes or deletes an expense of a trip or a standalone outlay. */
export function ExpenseDialog({
  editing,
  issues = [],
  onClose,
  titles,
  description,
  trip,
}: {
  editing: Expense | "new" | null;
  issues?: Issue[];
  onClose: () => void;
  titles: { create: string; edit: string };
  description?: string;
  trip?: Pick<React.ComponentProps<typeof ExpenseForm>, "tripId" | "nights" | "tripRange">;
}) {
  const finish = () => {
    invalidate("getTrip", "listTrips", "listOutlays", "listReceipts", "getDashboard");
    onClose();
  };
  const saved = () => {
    finish();
    toast.success(m.expense_saved());
  };
  const create = useMutation({ ...getCreateExpenseMutationOptions(), onSuccess: saved });
  const update = useMutation({ ...getUpdateExpenseMutationOptions(), onSuccess: saved });
  const del = useMutation({ ...getDeleteExpenseMutationOptions(), onSuccess: finish });
  return (
    <Dialog open={editing !== null} onOpenChange={(open) => !open && onClose()}>
      {editing !== null ? (
        <ResponsiveDialogContent
          title={editing === "new" ? titles.create : titles.edit}
          description={description}
          wide
        >
          <div className="mb-4 grid gap-3 empty:hidden">
            <IssueAlerts issues={issues} />
          </div>
          <ExpenseForm
            {...trip}
            expense={editing === "new" ? undefined : editing}
            pending={create.isPending || update.isPending}
            onSubmit={(body) =>
              editing === "new"
                ? create.mutate({ data: body })
                : update.mutate({ id: editing.id, data: body })
            }
          />
          {editing !== "new" && !editing.claimId ? (
            <Button
              variant="ghost"
              className="mt-2 w-full text-destructive"
              onClick={() => confirm(m.confirm_delete_expense()) && del.mutate({ id: editing.id })}
            >
              <Trash2Icon />
              {m.delete_expense()}
            </Button>
          ) : null}
        </ResponsiveDialogContent>
      ) : null}
    </Dialog>
  );
}
