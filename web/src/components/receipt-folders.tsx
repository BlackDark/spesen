import { useQuery } from "@tanstack/react-query";
import { listReceiptFoldersOptions } from "@/api/gen/@tanstack/react-query.gen";
import type { WatchedFolder } from "@/api/gen/types.gen";
import { Message } from "@/components/message";
import { errorText } from "@/lib/api";
import { formatTimestamp } from "@/lib/format";
import { m } from "@/paraglide/messages";

/** Folders imported into the user's inbox, with what needs attention. */
export function ReceiptFolders() {
  const { data = [] } = useQuery(listReceiptFoldersOptions());
  return data.map((f) => <ReceiptFolder key={f.name} folder={f} />);
}

function ReceiptFolder({ folder: { name, lastRun, error, rejected } }: { folder: WatchedFolder }) {
  return (
    <div className="grid gap-3">
      <p className="text-sm text-muted-foreground">
        {m.folder_notice({ folder: name, time: formatTimestamp(lastRun) })}
      </p>
      {error ? (
        <Message variant="warning" title={m.folder_error({ folder: name })}>
          <p className="break-words whitespace-pre-line">{error}</p>
        </Message>
      ) : null}
      {rejected.length ? (
        <Message variant="warning" title={m.folder_rejected({ folder: name })}>
          <ul className="list-disc pl-4">
            {rejected.map((r) => (
              <li key={r.at + r.filename} className="break-words">
                {r.filename}: {errorText(r.reason)}
              </li>
            ))}
          </ul>
        </Message>
      ) : null}
    </div>
  );
}
