import { useQuery } from "@tanstack/react-query";
import { listReceiptFoldersOptions } from "@/api/gen/@tanstack/react-query.gen";
import type { WatchedFolder } from "@/api/gen/types.gen";
import { Alert } from "@/components/ui/misc";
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
    <div className="mb-4 grid gap-3">
      <p className="text-sm text-muted-foreground">
        {m.folder_notice({ folder: name, time: formatTimestamp(lastRun) })}
      </p>
      {error ? (
        <Alert variant="warning" title={m.folder_error({ folder: name })}>
          <p className="break-words whitespace-pre-line">{error}</p>
        </Alert>
      ) : null}
      {rejected.length ? (
        <Alert variant="warning" title={m.folder_rejected({ folder: name })}>
          <ul>
            {rejected.map((r) => (
              <li key={r.at + r.filename} className="break-words">
                {r.filename}: {errorText(r.reason)}
              </li>
            ))}
          </ul>
        </Alert>
      ) : null}
    </div>
  );
}
