import { useQuery } from "@tanstack/react-query";
import { listReceiptsOptions } from "@/api/gen/@tanstack/react-query.gen";

const READING_POLL_MS = 2000;

/** All receipts of the user; refreshed while one of them is being read. */
export function useReceipts() {
  return useQuery({
    ...listReceiptsOptions({ query: {} }),
    refetchInterval: (query) =>
      query.state.data?.some((r) => r.reading === "pending") ? READING_POLL_MS : false,
  });
}
