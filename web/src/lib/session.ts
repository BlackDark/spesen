import { useQuery } from "@tanstack/react-query";
import { getGetSessionQueryOptions } from "@/api/gen/api";

export const sessionQuery = getGetSessionQueryOptions();

export function useSession() {
  return useQuery(sessionQuery);
}

/** The logged-in user; routes below the authenticated layout guarantee it. */
export function useUser() {
  const { data } = useSession();
  if (!data?.user) throw new Error("not logged in");
  return data.user;
}
