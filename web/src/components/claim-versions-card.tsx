import { DownloadIcon } from "lucide-react";
import type { Claim } from "@/api/gen/types.gen";
import { Money } from "@/components/common";
import { Badge } from "@/components/ui/badge";
import { buttonVariants } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { formatDate } from "@/lib/format";
import { m } from "@/paraglide/messages";

export function ClaimVersionsCard({ claim }: { claim: Claim }) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>{m.versions()}</CardTitle>
        <CardDescription>{m.versions_hint()}</CardDescription>
      </CardHeader>
      <CardContent>
        <ul className="divide-y">
          {claim.versions.map((v) => (
            <li key={v.version} className="grid gap-1.5 py-3 sm:grid-cols-[1fr_auto] sm:items-center">
              <div className="grid gap-0.5">
                <span className="flex items-center gap-2 text-sm font-medium">
                  {m.version_n({ n: String(v.version) })}
                  {v.supersededAt ? (
                    <Badge variant="outline">{m.superseded()}</Badge>
                  ) : (
                    <Badge variant="success">{m.current()}</Badge>
                  )}
                </span>
                <span className="text-xs text-muted-foreground">
                  {m.submitted_on({ date: formatDate(v.submittedAt) })} · <Money cents={v.payout} />
                </span>
                {v.unlockReason ? (
                  <span className="text-xs text-muted-foreground">
                    {m.unlocked_because({ reason: v.unlockReason })}
                  </span>
                ) : null}
              </div>
              <div className="flex gap-2">
                <a
                  href={`/api/claims/${claim.id}/versions/${v.version}/pdf`}
                  className={buttonVariants({ variant: "outline", size: "sm" })}
                >
                  <DownloadIcon />
                  PDF
                </a>
                {v.summarySha256 ? (
                  <a
                    href={`/api/claims/${claim.id}/versions/${v.version}/summary`}
                    className={buttonVariants({ variant: "outline", size: "sm" })}
                  >
                    <DownloadIcon />
                    {m.summary_pdf_short()}
                  </a>
                ) : null}
                <a
                  href={`/api/claims/${claim.id}/versions/${v.version}/zip`}
                  className={buttonVariants({ variant: "outline", size: "sm" })}
                >
                  <DownloadIcon />
                  ZIP
                </a>
              </div>
            </li>
          ))}
        </ul>
      </CardContent>
    </Card>
  );
}
