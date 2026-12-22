import { useMutation, useQuery } from "@tanstack/react-query";
import { createFileRoute, Link, useNavigate } from "@tanstack/react-router";
import { ChevronRightIcon, FileTextIcon, PiggyBankIcon, PlusIcon, Trash2Icon } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";
import {
  getCreateAdvanceMutationOptions,
  getCreateClaimMutationOptions,
  getDeleteAdvanceMutationOptions,
  getListAdvancesQueryOptions,
  getListClaimsQueryOptions,
} from "@/api/gen/api";
import type { Advance, Claim } from "@/api/gen/model";
import { ClaimStatusBadge, Money, PageHeader } from "@/components/common";
import { EmptyState } from "@/components/empty-state";
import { FormField } from "@/components/form-field";
import { FilterEmpty, ListFilterBar } from "@/components/list-filter-bar";
import { PeriodPicker } from "@/components/period-picker";
import { ResponsiveDialogContent } from "@/components/responsive-dialog";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardAction, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Dialog } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Skeleton } from "@/components/ui/skeleton";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { invalidate } from "@/lib/api";
import { formatDate, parseAmount, quarterOf, todayISO } from "@/lib/format";
import { collectYears, filterItems, parseYearParam } from "@/lib/list-filter";
import { m } from "@/paraglide/messages";

type ListTab = "open" | "paid";

export const Route = createFileRoute("/_app/claims/")({
  validateSearch: (s: Record<string, unknown>): { new?: boolean; tab?: ListTab; year?: number } => ({
    new: s.new === true || s.new === "true" ? true : undefined,
    tab: s.tab === "paid" ? "paid" : undefined,
    year: parseYearParam(s.year),
  }),
  component: Claims,
});

function Claims() {
  const search = Route.useSearch();
  const navigate = useNavigate();
  const { data, isLoading } = useQuery(getListClaimsQueryOptions());
  const { data: advances = [] } = useQuery(getListAdvancesQueryOptions());
  const [creating, setCreating] = useState(!!search.new);
  const [query, setQuery] = useState("");
  const allClaims = data ?? [];
  const years = Array.from(
    new Set([
      ...collectYears(allClaims, (c) => [c.periodStart, c.periodEnd]),
      ...collectYears(advances, (a) => [a.date]),
    ]),
  ).sort((a, b) => b - a);
  const filteredClaims = filterItems(allClaims, {
    year: search.year,
    query,
    getDates: (c) => [c.periodStart, c.periodEnd],
    getFields: (c) => [c.title, c.number, c.paidNote],
  });
  const filteredAdvances = filterItems(advances, {
    year: search.year,
    query,
    getDates: (a) => [a.date],
    getFields: (a) => [a.note, a.date],
  });
  const isFiltered = Boolean(search.year || query.trim());
  const openClaims = filteredClaims.filter((c) => c.status !== "paid");
  const paidClaims = filteredClaims.filter((c) => c.status === "paid");
  const openAdvances = filteredAdvances.filter((a) => a.claimStatus !== "paid");
  const paidAdvances = filteredAdvances.filter((a) => a.claimStatus === "paid");
  const activeTab: ListTab = search.tab ?? "open";
  const updateSearch = (next: { tab?: ListTab; year?: number }) =>
    navigate({
      to: "/claims",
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
  const newButton = (
    <Button onClick={() => setCreating(true)}>
      <PlusIcon />
      {m.new_claim()}
    </Button>
  );
  return (
    <>
      <PageHeader title={m.nav_claims()} description={m.claims_subtitle()} actions={newButton} />
      {isLoading ? (
        <Skeleton className="h-40" />
      ) : !allClaims.length && !advances.some((a) => a.claimStatus === "paid") ? (
        <>
          <EmptyState
            icon={FileTextIcon}
            title={m.no_claims_yet()}
            text={m.no_claims_text()}
            action={newButton}
          />
          <Advances items={openAdvances} canAdd />
        </>
      ) : (
        <Tabs value={activeTab} onValueChange={setTab}>
          <TabsList>
            <TabsTrigger value="open">
              {m.tab_open()}
              {openClaims.length ? <Badge>{openClaims.length}</Badge> : null}
            </TabsTrigger>
            <TabsTrigger value="paid">
              {m.tab_paid()}
              {paidClaims.length ? <Badge variant="secondary">{paidClaims.length}</Badge> : null}
            </TabsTrigger>
          </TabsList>
          <ListFilterBar
            query={query}
            onQueryChange={setQuery}
            placeholder={m.filter_search_claims()}
            year={search.year}
            years={years}
            onYearChange={setYear}
          />
          <TabsContent value="open">
            {openClaims.length ? (
              <ClaimList claims={openClaims} />
            ) : isFiltered ? (
              <FilterEmpty onClear={clearFilters} />
            ) : (
              <EmptyState
                icon={FileTextIcon}
                title={m.no_open_claims()}
                text={m.no_open_claims_text()}
                action={
                  <div className="flex flex-wrap justify-center gap-2">
                    {newButton}
                    <Button variant="outline" onClick={() => setTab("paid")}>
                      {m.show_paid({ count: String(paidClaims.length) })}
                    </Button>
                  </div>
                }
              />
            )}
            <Advances items={openAdvances} canAdd />
          </TabsContent>
          <TabsContent value="paid">
            {paidClaims.length ? (
              <ClaimList claims={paidClaims} />
            ) : isFiltered ? (
              <FilterEmpty onClear={clearFilters} />
            ) : (
              <p className="text-sm text-muted-foreground">{m.no_paid_claims()}</p>
            )}
            {paidAdvances.length ? <Advances items={paidAdvances} /> : null}
          </TabsContent>
        </Tabs>
      )}
      <NewClaimDialog
        open={creating}
        onOpenChange={(o) => {
          setCreating(o);
          if (!o && search.new) updateSearch({ tab: search.tab, year: search.year });
        }}
      />
    </>
  );
}

function ClaimList({ claims }: { claims: Claim[] }) {
  return (
    <Card className="gap-0 divide-y py-0">
      {claims.map((c) => (
        <Link
          key={c.id}
          to="/claims/$claimId"
          params={{ claimId: String(c.id) }}
          className="flex items-center gap-3 px-4 py-3.5 hover:bg-accent/60 sm:px-5"
        >
          <div className="grid min-w-0 flex-1 gap-1">
            <span className="truncate font-medium">{c.title || m.claim_untitled()}</span>
            <span className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
              {formatDate(c.periodStart)} – {formatDate(c.periodEnd)}
              {c.number ? <span>· {c.number}</span> : null}
              {c.currentVersion > 1 ? <Badge variant="outline">v{c.currentVersion}</Badge> : null}
            </span>
          </div>
          {c.status !== "draft" ? <Money cents={c.payout} strong /> : null}
          <ClaimStatusBadge status={c.status} />
          <ChevronRightIcon className="size-4 text-muted-foreground" />
        </Link>
      ))}
    </Card>
  );
}

function NewClaimDialog({ open, onOpenChange }: { open: boolean; onOpenChange: (o: boolean) => void }) {
  const navigate = useNavigate();
  const today = todayISO();
  const [period, setPeriod] = useState(() => quarterOf(today));
  const [title, setTitle] = useState("");
  const create = useMutation({
    ...getCreateClaimMutationOptions(),
    onSuccess: (c) => {
      invalidate("listClaims");
      onOpenChange(false);
      navigate({ to: "/claims/$claimId", params: { claimId: String(c.id) } });
    },
  });
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <ResponsiveDialogContent title={m.new_claim()} description={m.new_claim_hint()}>
        <form
          className="grid gap-4"
          onSubmit={(e) => {
            e.preventDefault();
            create.mutate({
              data: { title: title || undefined, periodStart: period.start, periodEnd: period.end },
            });
          }}
        >
          <PeriodPicker value={period} onChange={setPeriod} today={today} />
          <div className="grid grid-cols-2 gap-3">
            <FormField label={m.from()}>
              <Input
                type="date"
                value={period.start}
                onChange={(e) => setPeriod({ ...period, start: e.target.value })}
                required
              />
            </FormField>
            <FormField label={m.to()}>
              <Input
                type="date"
                value={period.end}
                min={period.start}
                onChange={(e) => setPeriod({ ...period, end: e.target.value })}
                required
              />
            </FormField>
          </div>
          <FormField label={m.claim_title_optional()}>
            <Input
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder={m.claim_title_placeholder()}
            />
          </FormField>
          <Button type="submit" disabled={create.isPending}>
            {m.create_claim()}
          </Button>
        </form>
      </ResponsiveDialogContent>
    </Dialog>
  );
}

function Advances({ items, canAdd }: { items: Advance[]; canAdd?: boolean }) {
  const [open, setOpen] = useState(false);
  const [f, setF] = useState({ date: todayISO(), amount: "", note: "" });
  const refresh = () => invalidate("listAdvances");
  const create = useMutation({
    ...getCreateAdvanceMutationOptions(),
    onSuccess: () => {
      refresh();
      setOpen(false);
      toast.success(m.advance_saved());
    },
  });
  const del = useMutation({ ...getDeleteAdvanceMutationOptions(), onSuccess: refresh });
  return (
    <Card className="mt-6">
      <CardHeader>
        <CardTitle>{m.advances()}</CardTitle>
        <CardDescription>{m.advances_hint()}</CardDescription>
        {canAdd ? (
          <CardAction>
            <Button variant="outline" size="sm" onClick={() => setOpen(true)}>
              <PiggyBankIcon />
              {m.add_advance()}
            </Button>
          </CardAction>
        ) : null}
      </CardHeader>
      <CardContent>
        {items.length === 0 ? (
          <p className="text-sm text-muted-foreground">{m.no_advances()}</p>
        ) : (
          <ul className="divide-y">
            {items.map((a) => (
              <li key={a.id} className="flex items-center justify-between gap-3 py-2 text-sm">
                <span className="grid">
                  <span>
                    {formatDate(a.date)}
                    {a.note ? ` · ${a.note}` : ""}
                  </span>
                  <span className="text-xs text-muted-foreground">
                    {a.claimId ? m.in_claim() : m.not_claimed()}
                  </span>
                </span>
                <span className="flex items-center gap-2">
                  <Money cents={a.amount} />
                  {!a.claimId ? (
                    <Button
                      variant="ghost"
                      size="icon"
                      aria-label={m.delete()}
                      onClick={() => del.mutate({ id: a.id })}
                    >
                      <Trash2Icon />
                    </Button>
                  ) : null}
                </span>
              </li>
            ))}
          </ul>
        )}
      </CardContent>
      <Dialog open={open} onOpenChange={setOpen}>
        <ResponsiveDialogContent title={m.add_advance()} description={m.advances_hint()}>
          <form
            className="grid gap-3"
            onSubmit={(e) => {
              e.preventDefault();
              create.mutate({
                data: { date: f.date, amount: parseAmount(f.amount) ?? 0, note: f.note || undefined },
              });
            }}
          >
            <div className="grid grid-cols-2 gap-3">
              <FormField label={m.date()}>
                <Input
                  type="date"
                  value={f.date}
                  onChange={(e) => setF({ ...f, date: e.target.value })}
                  required
                />
              </FormField>
              <FormField label={m.amount()}>
                <Input
                  inputMode="decimal"
                  value={f.amount}
                  onChange={(e) => setF({ ...f, amount: e.target.value })}
                  required
                />
              </FormField>
            </div>
            <FormField label={m.note_optional()}>
              <Input value={f.note} onChange={(e) => setF({ ...f, note: e.target.value })} />
            </FormField>
            <Button type="submit" disabled={create.isPending}>
              {m.save()}
            </Button>
          </form>
        </ResponsiveDialogContent>
      </Dialog>
    </Card>
  );
}
