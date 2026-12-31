import { AlertTriangleIcon, InfoIcon, OctagonXIcon } from "lucide-react";
import type * as React from "react";
import type { Issue } from "@/api/gen/model";
import { Hint } from "@/components/hint";
import { Message } from "@/components/message";
import { Badge } from "@/components/ui/badge";
import { issueText } from "@/lib/api";
import { formatDate } from "@/lib/format";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages";

const MAX_HINT_ISSUES = 5;

const issueIcon = { blocker: OctagonXIcon, warning: AlertTriangleIcon, notice: InfoIcon } as const;
const issueColor = {
  blocker: "text-destructive",
  warning: "text-warning",
  notice: "text-muted-foreground",
} as const;

const bySeverity = (issues: Issue[], severity: keyof typeof issueIcon) =>
  issues.filter((i) => i.severity === severity);

/** Lists blockers, warnings and notices with translated texts; `subject` names what an issue is about, `bullets` replaces the severity icons. */
export function IssueList({
  issues,
  subject,
  bullets = false,
  className,
}: {
  issues: Issue[];
  subject?: (issue: Issue) => React.ReactNode;
  bullets?: boolean;
  className?: string;
}) {
  if (!issues.length) return null;
  return (
    <ul className={cn("grid gap-2", className)}>
      {issues.map((is, i) => {
        const sev = (is.severity as keyof typeof issueIcon) ?? "notice";
        const Icon = issueIcon[sev] ?? InfoIcon;
        const about = subject?.(is);
        return (
          <li key={`${is.code}-${i}`} className="flex gap-2 text-sm">
            {bullets ? (
              <span aria-hidden className="select-none">
                •
              </span>
            ) : (
              <Icon className={cn("mt-0.5 size-4 shrink-0", issueColor[sev])} />
            )}
            <span className="min-w-0 wrap-anywhere">
              {about ? <span className="font-medium text-foreground">{about}: </span> : null}
              <span>{issueText(is.code, is.params)}</span>
              {is.date ? <span className="text-muted-foreground"> · {formatDate(is.date)}</span> : null}
              <span className="ml-1 text-xs text-muted-foreground">[{is.ruleId}]</span>
            </span>
          </li>
        );
      })}
    </ul>
  );
}

/** Number of blockers and warnings; hovering a badge lists them. */
export function IssueCounts({ issues }: { issues: Issue[] }) {
  const blockers = bySeverity(issues, "blocker");
  const warnings = bySeverity(issues, "warning");
  return (
    <>
      {blockers.length ? (
        <Hint text={<IssueSummary issues={blockers} />}>
          <Badge variant="destructive">
            <OctagonXIcon className="size-3" />
            {m.n_blockers({ count: String(blockers.length) })}
          </Badge>
        </Hint>
      ) : null}
      {warnings.length ? (
        <Hint text={<IssueSummary issues={warnings} />}>
          <Badge variant="warning">
            <AlertTriangleIcon className="size-3 text-warning" />
            {m.n_warnings({ count: String(warnings.length) })}
          </Badge>
        </Hint>
      ) : null}
    </>
  );
}

function IssueSummary({ issues }: { issues: Issue[] }) {
  const hidden = issues.length - MAX_HINT_ISSUES;
  return (
    <ul className="grid gap-1">
      {issues.slice(0, MAX_HINT_ISSUES).map((is, i) => (
        <li key={`${is.code}-${i}`}>
          {issueText(is.code, is.params)}
          {is.date ? ` · ${formatDate(is.date)}` : null}
        </li>
      ))}
      {hidden > 0 ? <li>{m.n_more_issues({ count: String(hidden) })}</li> : null}
    </ul>
  );
}

/** The blockers and warnings of an item, for the top of its detail view. */
export function IssueAlerts({
  issues,
  subject,
}: {
  issues: Issue[];
  subject?: React.ComponentProps<typeof IssueList>["subject"];
}) {
  const blockers = bySeverity(issues, "blocker");
  const warnings = bySeverity(issues, "warning");
  return (
    <>
      {blockers.length ? (
        <Message variant="error" title={m.blockers_title()}>
          <IssueList issues={blockers} subject={subject} bullets className="gap-1" />
        </Message>
      ) : null}
      {warnings.length ? (
        <Message variant="warning" title={m.warnings_title()}>
          <IssueList issues={warnings} subject={subject} bullets className="gap-1" />
        </Message>
      ) : null}
    </>
  );
}
