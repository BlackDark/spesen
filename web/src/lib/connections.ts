import { z } from "zod";
import { getListConnectionsQueryOptions } from "@/api/gen/api";

/** The configured services an admin can test. Orval validates no plain string lists, so the schema is passed here. */
export const connectionsQuery = getListConnectionsQueryOptions({
  request: { schema: z.array(z.string()) },
});
