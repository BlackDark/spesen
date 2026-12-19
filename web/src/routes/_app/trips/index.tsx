import { useQuery } from "@tanstack/react-query";
import { createFileRoute, Link, useNavigate } from "@tanstack/react-router";
import { ChevronRightIcon, MapIcon, PlusIcon } from "lucide-react";
import { listTripsOptions } from "@/api/gen/@tanstack/react-query.gen";
import type { TripListItem } from "@/api/gen/types.gen";
import { ItemClaimBadge, Money, PageHeader } from "@/components/common";
import { EmptyState } from "@/components/empty-state";
import { IssueCounts } from "@/components/issues";
import { Badge } from "@/components/ui/badge";
import { Button, buttonVariants } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { formatRange } from "@/lib/format";
import { m } from "@/paraglide/messages";

type ListTab = "open" | "paid";

export const Route = createFileRoute("/_app/trips/")({
  validateSearch: (s: Record<string, unknown>): { tab?: ListTab } => ({
    tab: s.tab === "paid" ? "paid" : undefined,
  }),
  component: Trips,
});

function Trips() {
  const search = Route.useSearch();
  const navigate = useNavigate();
  const { data, isLoading } = useQuery(listTripsOptions());
  const openTrips = (data ?? []).filter((t) => t.claimStatus !== "paid");
  const paidTrips = (data ?? []).filter((t) => t.claimStatus === "paid");
  const activeTab: ListTab = search.tab ?? "open";
  const setTab = (v: string) =>
    navigate({ to: "/trips", search: v === "paid" ? { tab: "paid" } : {}, replace: true });
  const newButton = (
    <Link to="/trips/new" className={buttonVariants()}>
      <PlusIcon />
      {m.new_trip()}
    </Link>
  );
  return (
    <>
      <PageHeader title={m.nav_trips()} description={m.trips_subtitle()} actions={newButton} />
      {isLoading ? (
        <Skeleton className="h-40" />
      ) : !data?.length ? (
        <EmptyState icon={MapIcon} title={m.no_trips()} text={m.no_trips_text()} action={newButton} />
      ) : (
        <Tabs value={activeTab} onValueChange={setTab}>
          <TabsList>
            <TabsTrigger value="open">
              {m.tab_open()}
              {openTrips.length ? <Badge>{openTrips.length}</Badge> : null}
            </TabsTrigger>
            <TabsTrigger value="paid">
              {m.tab_paid()}
              {paidTrips.length ? <Badge variant="secondary">{paidTrips.length}</Badge> : null}
            </TabsTrigger>
          </TabsList>
          <TabsContent value="open">
            {openTrips.length ? (
              <TripList trips={openTrips} />
            ) : (
              <EmptyState
                icon={MapIcon}
                title={m.no_open_trips()}
                text={m.no_open_trips_text()}
                action={
                  <div className="flex flex-wrap justify-center gap-2">
                    {newButton}
                    <Button variant="outline" onClick={() => setTab("paid")}>
                      {m.show_paid({ count: String(paidTrips.length) })}
                    </Button>
                  </div>
                }
              />
            )}
          </TabsContent>
          <TabsContent value="paid">
            {paidTrips.length ? (
              <TripList trips={paidTrips} />
            ) : (
              <p className="text-sm text-muted-foreground">{m.no_paid_trips()}</p>
            )}
          </TabsContent>
        </Tabs>
      )}
    </>
  );
}

function TripList({ trips }: { trips: TripListItem[] }) {
  return (
    <Card className="gap-0 divide-y py-0">
      {trips.map((t) => (
        <Link
          key={t.id}
          to="/trips/$tripId"
          params={{ tripId: String(t.id) }}
          className="flex items-center gap-3 px-4 py-3.5 hover:bg-accent/60 sm:px-5"
        >
          <div className="grid min-w-0 flex-1 gap-1">
            <div className="flex flex-wrap items-center gap-2">
              <span className="truncate font-medium">{t.purpose}</span>
              {t.destination ? (
                <span className="truncate text-sm text-muted-foreground">· {t.destination}</span>
              ) : null}
            </div>
            <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
              <span>{formatRange(t.start, t.end)}</span>
              <ItemClaimBadge
                claimId={t.claimId}
                claimLabel={t.claimLabel}
                claimStatus={t.claimStatus}
                locked={t.locked}
              />
              <IssueCounts issues={t.issues} />
            </div>
          </div>
          <Money cents={t.total} strong />
          <ChevronRightIcon className="size-4 text-muted-foreground" />
        </Link>
      ))}
    </Card>
  );
}
