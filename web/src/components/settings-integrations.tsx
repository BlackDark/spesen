import { useQuery } from "@tanstack/react-query";
import { listReceiptFoldersOptions } from "@/api/gen/@tanstack/react-query.gen";
import { ConnectionTest } from "@/components/connection-test";
import { ReceiptFolders } from "@/components/receipt-folders";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { useSession } from "@/lib/session";
import { m } from "@/paraglide/messages";

export function ReaderCard() {
  const { data: session } = useSession();
  const reader = session?.receiptReader;
  return (
    <IntegrationCard title={m.integration_reader()} hint={m.integration_reader_hint()} on={!!reader}>
      <p className="text-sm text-muted-foreground">
        {reader ? m.reading_notice({ reader }) : m.integration_reader_off()}
      </p>
      <ConnectionTest service="reader" hint={m.connection_reader_hint()} />
    </IntegrationCard>
  );
}

export function FolderCard() {
  const { data: folders } = useQuery(listReceiptFoldersOptions());
  if (!folders) return null;
  return (
    <IntegrationCard
      title={m.integration_folder()}
      hint={m.integration_folder_hint()}
      on={folders.length > 0}
    >
      {folders.length ? (
        <ReceiptFolders />
      ) : (
        <p className="text-sm text-muted-foreground">{m.integration_folder_off()}</p>
      )}
      <ConnectionTest service="folder" hint={m.connection_folder_hint()} />
    </IntegrationCard>
  );
}

function IntegrationCard({
  title,
  hint,
  on,
  children,
}: {
  title: string;
  hint: string;
  on: boolean;
  children: React.ReactNode;
}) {
  return (
    <Card>
      <CardHeader>
        <div className="flex flex-wrap items-center justify-between gap-2">
          <CardTitle>{title}</CardTitle>
          <Badge variant={on ? "success" : "outline"}>{on ? m.integration_on() : m.integration_off()}</Badge>
        </div>
        <CardDescription>{hint}</CardDescription>
      </CardHeader>
      <CardContent className="grid gap-3">{children}</CardContent>
    </Card>
  );
}
