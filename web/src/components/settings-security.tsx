import { useMutation, useQuery } from "@tanstack/react-query";
import { KeyRoundIcon, LinkIcon } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";
import { changePasswordMutation, listAuditOptions } from "@/api/gen/@tanstack/react-query.gen";
import { FormField } from "@/components/form-field";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { useSession, useUser } from "@/lib/session";
import { m } from "@/paraglide/messages";

export function SecurityCard() {
  const user = useUser();
  const { data: session } = useSession();
  const [pw, setPw] = useState({ current: "", next: "" });
  const change = useMutation({
    ...changePasswordMutation(),
    onSuccess: () => {
      setPw({ current: "", next: "" });
      toast.success(m.password_changed());
    },
  });
  return (
    <Card>
      <CardHeader>
        <CardTitle>{m.security()}</CardTitle>
      </CardHeader>
      <CardContent className="grid gap-5">
        {session?.oidcEnabled ? (
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="grid gap-0.5">
              <span className="text-sm font-medium">{session.oidcLabel}</span>
              <span className="text-xs text-muted-foreground">
                {user.oidcLinked ? m.oidc_is_linked() : m.oidc_not_linked()}
              </span>
            </div>
            <Button variant="outline" onClick={() => window.location.assign("/auth/oidc/login?link=1")}>
              <LinkIcon />
              {user.oidcLinked ? m.oidc_relink() : m.oidc_link()}
            </Button>
          </div>
        ) : null}
        {session?.passwordEnabled ? (
          <form
            className="grid gap-3 sm:grid-cols-[1fr_1fr_auto] sm:items-end"
            onSubmit={(e) => {
              e.preventDefault();
              change.mutate({ body: pw });
            }}
          >
            <FormField label={m.current_password()}>
              <Input
                type="password"
                autoComplete="current-password"
                value={pw.current}
                onChange={(e) => setPw({ ...pw, current: e.target.value })}
              />
            </FormField>
            <FormField label={m.new_password()}>
              <Input
                type="password"
                autoComplete="new-password"
                minLength={10}
                value={pw.next}
                onChange={(e) => setPw({ ...pw, next: e.target.value })}
                required
              />
            </FormField>
            <Button type="submit" variant="outline" disabled={change.isPending}>
              <KeyRoundIcon />
              {m.change_password()}
            </Button>
          </form>
        ) : null}
      </CardContent>
    </Card>
  );
}

export function AuditCard() {
  const { data } = useQuery(listAuditOptions({ query: { limit: 50 } }));
  return (
    <details className="group rounded-xl border bg-card">
      <summary className="cursor-pointer px-5 py-4 text-sm font-medium">{m.audit_trail()}</summary>
      <div className="max-h-96 overflow-auto border-t px-5 py-3">
        <ul className="grid gap-1.5 text-xs">
          {(data ?? []).map((e) => (
            <li key={e.id} className="grid grid-cols-[9rem_1fr] gap-2">
              <span className="text-muted-foreground tabular">{e.at.replace("T", " ").slice(0, 16)}</span>
              <span>
                {e.entity} #{e.entityId} · {e.action}
                {e.reason ? ` · ${e.reason}` : ""}
              </span>
            </li>
          ))}
        </ul>
      </div>
    </details>
  );
}
