import { QueryClient } from "@tanstack/react-query";
import { afterEach, expect, test, vi } from "vitest";
import { changePassword, getClaim, getEmployer, getTrip, uploadReceipt } from "@/api/gen/api";
import { connectionsQuery } from "@/lib/connections";
import { http } from "@/lib/http";

// The real generated operations over a stubbed fetch: checks http.ts together with orval.config.ts.
function answer(status: number, body?: unknown, contentType = "application/json") {
  const fetch = vi.fn(async (_url: string, _init?: RequestInit) => {
    const text = body === undefined ? null : JSON.stringify(body);
    return new Response(text, { status, headers: { "content-type": contentType } });
  });
  vi.stubGlobal("fetch", fetch);
  return fetch;
}

afterEach(() => vi.unstubAllGlobals());

test("rejects a response that does not match the schema", async () => {
  answer(200, { unexpected: 1 });
  await expect(getClaim(1)).rejects.toThrow();
});

test("rejects a plain list that does not match its schema", async () => {
  answer(200, {});
  await expect(new QueryClient().fetchQuery({ ...connectionsQuery, retry: false })).rejects.toThrow();
  answer(200, ["reader"]);
  await expect(new QueryClient().fetchQuery(connectionsQuery)).resolves.toEqual(["reader"]);
});

test("throws the API's error body", async () => {
  answer(409, { status: 409, detail: "closed" }, "application/problem+json");
  await expect(getEmployer()).rejects.toMatchObject({ status: 409, detail: "closed" });
});

test("accepts an empty answer", async () => {
  answer(204);
  await expect(changePassword({ current: "a", next: "b" })).resolves.toBeUndefined();
});

test("returns a file unchanged", async () => {
  const bytes = new Uint8Array([0xff, 0xfe, 0x00]);
  vi.stubGlobal("fetch", async () => new Response(bytes, { headers: { "content-type": "application/pdf" } }));
  const file = await http<Blob>("/api/receipts/1/file");
  expect(new Uint8Array(await file.arrayBuffer())).toEqual(bytes);
});

test("encodes path parameters", async () => {
  const fetch = answer(404, {});
  await expect(getTrip("a/b?c" as never)).rejects.toBeDefined();
  expect(fetch.mock.calls[0]?.[0]).toBe("/api/trips/a%2Fb%3Fc");
});

test("uploads the file itself with its name and the session cookie", async () => {
  const fetch = answer(500, {});
  const file = new Blob(["x"]);
  await expect(uploadReceipt(file, { filename: "a b.pdf" })).rejects.toBeDefined();
  const [url, init] = fetch.mock.calls[0] ?? [];
  expect(url).toMatch(/filename=a(\+|%20)b\.pdf$/);
  expect(init?.body).toBe(file);
  expect(init?.credentials).toBe("same-origin");
});
