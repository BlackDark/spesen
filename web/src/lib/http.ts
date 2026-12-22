type Schema = { parse(value: unknown): unknown };

/** Fetch wrapper for the Orval client: throws the API's error body, validates successful responses. */
export async function http<T>(
  url: string,
  { schema, ...init }: RequestInit & { schema?: Schema } = {},
): Promise<T> {
  const res = await fetch(url, { credentials: "same-origin", ...init });
  // The generated event stream reads the response itself, also an empty 204.
  if (res.ok && new Headers(init.headers).get("accept") === "text/event-stream") return res as T;
  const body = await readBody(res);
  if (!res.ok) throw body ?? { status: res.status };
  return (schema ? schema.parse(body) : body) as T;
}

/** JSON → value, text → string, other media types → Blob, no content → undefined. */
async function readBody(res: Response): Promise<unknown> {
  const type = res.headers.get("content-type");
  if (!type || res.status === 204) return (await res.text()) || undefined;
  if (type.includes("json")) {
    const text = await res.text();
    return text ? JSON.parse(text) : undefined;
  }
  return /^text\/|xml/.test(type) ? res.text() : res.blob();
}
