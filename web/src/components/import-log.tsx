import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { listImportLogOptions } from "@/api/gen/@tanstack/react-query.gen";
import type { ImportLogEntry } from "@/api/gen/types.gen";
import { Message } from "@/components/message";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { errorText } from "@/lib/api";
import { formatSeconds, formatTimestamp } from "@/lib/format";
import { m } from "@/paraglide/messages";

const outcomes = {
  imported: { label: m.import_log_imported, variant: "success" },
  duplicate: { label: m.import_log_duplicate, variant: "outline" },
  rejected: { label: m.import_log_rejected, variant: "destructive" },
  read: { label: m.import_log_read, variant: "success" },
  read_failed: { label: m.import_log_read_failed, variant: "warning" },
} as const;

function origin({ source, reader, durationMs }: ImportLogEntry): string {
  if (source === "upload") return m.import_log_upload();
  if (source === "folder") return m.import_log_folder();
  return m.import_log_reading({ reader: reader ?? "", seconds: formatSeconds(durationMs ?? 0) });
}

export function ImportLogCard() {
  const { data, error, refetch } = useQuery({ ...listImportLogOptions(), refetchOnMount: "always" });
  return (
    <Card>
      <CardHeader>
        <CardTitle>{m.import_log()}</CardTitle>
        <CardDescription>{m.import_log_hint()}</CardDescription>
      </CardHeader>
      <CardContent>
        {error ? (
          <Message variant="error">
            <p>{errorText(error)}</p>
            <Button variant="outline" size="sm" className="mt-2" onClick={() => refetch()}>
              {m.retry()}
            </Button>
          </Message>
        ) : !data ? (
          <Skeleton className="h-24" />
        ) : data.length ? (
          <ul className="divide-y">
            {data.map((e) => (
              <ImportLogRow key={e.id} entry={e} />
            ))}
          </ul>
        ) : (
          <p className="text-sm text-muted-foreground">{m.import_log_empty()}</p>
        )}
      </CardContent>
    </Card>
  );
}

function ImportLogRow({ entry }: { entry: ImportLogEntry }) {
  const { label, variant } = outcomes[entry.outcome];
  return (
    <li className="flex items-start justify-between gap-3 py-2.5">
      <div className="grid min-w-0 gap-0.5">
        {entry.receiptId ? (
          <Link
            to="/receipts"
            search={{ focus: entry.receiptId }}
            className="truncate text-sm font-medium underline-offset-4 hover:underline"
          >
            {entry.filename}
          </Link>
        ) : (
          <span className="truncate text-sm font-medium">{entry.filename}</span>
        )}
        <span className="text-xs break-words text-muted-foreground">
          {formatTimestamp(entry.at)} · {origin(entry)}
        </span>
        {entry.reason ? (
          <span className="text-xs break-words text-muted-foreground">{errorText(entry.reason)}</span>
        ) : null}
      </div>
      <Badge variant={variant}>{label()}</Badge>
    </li>
  );
}
