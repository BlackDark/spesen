import { useQuery } from "@tanstack/react-query";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { PlusIcon, ReceiptIcon, WalletIcon } from "lucide-react";
import { useState } from "react";
import { listOutlaysOptions } from "@/api/gen/@tanstack/react-query.gen";
import type { OutlayListItem } from "@/api/gen/types.gen";
import { costTypeLabel, ItemClaimBadge, Money, PageHeader } from "@/components/common";
import { EmptyState } from "@/components/empty-state";
import { ExpenseDialog } from "@/components/expense-dialog";
import { IssueCounts } from "@/components/issues";
import { FilterEmpty, ListFilterBar } from "@/components/list-filter-bar";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Item } from "@/components/ui/item";
import { Skeleton } from "@/components/ui/skeleton";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { formatDate, formatMinor } from "@/lib/format";
import { collectYears, filterItems, parseYearParam } from "@/lib/list-filter";
import { m } from "@/paraglide/messages";

type ListTab = "open" | "paid";

export const Route = createFileRoute("/_app/outlays/")({
  validateSearch: (s: Record<string, unknown>): { new?: boolean; tab?: ListTab; year?: number } => ({
    new: s.new === true || s.new === "true" ? true : undefined,
    tab: s.tab === "paid" ? "paid" : undefined,
    year: parseYearParam(s.year),
  }),
  component: Outlays,
});

function Outlays() {
  const search = Route.useSearch();
  const navigate = useNavigate();
  const { data, isLoading } = useQuery(listOutlaysOptions());
  const [editing, setEditing] = useState<OutlayListItem | "new" | null>(search.new ? "new" : null);
  const [query, setQuery] = useState("");
  const allOutlays = data ?? [];
  const years = collectYears(allOutlays, (o) => [o.date]);
  const filtered = filterItems(allOutlays, {
    year: search.year,
    query,
    getDates: (o) => [o.date],
    getFields: (o) => [
      o.description,
      o.supplier,
      o.claimLabel,
      costTypeLabel(o.costType),
      ...o.receipts.map((r) => r.number),
    ],
  });
  const isFiltered = Boolean(search.year || query.trim());
  const openOutlays = filtered.filter((o) => o.claimStatus !== "paid");
  const paidOutlays = filtered.filter((o) => o.claimStatus === "paid");
  const activeTab: ListTab = search.tab ?? "open";
  const updateSearch = (next: { tab?: ListTab; year?: number }) =>
    navigate({
      to: "/outlays",
      search: {
        ...(next.tab === "paid" ? { tab: "paid" as const } : {}),
        ...(next.year ? { year: next.year } : {}),
      },
      replace: true,
    });
  const setTab = (v: string) => updateSearch({ tab: v === "paid" ? "paid" : undefined, year: search.year });
  const setYear = (year?: number) => updateSearch({ tab: search.tab, year });
  const clearFilters = () => {
    setQuery("");
    if (search.year) setYear(undefined);
  };
  const close = () => {
    setEditing(null);
    if (search.new) updateSearch({ tab: search.tab, year: search.year });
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
      ) : !allOutlays.length ? (
        <EmptyState icon={WalletIcon} title={m.no_outlays()} text={m.no_outlays_text()} action={newButton} />
      ) : (
        <Tabs value={activeTab} onValueChange={setTab}>
          <TabsList>
            <TabsTrigger value="open">
              {m.tab_open()}
              {openOutlays.length ? <Badge>{openOutlays.length}</Badge> : null}
            </TabsTrigger>
            <TabsTrigger value="paid">
              {m.tab_paid()}
              {paidOutlays.length ? <Badge variant="secondary">{paidOutlays.length}</Badge> : null}
            </TabsTrigger>
          </TabsList>
          <ListFilterBar
            query={query}
            onQueryChange={setQuery}
            placeholder={m.filter_search_outlays()}
            year={search.year}
            years={years}
            onYearChange={setYear}
          />
          <TabsContent value="open">
            {openOutlays.length ? (
              <OutlayList outlays={openOutlays} onEdit={setEditing} />
            ) : isFiltered ? (
              <FilterEmpty onClear={clearFilters} />
            ) : (
              <EmptyState
                icon={WalletIcon}
                title={m.no_open_outlays()}
                text={m.no_open_outlays_text()}
                action={
                  <div className="flex flex-wrap justify-center gap-2">
                    {newButton}
                    <Button variant="outline" onClick={() => setTab("paid")}>
                      {m.show_paid({ count: String(paidOutlays.length) })}
                    </Button>
                  </div>
                }
              />
            )}
          </TabsContent>
          <TabsContent value="paid">
            {paidOutlays.length ? (
              <OutlayList outlays={paidOutlays} onEdit={setEditing} />
            ) : isFiltered ? (
              <FilterEmpty onClear={clearFilters} />
            ) : (
              <p className="text-sm text-muted-foreground">{m.no_paid_outlays()}</p>
            )}
          </TabsContent>
        </Tabs>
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

function OutlayList({ outlays, onEdit }: { outlays: OutlayListItem[]; onEdit: (o: OutlayListItem) => void }) {
  return (
    <Card className="gap-0 divide-y py-0">
      {outlays.map((o) => (
        <Item
          key={o.id}
          render={o.locked ? undefined : <button type="button" onClick={() => onEdit(o)} />}
          className="flex-nowrap gap-3 rounded-none px-4 py-3.5 text-left sm:px-5 [button]:hover:bg-accent/60"
        >
          <div className="grid min-w-0 flex-1 gap-1">
            <span className="truncate font-medium">{o.description || o.supplier}</span>
            <span className="flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground">
              {formatDate(o.date)} · {costTypeLabel(o.costType)}
              {o.supplier && o.description ? ` · ${o.supplier}` : ""}
              <ItemClaimBadge
                claimId={o.claimId}
                claimLabel={o.claimLabel}
                claimStatus={o.claimStatus}
                locked={o.locked}
              />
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
              <span className="text-xs text-muted-foreground">{formatMinor(o.grossMinor, o.currency)}</span>
            ) : null}
          </div>
        </Item>
      ))}
    </Card>
  );
}
