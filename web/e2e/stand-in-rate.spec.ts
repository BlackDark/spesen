import { expect, test } from "@playwright/test";
import { loginAsNewUser, shot } from "./helpers";

test("A35 a country missing from the BMF table uses Luxembourg's rate", async ({ page }) => {
  await loginAsNewUser(page, "stand-in-user");
  await page.goto("/trips/new");
  await page.getByLabel("Anlass", { exact: true }).fill("Projekt Tripolis");
  await page.getByLabel("Abfahrt", { exact: true }).fill("2026-05-04");
  await page.locator("#startTime").fill("08:00");
  await page.getByLabel("Rückkehr", { exact: true }).fill("2026-05-06");
  await page.locator("#endTime").fill("18:00");
  await page.getByRole("checkbox", { name: "Auslandsreise (Ortswechsel erfassen)" }).check();
  await page.getByRole("button", { name: "Ortswechsel hinzufügen" }).click();
  await page.getByLabel(/^Land/).selectOption({ label: "Libyen" });
  const nights = page.getByLabel(/^Nacht nach/);
  await nights.nth(0).selectOption("employer");
  await nights.nth(1).selectOption("employer");
  await page.getByRole("button", { name: "Reise speichern" }).click();

  await expect(page.getByRole("heading", { name: "Projekt Tripolis" })).toBeVisible();
  await expect(
    page.getByText("Libyen steht nicht in der BMF-Tabelle 2026. Es gilt der Satz für Luxemburg."),
  ).toHaveCount(1);
  await expect(page.getByText("147,00 €").first()).toBeVisible();
  await shot(page, "stand-in-rate");

  await page.goto("/claims");
  await page.getByRole("button", { name: "Abrechnung" }).first().click();
  const claim = page.getByRole("dialog");
  await claim.getByLabel("Von", { exact: true }).fill("2026-04-01");
  await claim.getByLabel("Bis", { exact: true }).fill("2026-06-30");
  await claim.getByRole("button", { name: "Abrechnung erstellen" }).click();
  await page.getByRole("button", { name: "Einreichen" }).click();
  await expect(page.getByText(/Abrechnung A-\d{4}-\d{3} eingereicht/)).toBeVisible();
});
