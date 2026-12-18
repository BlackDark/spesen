import { useMutation, useQuery } from "@tanstack/react-query";
import { CopyIcon, KeyRoundIcon, Trash2Icon } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";
import {
  createApiTokenMutation,
  deleteApiTokenMutation,
  listApiTokensOptions,
} from "@/api/gen/@tanstack/react-query.gen";
import type { NewApiToken } from "@/api/gen/types.gen";
import { FormField } from "@/components/form-field";
import { Message } from "@/components/message";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Item } from "@/components/ui/item";
import { invalidate } from "@/lib/api";
import { formatTimestamp } from "@/lib/format";
import { m } from "@/paraglide/messages";

/** Personal access tokens that let an agent use the MCP endpoint. */
export function AgentAccessCard() {
  const list = useQuery(listApiTokensOptions());
  const tokens = list.data ?? [];
  const [name, setName] = useState("");
  const [created, setCreated] = useState<NewApiToken>();
  const create = useMutation({
    ...createApiTokenMutation(),
    onSuccess: (t) => {
      setName("");
      setCreated(t);
      invalidate("listApiTokens");
    },
  });
  const remove = useMutation({
    ...deleteApiTokenMutation(),
    onSuccess: (_, { path }) => {
      // A revoked secret must not stay on screen as if it still worked.
      setCreated((shown) => (shown?.id === path.id ? undefined : shown));
      invalidate("listApiTokens");
    },
  });
  const endpoint = `${window.location.origin}/mcp`;
  return (
    <Card>
      <CardHeader>
        <CardTitle>{m.agent_access()}</CardTitle>
        <CardDescription>{m.agent_access_hint()}</CardDescription>
      </CardHeader>
      <CardContent className="grid gap-4">
        <FormField label={m.agent_endpoint()}>
          <Input readOnly value={endpoint} onFocus={(e) => e.currentTarget.select()} />
        </FormField>
        {created ? <CreatedToken token={created} endpoint={endpoint} /> : null}
        {list.isError ? (
          <Message variant="error" title={list.data ? m.agent_tokens_stale() : m.agent_tokens_failed()}>
            <Button variant="outline" size="sm" onClick={() => list.refetch()}>
              {m.retry()}
            </Button>
          </Message>
        ) : null}
        {/* After a failed refresh the cached tokens stay, so they can still be revoked. */}
        {list.data === undefined ? null : tokens.length ? (
          <ul className="grid gap-2" aria-label={m.agent_tokens()}>
            {tokens.map((t) => (
              <li key={t.id}>
                <Item variant="outline" size="sm" className="justify-between">
                  <div className="grid gap-0.5">
                    <span className="font-medium">{t.name}</span>
                    <span className="text-xs text-muted-foreground">
                      {m.agent_token_created({ time: formatTimestamp(t.createdAt) })}
                      {" · "}
                      {t.lastUsedAt
                        ? m.agent_token_used({ time: formatTimestamp(t.lastUsedAt) })
                        : m.agent_token_unused()}
                    </span>
                  </div>
                  <Button
                    variant="outline"
                    size="sm"
                    aria-label={m.agent_token_delete({ name: t.name })}
                    disabled={remove.isPending}
                    onClick={() =>
                      confirm(m.confirm_delete_agent_token({ name: t.name })) &&
                      remove.mutate({ path: { id: t.id } })
                    }
                  >
                    <Trash2Icon />
                    {m.delete()}
                  </Button>
                </Item>
              </li>
            ))}
          </ul>
        ) : (
          <p className="text-sm text-muted-foreground">{m.agent_no_tokens()}</p>
        )}
        <form
          className="grid gap-3 sm:grid-cols-[1fr_auto] sm:items-end"
          onSubmit={(e) => {
            e.preventDefault();
            create.mutate({ body: { name } });
          }}
        >
          <FormField label={m.agent_token_name()}>
            <Input
              value={name}
              maxLength={100}
              placeholder={m.agent_token_name_placeholder()}
              onChange={(e) => setName(e.target.value)}
              required
            />
          </FormField>
          <Button type="submit" variant="outline" disabled={create.isPending}>
            <KeyRoundIcon />
            {m.agent_token_create()}
          </Button>
        </form>
      </CardContent>
    </Card>
  );
}

/** Copies text; without a secure context there is no clipboard, so the text stays selectable on screen. */
async function copy(text: string) {
  try {
    if (!navigator.clipboard) throw new Error("clipboard unavailable");
    await navigator.clipboard.writeText(text);
    toast.success(m.copied());
  } catch {
    toast.error(m.copy_failed());
  }
}

function CreatedToken({ token, endpoint }: { token: NewApiToken; endpoint: string }) {
  // The command asks for the token, so it never lands in the shell history.
  const command = `printf 'Token: '; read -rs TOKEN; echo\nclaude mcp add --transport http spesen ${endpoint} --header "Authorization: Bearer $TOKEN"; unset TOKEN`;
  const code = "block whitespace-pre-wrap break-all rounded bg-muted px-2 py-1 font-mono text-xs select-all";
  return (
    <Message title={m.agent_token_once({ name: token.name })}>
      <div className="grid gap-2">
        <code className={code}>{token.token}</code>
        <Button variant="outline" size="sm" className="justify-self-start" onClick={() => copy(token.token)}>
          <CopyIcon />
          {m.agent_copy_token()}
        </Button>
        <p>{m.agent_command_hint()}</p>
        <code className={code}>{command}</code>
        <Button variant="outline" size="sm" className="justify-self-start" onClick={() => copy(command)}>
          <CopyIcon />
          {m.agent_copy_command()}
        </Button>
      </div>
    </Message>
  );
}
