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

test("A33 the recipient of a large invoice is checked against the employer", async ({ page }) => {
  await loginAsNewUser(page, "recipient-user");
  const invoice = { date: "2026-05-04", supplier: "Notebook Nord", currency: "EUR", gross: "1299.00" };
  await nextAnswer(page, { ...invoice, recipient: "Max Muster" });
  await page.goto("/outlays");
  await page.getByRole("button", { name: "Auslage", exact: true }).first().click();
  const dialog = page.getByRole("dialog");
  const recipient = dialog.getByLabel("Rechnungsempfänger");
  await expect(recipient).toHaveCount(0);
  await dialog
    .locator('input[type="file"]')
    .last()
    .setInputFiles({ name: "notebook.png", mimeType: "image/png", buffer: receiptPng(73) });
  await expect(recipient).toHaveValue("other");
  await expect(dialog.getByText("Auf dem Beleg: Max Muster")).toBeVisible();
  await shot(page, "invoice-recipient");
  await dialog.getByLabel("Zweck").fill("Notebook");
  await dialog.getByRole("button", { name: "Speichern" }).click();
  await expect(dialog).toHaveCount(0);

  const [outlay] = await (await page.request.get("/api/outlays")).json();
  expect(outlay.recipient).toBe("other");
  await page.getByText("Notebook Nord").first().click();
  await dialog.getByLabel("Rechnungsempfänger").selectOption("employer");
  await dialog.getByRole("button", { name: "Speichern" }).click();
  await expect(dialog).toHaveCount(0);
  const [corrected] = await (await page.request.get("/api/outlays")).json();
  expect(corrected.recipient).toBe("employer");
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
