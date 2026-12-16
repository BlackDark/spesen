import { useMutation, useQuery } from "@tanstack/react-query";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { CheckCircle2Icon, Trash2Icon } from "lucide-react";
import {
  deleteClaimMutation,
  getClaimOptions,
  setClaimItemMutation,
} from "@/api/gen/@tanstack/react-query.gen";
import type { Preview } from "@/api/gen/types.gen";
import { ClaimActionsCard } from "@/components/claim-actions-card";
import { ClaimItems } from "@/components/claim-items";
import { ClaimVersionsCard } from "@/components/claim-versions-card";
import { BackLink, ClaimStatusBadge, IssueList, Money, PageHeader, Row } from "@/components/common";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader } from "@/components/ui/card";
import { Alert, Skeleton } from "@/components/ui/misc";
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
  if (error || !p) return <Alert variant="error">{m.not_found()}</Alert>;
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
      <CardContent className="divide-y pt-2">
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
      <Alert title={m.ready_to_submit()}>
        <span className="inline-flex items-center gap-1">
          <CheckCircle2Icon className="size-4 text-success" />
          {m.ready_to_submit_text()}
        </span>
      </Alert>
    );
  }
  return (
    <div className="grid gap-3">
      {p.blockers.length ? (
        <Alert variant="error" title={m.blockers_title()}>
          <IssueList issues={p.blockers} className="mt-1" />
        </Alert>
      ) : null}
      {p.warnings.length ? (
        <Alert variant="warning" title={m.warnings_title()}>
          <IssueList issues={p.warnings} className="mt-1" />
        </Alert>
      ) : null}
      {p.notices.length ? (
        <details className="rounded-lg border px-3 py-2 text-sm">
          <summary className="cursor-pointer text-muted-foreground">
            {m.notices_title({ count: String(p.notices.length) })}
          </summary>
          <IssueList issues={p.notices} className="mt-2" />
        </details>
      ) : null}
    </div>
  );
}
