import { defineConfig } from "orval";

// Generates web/src/api/gen from the Go server's OpenAPI document
// (go run ./cmd/spesen openapi > web/openapi.json). Never edit the output.
export default defineConfig({
  spesen: {
    input: "./openapi.json",
    output: {
      target: "src/api/gen/api.ts",
      schemas: { path: "src/api/gen/model", type: "zod" },
      client: "react-query",
      httpClient: "fetch",
      clean: true,
      // Off by default: an id with `/` or `?` in it would change the path.
      urlEncodeParameters: true,
      override: {
        mutator: { path: "src/lib/http.ts", name: "http" },
        // Both are needed: without the schema argument `http` cannot validate, and Orval does not warn.
        // Not validated even so: plain strings, numbers, booleans and lists of them (see lib/connections.ts).
        includeSchemaInArguments: true,
        fetch: { runtimeValidation: true, includeHttpResponseReturnType: false },
        // `["getClaim", id]` instead of the URL, so `["getClaim"]` invalidates every claim.
        query: { useOperationIdAsQueryKey: true },
      },
    },
  },
});
