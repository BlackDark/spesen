import { useQuery } from "@tanstack/react-query";
import { getListReceiptsQueryOptions } from "@/api/gen/api";

const READING_POLL_MS = 2000;

/** All receipts of the user; refreshed while one of them is being read. */
export function useReceipts() {
  return useQuery({
    ...getListReceiptsQueryOptions({}),
    refetchInterval: (query) =>
      query.state.data?.some((r) => r.reading === "pending") ? READING_POLL_MS : false,
  });
}
