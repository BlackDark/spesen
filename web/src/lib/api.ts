import { QueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import type * as operations from "@/api/gen/api";
import { formatCountry, formatDate } from "@/lib/format";
import { m } from "@/paraglide/messages";

/** Error body of the API (see internal/api ErrorModel). */
export type ApiError = {
  status?: number;
  code?: string;
  message?: string;
  params?: Record<string, string>;
  errors?: { message?: string; location?: string }[];
};

type MessageFn = (params?: Record<string, string>) => string;
const messages = m as unknown as Record<string, MessageFn | undefined>;

/** Translates an API error code into the UI language. */
export function errorText(err: unknown): string {
  const e = (err ?? {}) as ApiError;
  const fn = e.code ? messages[`err_${e.code.replace(/[.-]/g, "_")}`] : undefined;
  if (fn) return fn(e.params ?? {});
  if (e.code === "validation" && e.errors?.length) {
    return `${m.err_validation()} (${e.errors.map((x) => x.location?.replace(/^body\./, "") ?? x.message).join(", ")})`;
  }
  if (e.status === 401) return m.err_unauthorized();
  return e.message ?? m.err_unknown();
}

/** Translates a calculation issue code. */
export function issueText(code: string, params?: Record<string, string>): string {
  const fn = messages[`issue_${code.replace(/[.-]/g, "_")}`];
  const shown = { ...params };
  if (params?.start) shown.start = formatDate(params.start);
  if (params?.country) shown.country = formatCountry(params.country);
  if (params?.rateCountry) shown.rateCountry = formatCountry(params.rateCountry);
  return fn ? fn(shown) : code;
}

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: (count, err) => (err as ApiError)?.status === undefined && count < 2,
      staleTime: 10_000,
    },
    mutations: {
      onError: (err) => {
        toast.error(errorText(err));
      },
    },
  },
});

type Operations = typeof operations;

/** The API operations with a query, so with a key that can be invalidated. */
type QueryId = {
  [K in keyof Operations]: `get${Capitalize<K>}QueryKey` extends keyof Operations ? K : never;
}[keyof Operations];

/** Marks every cached result of the named API operations as outdated and reloads those on screen. */
export function invalidate(...ids: QueryId[]) {
  return Promise.all(ids.map((id) => queryClient.invalidateQueries({ queryKey: [id] })));
}
