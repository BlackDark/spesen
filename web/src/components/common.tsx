import { createLink } from "@tanstack/react-router";
import { ArrowLeftIcon, LockIcon } from "lucide-react";
import type * as React from "react";
import { Hint } from "@/components/hint";
import { Badge } from "@/components/ui/badge";
import { formatCents } from "@/lib/format";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages";

export function PageHeader({
  title,
  description,
  actions,
  back,
}: {
  title: React.ReactNode;
  description?: React.ReactNode;
  actions?: React.ReactNode;
  back?: React.ReactNode;
}) {
  return (
    <div className="mb-6 grid gap-3">
      {back}
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div className="grid min-w-0 gap-1">
          <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
          {description ? <p className="text-sm text-muted-foreground">{description}</p> : null}
        </div>
        {actions ? <div className="flex flex-wrap gap-2">{actions}</div> : null}
      </div>
    </div>
  );
}

/** Link to the parent page, for the `back` slot of PageHeader. */
export const BackLink = createLink(({ children, ...props }: React.ComponentProps<"a">) => (
  <a
    {...props}
    className="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
  >
    <ArrowLeftIcon className="size-4" />
    {children}
  </a>
));

export function Money({
  cents,
  className,
  strong,
}: {
  cents: number | undefined;
  className?: string;
  strong?: boolean;
}) {
  return (
    <span className={cn("tabular whitespace-nowrap", strong && "font-semibold", className)}>
      {formatCents(cents)}
    </span>
  );
}

export function ClaimStatusBadge({ status }: { status: string }) {
  switch (status) {
    case "paid":
      return <Badge variant="success">{m.status_paid()}</Badge>;
    case "submitted":
      return <Badge>{m.status_submitted()}</Badge>;
    default:
      return <Badge variant="outline">{m.status_draft()}</Badge>;
  }
}

export function ItemClaimBadge({
  claimId,
  claimLabel,
  claimStatus,
  locked,
}: {
  claimId: number | null;
  claimLabel?: string;
  claimStatus?: string;
  locked: boolean;
}) {
  if (!claimId) {
    return <Badge variant="secondary">{m.not_claimed()}</Badge>;
  }
  const statusText =
    claimStatus === "paid"
      ? m.status_paid()
      : claimStatus === "submitted"
        ? m.status_submitted()
        : claimStatus === "draft"
          ? m.status_draft()
          : "";
  const label = claimLabel
    ? statusText
      ? `${claimLabel} · ${statusText}`
      : claimLabel
    : statusText || m.in_claim();
  const variant = claimStatus === "paid" ? "success" : "outline";
  const badge = (
    <Badge variant={variant}>
      {locked ? <LockIcon className="size-3" /> : null}
      {label}
    </Badge>
  );
  return locked ? <Hint text={m.trip_locked_text()}>{badge}</Hint> : badge;
}

/** Key/value rows for summaries. */
export function Row({
  label,
  children,
  strong,
}: {
  label: React.ReactNode;
  children: React.ReactNode;
  strong?: boolean;
}) {
  return (
    <div
      className={cn("flex items-baseline justify-between gap-4 py-1.5 text-sm", strong && "font-semibold")}
    >
      <span className={cn(!strong && "text-muted-foreground")}>{label}</span>
      <span className="text-right">{children}</span>
    </div>
  );
}

export const costTypeLabel = (t: string): string =>
  ({
    transport: m.cost_transport(),
    meals: m.cost_meals(),
    lodging: m.cost_lodging(),
    incidental: m.cost_incidental(),
    hospitality: m.cost_hospitality(),
    tools_equipment: m.cost_tools_equipment(),
    software_services: m.cost_software_services(),
    other_outlay: m.cost_other_outlay(),
  })[t] ?? t;
