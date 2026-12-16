import { expect, type Page, test } from "@playwright/test";
import { login, loginAsNewUser, receiptPng, shot } from "./helpers";

type Lodging = { night: string; payer: "user" | "employer"; amount: string; breakfast?: boolean };

/** Geneva has the meal rates of TEST_FOREIGN; only the lodging rate needs an override. */
async function useFixtureLodgingRate(page: Page) {
  await login(page);
  const table = await (await page.request.get("/api/admin/rates?year=2026")).json();
  const geneva = table.rates.find((r: { country: string; city: string }) => r.city === "Genf");
  expect(geneva).toMatchObject({ full: 7000, partial: 4700 });
  const res = await page.request.post(`/api/admin/rates/${geneva.id}/override`, {
    data: { full: 7000, partial: 4700, lodging: 10000, reason: "Fixture F02" },
  });
  expect(res.ok()).toBeTruthy();
}

async function addReceipt(page: Page, n: number) {
  const dialog = page.getByRole("dialog");
  await dialog
    .locator('input[type="file"]')
    .first()
    .setInputFiles({ name: `f02-${n}.png`, mimeType: "image/png", buffer: receiptPng(n) });
  await dialog.getByRole("button", { name: `Lesbar – bestätigen: f02-${n}.png` }).click();
  await expect(dialog.getByRole("button", { name: /Lesbar – bestätigen/ })).toHaveCount(0);
}

async function addHotel(page: Page, n: number, { night, payer, amount, breakfast }: Lodging) {
  await page.getByRole("button", { name: "Ausgabe", exact: true }).click();
  const dialog = page.getByRole("dialog");
  await addReceipt(page, n);
  await dialog.getByLabel("Kostenart", { exact: true }).selectOption("lodging");
  await dialog.getByLabel("Betrag brutto", { exact: true }).fill(amount);
  await dialog.getByLabel("Bezahlt von", { exact: true }).selectOption(payer);
  await dialog.getByLabel("Lieferant / Händler", { exact: true }).fill(`Hotel ${night}`);
  for (const label of ["Mo., 04.05.", "Di., 05.05.", "Mi., 06.05."])
    await dialog.getByRole("checkbox", { name: label, exact: true }).setChecked(label === night);
  if (Number(amount) > 250) await dialog.getByLabel("Rechnungsempfänger").selectOption("employer");
  if (breakfast)
    await dialog.getByRole("checkbox", { name: "Frühstück im Preis enthalten", exact: true }).check();
  await dialog.getByRole("button", { name: "Speichern" }).click();
  await expect(page.getByRole("button", { name: `Hotel ${night}` })).toBeVisible();
}

/** A29: company-paid, actual-cost and allowance nights on one foreign trip pay out 510.00. */
test("F02 foreign trip with three lodging payment methods", async ({ page }) => {
  await useFixtureLodgingRate(page);
  await loginAsNewUser(page, "user-f02");

  await page.goto("/trips/new");
  await page.getByLabel("Anlass", { exact: true }).fill("Messe Genf");
  await page.getByLabel("Abfahrt", { exact: true }).fill("2026-05-04");
  await page.locator("#startTime").fill("08:00");
  await page.getByLabel("Rückkehr", { exact: true }).fill("2026-05-07");
  await page.locator("#endTime").fill("18:00");
  await page.getByRole("checkbox", { name: "Auslandsreise (Ortswechsel erfassen)" }).check();
  await page.getByRole("button", { name: "Ortswechsel hinzufügen" }).click();
  await page.getByLabel(/^Land/).selectOption("CH");
  await page.getByLabel(/^Ort \(optional\)/).selectOption("Genf");
  const nights = page.getByLabel(/^Nacht nach/);
  await nights.nth(0).selectOption("private_allowance");
  await nights.nth(1).selectOption("private_actual");
  await nights.nth(2).selectOption("private_allowance");
  await page.getByRole("button", { name: "Reise speichern" }).click();
  await expect(page.getByRole("heading", { name: "Messe Genf" })).toBeVisible();

  await addHotel(page, 101, { night: "Mo., 04.05.", payer: "employer", amount: "300", breakfast: true });
  await addHotel(page, 102, { night: "Di., 05.05.", payer: "user", amount: "160" });
  await addHotel(page, 103, { night: "Mi., 06.05.", payer: "user", amount: "90" });
  await page.getByRole("button", { name: "Ausgabe", exact: true }).click();
  const transport = page.getByRole("dialog");
  await addReceipt(page, 104);
  await transport.getByLabel("Kostenart", { exact: true }).selectOption("transport");
  await transport.getByLabel("Betrag brutto", { exact: true }).fill("30");
  await transport.getByLabel("Lieferant / Händler", { exact: true }).fill("Bahn");
  await transport.getByRole("button", { name: "Speichern" }).click();
  await expect(page.getByText("Bahn", { exact: true })).toBeVisible();

  // The company-paid night cannot also earn the allowance.
  const conflict = page.getByText("Eine von der Firma bezahlte Nacht kann nicht privat erstattet werden.");
  await expect(conflict).toBeVisible();
  await page.getByRole("link", { name: "Bearbeiten" }).click();
  await nights.nth(0).selectOption("employer");
  await page.getByRole("button", { name: "Änderungen speichern" }).click();
  await expect(page.getByRole("heading", { name: "Messe Genf" })).toBeVisible();
  await expect(conflict).toHaveCount(0);

  await expect(page.getByText("56,00 €").first()).toBeVisible();
  await expect(page.getByText("300,00 €").first()).toBeVisible();
  await expect(page.getByText("510,00 €").first()).toBeVisible();
  await shot(page, "f02-trip");

  await page.goto("/claims");
  await page.getByRole("button", { name: "Abrechnung" }).first().click();
  const claim = page.getByRole("dialog");
  await claim.getByLabel("Von", { exact: true }).fill("2026-04-01");
  await claim.getByLabel("Bis", { exact: true }).fill("2026-06-30");
  await claim.getByRole("button", { name: "Abrechnung erstellen" }).click();
  await expect(page.getByText("Bereit zum Einreichen")).toBeVisible();
  await page.getByRole("button", { name: "Einreichen" }).click();
  await expect(page.getByText(/Abrechnung A-\d{4}-\d{3} eingereicht/)).toBeVisible();
  await expect(page.getByText("510,00 €").first()).toBeVisible();
  await shot(page, "f02-claim");
});
