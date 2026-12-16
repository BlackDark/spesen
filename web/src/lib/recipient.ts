import type { ExpenseInput } from "@/api/gen/types.gen";

export type Recipient = ExpenseInput["recipient"];

const words = (name: string) => name.toLowerCase().match(/[\p{L}\p{N}]+/gu) ?? [];

/** Whether the name printed on an invoice is the employer's, with or without legal form and address. */
export function recipientFromName(name: string | undefined, employer: string | undefined): Recipient {
  const [printed, expected] = [words(name ?? ""), words(employer ?? "")];
  if (!printed.length || !expected.length) return undefined;
  const [short, long] = printed.length < expected.length ? [printed, expected] : [expected, printed];
  return ` ${long.join(" ")} `.includes(` ${short.join(" ")} `) ? "employer" : "other";
}
