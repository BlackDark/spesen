import { expect, type Page, test } from "@playwright/test";
import { loginAsNewUser, receiptPng, shot } from "./helpers";

const reader = `http://127.0.0.1:${Number(process.env.E2E_PORT ?? 18090) + 1}`;

async function nextAnswer(page: Page, answer: Record<string, unknown>) {
  expect((await page.request.put(reader, { data: answer })).ok()).toBeTruthy();
}

test.afterEach(({ page }) => nextAnswer(page, {}));

test("A31 a receipt fills empty fields of a new outlay", async ({ page }) => {
  await loginAsNewUser(page, "reading-user");
  await nextAnswer(page, {
    date: "2026-05-04",
    supplier: "Bürobedarf Nord",
    currency: "EUR",
    gross: "133.17",
    cost_type: "software_services",
    vat: [
      { rate: "7", gross: "117.70" },
      { rate: "19", gross: "15.47" },
    ],
    uncertain: ["supplier"],
  });
  await page.goto("/outlays");
  await page.getByRole("button", { name: "Auslage", exact: true }).first().click();
  const dialog = page.getByRole("dialog");
  await dialog.getByLabel("Lieferant / Händler").fill("Mein Händler");
  await dialog
    .locator('input[type="file"]')
    .last()
    .setInputFiles({ name: "rechnung.png", mimeType: "image/png", buffer: receiptPng(71) });

  await expect(dialog.getByText("Aus dem Beleg ausgefüllt")).toBeVisible();
  await expect(dialog.getByText("Unsicher: Lieferant / Händler")).toBeVisible();
  await expect(dialog.getByLabel("Datum", { exact: true })).toHaveValue("2026-05-04");
  await expect(dialog.locator("#amount")).toHaveValue("133,17");
  await expect(dialog.locator("#costType")).toHaveValue("software_services");
  await expect(dialog.getByLabel("Lieferant / Händler")).toHaveValue("Mein Händler");
  await expect(dialog.getByText("2 Steuersatz/-sätze")).toBeVisible();
  await shot(page, "receipt-reading");
  const outlays = await (await page.request.get("/api/outlays")).json();
  expect(outlays).toHaveLength(0);
});

test("A31 a failed reading can be repeated", async ({ page }) => {
  await loginAsNewUser(page, "reading-retry-user");
  await nextAnswer(page, { fail: true });
  await page.goto("/receipts");
  await expect(page.getByText("Neue Belege werden zum Auslesen an e2e-model gesendet.")).toBeVisible();
  await page
    .locator('main input[type="file"]')
    .first()
    .setInputFiles({ name: "taxi.png", mimeType: "image/png", buffer: receiptPng(72) });
  const dialog = page.getByRole("dialog");
  await expect(dialog.getByText("Der Beleg konnte nicht automatisch gelesen werden.")).toBeVisible();
  await nextAnswer(page, { supplier: "Taxi Nord", currency: "EUR", gross: "23.50" });
  await dialog.getByRole("button", { name: "Beleg auslesen" }).click();
  await expect(dialog.getByText("Taxi Nord")).toBeVisible();
  await expect(dialog.getByText("23,50 €")).toBeVisible();
});
