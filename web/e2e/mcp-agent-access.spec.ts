import { expect, type Page, test } from "@playwright/test";
import { loginAsNewUser, receiptPng, shot } from "./helpers";

/** Calls an MCP tool the way a stateless 2026-07-28 client does. */
function callTool(page: Page, token: string, name: string, args: Record<string, unknown> = {}) {
  return page.request.post("/mcp", {
    headers: {
      Authorization: `Bearer ${token}`,
      Accept: "application/json, text/event-stream",
      "Mcp-Protocol-Version": "2026-07-28",
      "Mcp-Method": "tools/call",
      "Mcp-Name": name,
    },
    data: {
      jsonrpc: "2.0",
      id: 1,
      method: "tools/call",
      params: {
        name,
        arguments: args,
        _meta: {
          "io.modelcontextprotocol/protocolVersion": "2026-07-28",
          "io.modelcontextprotocol/clientInfo": { name: "e2e", version: "1" },
          "io.modelcontextprotocol/clientCapabilities": {},
        },
      },
    },
  });
}

test("A40 a token gives an agent access until it is deleted", async ({ page }) => {
  await loginAsNewUser(page, "agent-user");
  await page.goto("/settings?section=security");
  await expect(page.getByLabel("MCP-Adresse")).toHaveValue(/\/mcp$/);
  await expect(page.getByText("Noch keine Tokens.")).toBeVisible();

  await page.getByLabel("Name des neuen Tokens").fill("Claude");
  await page.getByRole("button", { name: "Token erstellen" }).click();
  await expect(page.getByText("Token „Claude“ erstellt.", { exact: false })).toBeVisible();
  const token =
    (await page
      .locator("code")
      .filter({ hasText: /^spesen_/ })
      .textContent()) ?? "";
  expect(token).toMatch(/^spesen_[\w-]{40,}$/);
  await expect(page.getByText("noch nie benutzt")).toBeVisible();
  await shot(page, "settings-agent-access");

  const upload = await callTool(page, token, "upload_receipt", {
    filename: "taxi.png",
    content: receiptPng(40).toString("base64"),
  });
  expect(upload.status()).toBe(200);
  expect(JSON.stringify(await upload.json())).toContain('\\"status\\":\\"inbox\\"');

  await page.reload();
  await expect(page.getByText(/zuletzt benutzt/)).toBeVisible();
  await page.goto("/receipts");
  await expect(page.getByText("taxi.png")).toBeVisible();

  await page.goto("/settings?section=security");
  page.once("dialog", (d) => d.accept());
  await page.getByRole("button", { name: "Token Claude löschen" }).click();
  await expect(page.getByText("Noch keine Tokens.")).toBeVisible();
  expect((await callTool(page, token, "get_overview")).status()).toBe(401);

  // Deleting the token just created also removes its secret from the screen.
  await page.getByLabel("Name des neuen Tokens").fill("Temp");
  await page.getByRole("button", { name: "Token erstellen" }).click();
  await expect(page.getByText("Token „Temp“ erstellt.", { exact: false })).toBeVisible();
  page.once("dialog", (d) => d.accept());
  await page.getByRole("button", { name: "Token Temp löschen" }).click();
  await expect(page.getByText("Token „Temp“ erstellt.", { exact: false })).toHaveCount(0);
});
