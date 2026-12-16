import { useMutation, useQuery } from "@tanstack/react-query";
import { PlugZapIcon } from "lucide-react";
import { listConnectionsOptions, testConnectionMutation } from "@/api/gen/@tanstack/react-query.gen";
import { Message } from "@/components/message";
import { Button } from "@/components/ui/button";
import { formatSeconds } from "@/lib/format";
import { useUser } from "@/lib/session";
import { m } from "@/paraglide/messages";

/** Lets an admin test a configured service; shows nothing to anyone else. */
export function ConnectionTest({ service, hint }: { service: "reader" | "folder"; hint: string }) {
  const { admin } = useUser();
  const { data: configured } = useQuery({ ...listConnectionsOptions(), enabled: admin });
  const test = useMutation(testConnectionMutation());
  if (!admin || !configured?.includes(service)) return null;
  return (
    <div className="grid justify-items-start gap-2 border-t pt-3">
      <p className="text-xs text-muted-foreground">{hint}</p>
      <Button
        variant="outline"
        size="sm"
        onClick={() => test.mutate({ path: { service } })}
        disabled={test.isPending}
      >
        <PlugZapIcon />
        {test.isPending ? m.connection_testing() : m.connection_test()}
      </Button>
      {!test.data || test.isPending ? null : test.data.error ? (
        <Message variant="error" title={m.connection_failed()}>
          <p className="break-words">
            {test.data.error === "timeout" ? m.connection_timeout() : test.data.error}
          </p>
        </Message>
      ) : (
        <Message title={m.connection_ok({ seconds: formatSeconds(test.data.durationMs) })} />
      )}
    </div>
  );
}
