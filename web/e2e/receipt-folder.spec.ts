import { expect, test } from "@playwright/test";
import { loginAsNewUser, noHorizontalScroll, receiptPng, shot } from "./helpers";

const folder = `http://127.0.0.1:${Number(process.env.E2E_PORT ?? 18090) + 2}/Belege`;

test("A32 files from the watched folder arrive in the inbox", async ({ page }) => {
  await page.request.put(`${folder}/scan-taxi.png`, { data: receiptPng(81) });
  await page.request.put(`${folder}/kaputt.pdf`, { data: Buffer.from("no pdf") });
  // The server imports for the account "folder-user" (see serve.sh).
  await loginAsNewUser(page, "folder-user");

  await expect(async () => {
    await page.goto("/receipts");
    await expect(page.getByText("scan-taxi.png")).toBeVisible({ timeout: 2_000 });
  }).toPass({ timeout: 40_000 });
  await page.reload();
  await expect(page.getByText("Neue Dateien im WebDAV-Ordner „Belege“ werden automatisch")).toBeVisible();
  await expect(page.getByText("kaputt.pdf: Nur JPEG, PNG und PDF werden unterstützt.")).toBeVisible();
  await noHorizontalScroll(page);
  await shot(page, "receipt-folder");
  await page.goto("/settings?section=integrations");
  await expect(page.getByText("Neue Dateien im WebDAV-Ordner „Belege“ werden automatisch")).toBeVisible();

  await loginAsNewUser(page, "no-folder-user");
  await page.goto("/receipts");
  await expect(page.getByText("Eingang ist leer")).toBeVisible();
  await expect(page.getByText("WebDAV-Ordner")).toHaveCount(0);
});
