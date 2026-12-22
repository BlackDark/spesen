import { useMutation } from "@tanstack/react-query";
import { createFileRoute, Link, useNavigate } from "@tanstack/react-router";
import {
  BanIcon,
  CheckIcon,
  CopyIcon,
  ExternalLinkIcon,
  FileIcon,
  InboxIcon,
  ReceiptIcon,
  Trash2Icon,
  UploadIcon,
} from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";
import {
  getConfirmReceiptMutationOptions,
  getDeleteReceiptMutationOptions,
  getVoidReceiptMutationOptions,
} from "@/api/gen/api";
import type { Receipt } from "@/api/gen/model";
import { CollapsibleSection } from "@/components/collapsible-section";
import { PageHeader } from "@/components/common";
import { EmptyState } from "@/components/empty-state";
import { Hint } from "@/components/hint";
import { FilterEmpty, ListFilterBar } from "@/components/list-filter-bar";
import { Message } from "@/components/message";
import { ReceiptCapture, ReceiptFilePicker, useUploadReceipts } from "@/components/receipt-capture";
import { ReceiptFolders } from "@/components/receipt-folders";
import { ReceiptReading } from "@/components/receipt-reading";
import { ResponsiveDialogContent } from "@/components/responsive-dialog";
import { SelfIssuedDialog } from "@/components/self-issued";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Skeleton } from "@/components/ui/skeleton";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { invalidate } from "@/lib/api";
import { formatDate, formatWeekday } from "@/lib/format";
import { collectYears, filterItems, parseYearParam } from "@/lib/list-filter";
import { useReceipts } from "@/lib/receipts";
import { useSession } from "@/lib/session";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages";

type ReceiptTab = "inbox" | "unassigned" | "assigned" | "void";
const RECEIPT_TABS: readonly ReceiptTab[] = ["inbox", "unassigned", "assigned", "void"];

export const Route = createFileRoute("/_app/receipts/")({
  validateSearch: (s: Record<string, unknown>): { focus?: number; tab?: ReceiptTab; year?: number } => ({
    focus: s.focus ? Number(s.focus) : undefined,
    tab: RECEIPT_TABS.includes(s.tab as ReceiptTab) ? (s.tab as ReceiptTab) : undefined,
    year: parseYearParam(s.year),
  }),
  component: Receipts,
});

function Receipts() {
  const { focus, tab, year } = Route.useSearch();
  const navigate = useNavigate();
  const { data = [], isLoading } = useReceipts();
  const { data: session } = useSession();
  const upload = useUploadReceipts();
  const [dragging, setDragging] = useState(false);
  const [query, setQuery] = useState("");
  const receiptDates = (r: Receipt) => [r.createdAt, r.selfIssued?.date, ...r.expenses.map((e) => e.date)];
  const years = collectYears(data, receiptDates);
  const filtered = filterItems(data, {
    year,
    query,
    getDates: receiptDates,
    getFields: (r) => [
      r.number,
      r.filename,
      r.note,
      r.selfIssued?.payee,
      r.selfIssued?.purpose,
      ...r.expenses.flatMap((e) => [e.supplier, e.description]),
    ],
  });
  const isFiltered = Boolean(year || query.trim());
  const inbox = filtered.filter((r) => r.status === "inbox");
  const unassigned = filtered.filter((r) => r.status === "confirmed" && r.expenses.length === 0);
  const assigned = filtered.filter((r) => r.status === "confirmed" && r.expenses.length > 0);
  const voided = filtered.filter((r) => r.status === "void");
  const defaultTab: ReceiptTab = data.some((r) => r.status === "inbox")
    ? "inbox"
    : data.some((r) => r.status === "confirmed" && r.expenses.length === 0)
      ? "unassigned"
      : data.some((r) => r.status === "confirmed" && r.expenses.length > 0)
        ? "assigned"
        : "inbox";
  const activeTab: ReceiptTab = tab ?? defaultTab;
  const open = data.find((r) => r.id === focus);
  const updateSearch = (next: { focus?: number; tab?: ReceiptTab; year?: number }) =>
    navigate({
      to: "/receipts",
      search: {
        ...(next.focus ? { focus: next.focus } : {}),
        ...(next.tab && next.tab !== defaultTab ? { tab: next.tab } : {}),
        ...(next.year ? { year: next.year } : {}),
      },
      replace: true,
    });
  const setTab = (v: string) => {
    const next = RECEIPT_TABS.includes(v as ReceiptTab) ? (v as ReceiptTab) : defaultTab;
    updateSearch({ focus, tab: next, year });
  };
  const setYear = (nextYear?: number) => updateSearch({ focus, tab, year: nextYear });
  const clearFilters = () => {
    setQuery("");
    if (year) setYear(undefined);
  };
  const setOpen = (r?: Receipt) => updateSearch({ focus: r?.id, tab, year });

  return (
    // biome-ignore lint/a11y/noStaticElementInteractions: drop zone; keyboard users use the upload buttons
    <div
      onDragOver={(e) => {
        e.preventDefault();
        setDragging(true);
      }}
      onDragLeave={() => setDragging(false)}
      onDrop={(e) => {
        e.preventDefault();
        setDragging(false);
        if (e.dataTransfer.files.length) upload.mutate(Array.from(e.dataTransfer.files));
      }}
      className={cn(
        "rounded-xl transition-colors",
        dragging && "bg-accent/50 outline-2 outline-dashed outline-primary",
      )}
    >
      <PageHeader
        title={m.nav_receipts()}
        description={m.receipts_subtitle()}
        actions={
          <>
            <ReceiptCapture
              onUploaded={(ids) => setOpen(data.find((r) => r.id === ids[0]) ?? ({ id: ids[0] } as Receipt))}
            />
            <ReceiptFilePicker />
            <SelfIssuedDialog />
          </>
        }
      />
      <p className="mb-4 hidden items-center gap-2 text-sm text-muted-foreground md:flex">
        <UploadIcon className="size-4" />
        {m.drop_hint()}
      </p>
      {session?.receiptReader ? (
        <p className="mb-4 text-sm text-muted-foreground">
          {m.reading_notice({ reader: session.receiptReader })}
        </p>
      ) : null}
      <div className="mb-4 grid gap-4 empty:hidden">
        <ReceiptFolders />
      </div>
      {isLoading ? (
        <Skeleton className="h-60" />
      ) : (
        <Tabs value={activeTab} onValueChange={setTab}>
          <TabsList>
            <TabsTrigger value="inbox">
              {m.inbox()}
              {inbox.length ? <Badge>{inbox.length}</Badge> : null}
            </TabsTrigger>
            <TabsTrigger value="unassigned">
              {m.tab_unassigned()}
              {unassigned.length ? <Badge>{unassigned.length}</Badge> : null}
            </TabsTrigger>
            <TabsTrigger value="assigned">
              {m.tab_assigned()}
              {assigned.length ? <Badge variant="secondary">{assigned.length}</Badge> : null}
            </TabsTrigger>
            <TabsTrigger value="void">{m.voided()}</TabsTrigger>
          </TabsList>
          {data.length > 0 ? (
            <ListFilterBar
              query={query}
              onQueryChange={setQuery}
              placeholder={m.filter_search_receipts()}
              year={year}
              years={years}
              onYearChange={setYear}
            />
          ) : null}
          <TabsContent value="inbox">
            {inbox.length ? (
              <Grid receipts={inbox} onOpen={setOpen} />
            ) : isFiltered ? (
              <FilterEmpty onClear={clearFilters} />
            ) : (
              <EmptyState icon={InboxIcon} title={m.inbox_empty()} text={m.inbox_empty_text()} />
            )}
          </TabsContent>
          <TabsContent value="unassigned">
            {unassigned.length ? (
              <Grid receipts={unassigned} onOpen={setOpen} />
            ) : isFiltered ? (
              <FilterEmpty onClear={clearFilters} />
            ) : (
              <EmptyState
                icon={ReceiptIcon}
                title={m.no_unassigned_receipts()}
                text={m.no_unassigned_receipts_text()}
              />
            )}
          </TabsContent>
          <TabsContent value="assigned">
            {assigned.length ? (
              <Grid receipts={assigned} onOpen={setOpen} />
            ) : isFiltered ? (
              <FilterEmpty onClear={clearFilters} />
            ) : (
              <p className="text-sm text-muted-foreground">{m.no_assigned_receipts()}</p>
            )}
          </TabsContent>
          <TabsContent value="void">
            {voided.length ? (
              <Grid receipts={voided} onOpen={setOpen} />
            ) : isFiltered ? (
              <FilterEmpty onClear={clearFilters} />
            ) : (
              <p className="text-sm text-muted-foreground">{m.no_voided()}</p>
            )}
          </TabsContent>
        </Tabs>
      )}
      <Dialog open={!!focus} onOpenChange={(o) => !o && setOpen()}>
        {focus ? <ReceiptDialog receipt={open} onClose={() => setOpen()} /> : null}
      </Dialog>
    </div>
  );
}

function Grid({ receipts, onOpen }: { receipts: Receipt[]; onOpen: (r: Receipt) => void }) {
  return (
    <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
      {receipts.map((r) => (
        <button
          key={r.id}
          type="button"
          onClick={() => onOpen(r)}
          className="group overflow-hidden rounded-xl border bg-card text-left shadow-xs transition hover:shadow-md focus-visible:ring-2 focus-visible:ring-ring"
        >
          <div className="aspect-[3/4] overflow-hidden bg-muted">
            {r.hasPreview ? (
              <img
                src={`/api/receipts/${r.id}/preview`}
                alt=""
                loading="lazy"
                className="size-full object-cover object-top transition group-hover:scale-[1.02]"
              />
            ) : (
              <div className="grid size-full place-items-center text-muted-foreground">
                <FileIcon className="size-8" />
              </div>
            )}
          </div>
          <div className="grid gap-1 p-2.5">
            <span className="truncate text-sm font-medium">{r.number || r.filename}</span>
            <span className="flex flex-wrap gap-1 text-xs text-muted-foreground">
              {formatDate(r.createdAt)}
              {r.pages > 1 ? ` · ${m.n_pages({ count: String(r.pages) })}` : ""}
            </span>
            <span className="flex flex-wrap gap-1">
              {r.duplicate ? (
                <Hint text={m.duplicate_text()}>
                  <Badge variant="warning">
                    <CopyIcon className="size-3" />
                    {m.duplicate()}
                  </Badge>
                </Hint>
              ) : null}
              {r.status === "inbox" ? (
                <Hint text={m.to_confirm_text()}>
                  <Badge variant="warning">{m.to_confirm()}</Badge>
                </Hint>
              ) : null}
              {r.status !== "void" && r.expenses.length === 0 ? (
                <Hint text={m.receipt_assign_hint()}>
                  <Badge variant="outline">{m.unassigned()}</Badge>
                </Hint>
              ) : null}
            </span>
          </div>
        </button>
      ))}
    </div>
  );
}

function ReceiptDialog({ receipt, onClose }: { receipt?: Receipt; onClose: () => void }) {
  const [reason, setReason] = useState("");
  const refresh = () => {
    invalidate("listReceipts", "getDashboard");
  };
  const confirmR = useMutation({
    ...getConfirmReceiptMutationOptions(),
    onSuccess: (r) => {
      refresh();
      toast.success(m.receipt_confirmed({ number: r.number }));
    },
  });
  const del = useMutation({
    ...getDeleteReceiptMutationOptions(),
    onSuccess: () => {
      refresh();
      onClose();
    },
  });
  const voidR = useMutation({
    ...getVoidReceiptMutationOptions(),
    onSuccess: () => {
      refresh();
      onClose();
    },
  });
  if (!receipt?.status) {
    return (
      <ResponsiveDialogContent title={m.receipt()}>
        <Skeleton className="h-80" />
      </ResponsiveDialogContent>
    );
  }
  const r = receipt;
  const isPDF = r.mime === "application/pdf";
  return (
    <ResponsiveDialogContent
      title={r.number ? `${m.receipt()} ${r.number}` : m.check_receipt()}
      description={r.filename}
      wide
    >
      <div className="grid gap-4 md:grid-cols-[1fr_16rem]">
        <div className="grid max-h-[60dvh] place-items-center overflow-auto rounded-lg border bg-muted">
          {r.kind === "self_issued" && r.selfIssued ? (
            <div className="grid w-full gap-2 bg-card p-4 text-sm">
              <p className="font-semibold">{m.self_issued()}</p>
              <p>
                {formatDate(r.selfIssued.date)} · {(r.selfIssued.amountMinor / 100).toFixed(2)}{" "}
                {r.selfIssued.currency}
              </p>
              <p>
                {r.selfIssued.payee} – {r.selfIssued.purpose}
              </p>
              <p className="text-muted-foreground">{r.selfIssued.reason}</p>
            </div>
          ) : isPDF ? (
            <div className="grid w-full gap-2">
              {Array.from({ length: r.pages }, (_, i) => i + 1).map((page) => (
                <img
                  key={page}
                  src={`/api/receipts/${r.id}/preview?page=${page}`}
                  alt={m.receipt_preview_page({ page: String(page), pages: String(r.pages) })}
                  loading="lazy"
                  className="min-h-60 w-full bg-card"
                />
              ))}
            </div>
          ) : (
            <img
              src={`/api/receipts/${r.id}/file`}
              alt={m.receipt_preview()}
              className="max-h-[60dvh] w-auto object-contain"
            />
          )}
        </div>
        <div className="grid content-start gap-3">
          {r.kind === "file" ? (
            <a
              href={`/api/receipts/${r.id}/file`}
              target="_blank"
              rel="noreferrer"
              className="inline-flex items-center gap-1.5 text-sm text-primary hover:underline"
            >
              <ExternalLinkIcon className="size-4" />
              {isPDF ? m.open_pdf({ pages: String(r.pages) }) : m.open_original()}
            </a>
          ) : null}
          {r.duplicate ? <Message variant="warning">{m.duplicate_text()}</Message> : null}
          <ReceiptReading receipt={r} />
          {r.status === "inbox" ? (
            <>
              <p className="text-sm text-muted-foreground">{m.confirm_receipt_text()}</p>
              <Button onClick={() => confirmR.mutate({ id: r.id })} disabled={confirmR.isPending}>
                <CheckIcon />
                {m.confirm_receipt()}
              </Button>
              <Button
                variant="ghost"
                className="text-destructive"
                onClick={() => del.mutate({ id: r.id })}
                disabled={r.expenses.length > 0}
              >
                <Trash2Icon />
                {m.delete_upload()}
              </Button>
            </>
          ) : null}
          {r.expenses.length ? (
            <div className="grid gap-1">
              <p className="text-sm font-medium">{m.linked_to()}</p>
              {r.expenses.map((e) =>
                e.tripId ? (
                  <Link
                    key={e.id}
                    to="/trips/$tripId"
                    params={{ tripId: String(e.tripId) }}
                    className="text-sm text-primary hover:underline"
                  >
                    {formatWeekday(e.date)} · {e.supplier || e.description}
                  </Link>
                ) : (
                  <Link key={e.id} to="/outlays" className="text-sm text-primary hover:underline">
                    {formatWeekday(e.date)} · {e.description || e.supplier}
                  </Link>
                ),
              )}
            </div>
          ) : r.status !== "void" ? (
            <p className="text-sm text-muted-foreground">{m.receipt_assign_hint()}</p>
          ) : null}
          {r.status === "confirmed" ? (
            <CollapsibleSection title={m.void_receipt()}>
              <div className="grid gap-2">
                <Input placeholder={m.reason()} value={reason} onChange={(e) => setReason(e.target.value)} />
                <Button
                  variant="outline"
                  disabled={!reason || voidR.isPending}
                  onClick={() => voidR.mutate({ id: r.id, data: { reason } })}
                >
                  <BanIcon />
                  {m.void_receipt()}
                </Button>
              </div>
            </CollapsibleSection>
          ) : null}
          {r.status === "void" ? <Message>{m.voided_reason({ reason: r.voidReason ?? "" })}</Message> : null}
          <p className="break-all font-mono text-[10px] text-muted-foreground">SHA-256 {r.sha256}</p>
        </div>
      </div>
    </ResponsiveDialogContent>
  );
}
