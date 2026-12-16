import { useMutation, useQuery } from "@tanstack/react-query";
import { createFileRoute, Link, useNavigate } from "@tanstack/react-router";
import { CheckCircle2Icon, Trash2Icon } from "lucide-react";
import {
  deleteClaimMutation,
  getClaimOptions,
  setClaimItemMutation,
} from "@/api/gen/@tanstack/react-query.gen";
import type { Issue, Preview } from "@/api/gen/types.gen";
import { ClaimActionsCard } from "@/components/claim-actions-card";
import { ClaimItems } from "@/components/claim-items";
import { ClaimVersionsCard } from "@/components/claim-versions-card";
import { BackLink, ClaimStatusBadge, costTypeLabel, Money, PageHeader, Row } from "@/components/common";
import { IssueAlerts, IssueList } from "@/components/issues";
import { Message } from "@/components/message";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { invalidate } from "@/lib/api";
import { formatDate } from "@/lib/format";
import { m } from "@/paraglide/messages";

export const Route = createFileRoute("/_app/claims/$claimId")({ component: ClaimPage });

function ClaimPage() {
  const { claimId } = Route.useParams();
  const id = Number(claimId);
  const navigate = useNavigate();
  const query = getClaimOptions({ path: { id } });
  const { data: p, isLoading, error } = useQuery(query);
  const refresh = () => {
    invalidate("getClaim", "listClaims", "listTrips", "listOutlays", "listAdvances", "getDashboard");
  };
  const item = useMutation({ ...setClaimItemMutation(), onSuccess: refresh });
  const del = useMutation({
    ...deleteClaimMutation(),
    onSuccess: () => {
      refresh();
      navigate({ to: "/claims" });
    },
  });
  if (isLoading) return <Skeleton className="h-96" />;
  if (error || !p) return <Message variant="error">{m.not_found()}</Message>;
  const c = p.claim;
  const draft = c.status === "draft";

  return (
    <>
      <PageHeader
        back={<BackLink to="/claims">{m.nav_claims()}</BackLink>}
        title={
          <span className="flex flex-wrap items-center gap-3">
            {c.title || c.number || m.claim_untitled()}
            <ClaimStatusBadge status={c.status} />
          </span>
        }
        description={`${formatDate(c.periodStart)} – ${formatDate(c.periodEnd)}${c.number ? ` · ${c.number}` : ""}${c.currentVersion ? ` · ${m.version_n({ n: String(c.currentVersion) })}` : ""}`}
        actions={
          draft && c.currentVersion === 0 ? (
            <Button
              variant="ghost"
              className="text-destructive"
              onClick={() => confirm(m.confirm_delete_claim()) && del.mutate({ path: { id } })}
            >
              <Trash2Icon />
              {m.delete()}
            </Button>
          ) : null
        }
      />

      <div className="grid gap-4 lg:grid-cols-[1fr_21rem]">
        <div className="grid min-w-0 gap-4">
          {draft ? <IssuesCard p={p} /> : null}

          <ClaimItems
            p={p}
            onToggle={(kind, itemId, include) =>
              item.mutate({ path: { id }, body: { kind, id: itemId, include } })
            }
          />
          {c.versions.length ? <ClaimVersionsCard claim={c} /> : null}
        </div>

        <div className="grid h-fit gap-4 lg:sticky lg:top-6">
          <SummaryCard p={p} />
          <ClaimActionsCard p={p} onDone={refresh} />
        </div>
      </div>
    </>
  );
}

function SummaryCard({ p }: { p: Preview }) {
  const t = p.totals;
  return (
    <Card>
      <CardHeader>
        <CardDescription>{t.repayment ? m.repayment() : m.payout()}</CardDescription>
        <p className={`text-3xl font-semibold tracking-tight ${t.repayment ? "text-destructive" : ""}`}>
          <Money cents={Math.abs(t.payout)} />
        </p>
      </CardHeader>
      <CardContent className="divide-y">
        <Row label={m.travel_reimbursement()}>
          <Money cents={t.travel} />
        </Row>
        <Row label={m.standalone_outlays()}>
          <Money cents={t.outlays} />
        </Row>
        <Row label={m.reimbursement_total()} strong>
          <Money cents={t.reimbursement} />
        </Row>
        <Row label={m.less_advances()}>
          <Money cents={-t.advances} />
        </Row>
      </CardContent>
    </Card>
  );
}

function IssuesCard({ p }: { p: Preview }) {
  if (!p.blockers.length && !p.warnings.length && !p.notices.length) {
    return (
      <Message title={m.ready_to_submit()}>
        <span className="inline-flex items-center gap-1">
          <CheckCircle2Icon className="size-4 text-success" />
          {m.ready_to_submit_text()}
        </span>
      </Message>
    );
  }
  const subject = (is: Issue) => <IssueSubject p={p} issue={is} />;
  return (
    <div className="grid gap-3">
      <IssueAlerts issues={[...p.blockers, ...p.warnings]} subject={subject} />
      {p.notices.length ? (
        <details className="rounded-lg border px-3 py-2 text-sm">
          <summary className="cursor-pointer text-muted-foreground">
            {m.notices_title({ count: String(p.notices.length) })}
          </summary>
          <IssueList issues={p.notices} subject={subject} className="mt-2" />
        </details>
      ) : null}
    </div>
  );
}

/** Links to the trip or outlay an issue is about and names the affected expense of a trip. */
function IssueSubject({ p, issue }: { p: Preview; issue: Issue }) {
  const className = "underline underline-offset-2 hover:text-primary";
  const trip = p.trips.find((t) => t.trip.id === issue.tripId);
  if (trip) {
    const expense = trip.expenses.find((e) => e.id === issue.expenseId);
    return (
      <>
        <Link to="/trips/$tripId" params={{ tripId: String(trip.trip.id) }} className={className}>
          {trip.trip.purpose}
        </Link>
        {expense ? ` · ${expense.supplier || costTypeLabel(expense.costType)}` : null}
      </>
    );
  }
  const outlay = p.outlays.find((o) => o.expense.id === issue.expenseId)?.expense;
  return outlay ? (
    <Link to="/outlays" className={className}>
      {outlay.description || outlay.supplier}
    </Link>
  ) : null;
}
