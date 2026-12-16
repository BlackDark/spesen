import { useMutation, useQuery } from "@tanstack/react-query";
import { createFileRoute, Link, useNavigate } from "@tanstack/react-router";
import { CarIcon, LockIcon, MoreHorizontalIcon, PencilIcon, Trash2Icon } from "lucide-react";
import { toast } from "sonner";
import { deleteTripMutation, getTripOptions } from "@/api/gen/@tanstack/react-query.gen";
import { BackLink, costTypeLabel, Money, PageHeader, Row } from "@/components/common";
import { IssueList } from "@/components/issues";
import { nightKinds } from "@/components/lodging-card";
import { Message } from "@/components/message";
import { TripAllowancesCard } from "@/components/trip-allowances-card";
import { TripExpensesCard } from "@/components/trip-expenses-card";
import { buttonVariants } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Skeleton } from "@/components/ui/skeleton";
import { invalidate } from "@/lib/api";
import { formatCents, formatLocalDateTime, formatWeekday } from "@/lib/format";
import { m } from "@/paraglide/messages";

export const Route = createFileRoute("/_app/trips/$tripId/")({ component: TripPage });

function TripPage() {
  const { tripId } = Route.useParams();
  const id = Number(tripId);
  const navigate = useNavigate();
  const query = getTripOptions({ path: { id } });
  const { data, isLoading, error } = useQuery(query);
  const del = useMutation({
    ...deleteTripMutation(),
    onSuccess: () => {
      invalidate("listTrips");
      toast.success(m.trip_deleted());
      navigate({ to: "/trips" });
    },
  });
  if (isLoading) return <Skeleton className="h-96" />;
  if (error || !data) return <Message variant="error">{m.not_found()}</Message>;
  const { trip, result } = data;
  const t = result.totals;
  const expenseName = (expenseId?: number) => {
    const e = data.expenses.find((x) => x.id === expenseId);
    return e && (e.supplier || costTypeLabel(e.costType));
  };
  const notes = trip.notes?.trim();
  const back = <BackLink to="/trips">{m.nav_trips()}</BackLink>;
  return (
    <>
      <PageHeader
        back={back}
        title={trip.purpose}
        description={`${formatLocalDateTime(trip.start)} – ${formatLocalDateTime(trip.end)}${trip.destination ? ` · ${trip.destination}` : ""}`}
        actions={
          trip.locked ? null : (
            <>
              <Link
                to="/trips/$tripId/edit"
                params={{ tripId }}
                className={buttonVariants({ variant: "outline" })}
              >
                <PencilIcon />
                {m.edit()}
              </Link>
              <DropdownMenu>
                <DropdownMenuTrigger
                  className={buttonVariants({ variant: "ghost", size: "icon" })}
                  aria-label={m.more_actions()}
                >
                  <MoreHorizontalIcon />
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end" className="w-auto min-w-44">
                  <DropdownMenuItem
                    variant="destructive"
                    onClick={() => {
                      if (confirm(m.confirm_delete_trip())) del.mutate({ path: { id } });
                    }}
                  >
                    <Trash2Icon />
                    {m.delete()}
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </>
          )
        }
      />

      {trip.locked ? (
        <Message className="mb-4" title={m.trip_locked({ claim: trip.claimLabel ?? "" })}>
          <span className="inline-flex items-center gap-1">
            <LockIcon className="size-3.5" />
            {m.trip_locked_text()}
          </span>
        </Message>
      ) : null}

      <div className="grid gap-4 lg:grid-cols-[1fr_20rem]">
        <div className="grid min-w-0 gap-4">
          {data.issues.length ? (
            <Card>
              <CardContent>
                <IssueList issues={data.issues} subject={(is) => expenseName(is.expenseId)} />
              </CardContent>
            </Card>
          ) : null}
          {notes ? (
            <Card>
              <CardHeader>
                <CardTitle>{m.notes()}</CardTitle>
              </CardHeader>
              <CardContent className="whitespace-pre-wrap wrap-anywhere text-sm">{notes}</CardContent>
            </Card>
          ) : null}
          <TripExpensesCard data={data} />
          <TripAllowancesCard days={result.days} total={t.meals} />
          {result.nights.length ? (
            <Card>
              <CardHeader>
                <CardTitle>{m.lodging_title()}</CardTitle>
              </CardHeader>
              <CardContent className="grid gap-1">
                {result.nights.map((n) => (
                  <div
                    key={n.date}
                    className="flex items-center justify-between gap-3 border-b py-2 text-sm last:border-0"
                  >
                    <div className="grid">
                      <span className="font-medium">{m.night_of({ date: formatWeekday(n.date) })}</span>
                      <span className="text-xs text-muted-foreground">
                        {nightKinds().find((k) => k.value === n.kind)?.label ?? m.not_set()}
                      </span>
                    </div>
                    {n.kind === "private_allowance" ? (
                      <Money cents={n.allowance} />
                    ) : (
                      <span className="text-xs text-muted-foreground">
                        {n.kind === "private_actual" ? m.via_invoice() : "–"}
                      </span>
                    )}
                  </div>
                ))}
              </CardContent>
            </Card>
          ) : null}
          {result.journeys.length ? (
            <Card>
              <CardHeader>
                <CardTitle>{m.mileage_title()}</CardTitle>
              </CardHeader>
              <CardContent className="grid gap-1">
                {result.journeys.map((j) => (
                  <div
                    key={j.journeyId}
                    className="flex items-center justify-between gap-3 border-b py-2 text-sm last:border-0"
                  >
                    <span className="flex items-center gap-2">
                      <CarIcon className="size-4 text-muted-foreground" />
                      {formatWeekday(j.date)} · {(j.distanceMeters / 1000).toLocaleString()} km ×{" "}
                      {formatCents(j.centsPerKm)}
                    </span>
                    <Money cents={j.amount} />
                  </div>
                ))}
              </CardContent>
            </Card>
          ) : null}
        </div>

        <Card className="h-fit lg:sticky lg:top-6">
          <CardHeader>
            <CardDescription>{m.trip_total()}</CardDescription>
            <p className="text-3xl font-semibold tracking-tight">
              <Money cents={t.total} />
            </p>
          </CardHeader>
          <CardContent className="divide-y">
            <Row label={m.meals_allowance()}>
              <Money cents={t.meals} />
            </Row>
            <Row label={m.lodging_allowance()}>
              <Money cents={t.lodgingAllowance} />
            </Row>
            <Row label={m.mileage()}>
              <Money cents={t.mileage} />
            </Row>
            <Row label={m.expenses_reimbursed()}>
              <Money cents={t.expenses} />
            </Row>
            {t.companyPaid > 0 ? (
              <Row label={m.company_paid_info()}>
                <span className="text-muted-foreground">
                  <Money cents={t.companyPaid} />
                </span>
              </Row>
            ) : null}
          </CardContent>
        </Card>
      </div>
    </>
  );
}
