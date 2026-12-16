import { expect, test } from "@playwright/test";
import { loginWithEmployer, shot } from "./helpers";

test("a closed section opens when a required field in it is empty", async ({ page }) => {
  await loginWithEmployer(page);
  await page.goto("/trips/new");
  await page.getByLabel("Anlass", { exact: true }).fill("Ohne Zeitzone");
  await page.getByLabel("Ziel", { exact: true }).fill("Köln");
  await page.getByLabel("Abfahrt", { exact: true }).fill("2026-06-09");
  await page.locator("#startTime").fill("08:00");
  await page.getByLabel("Rückkehr", { exact: true }).fill("2026-06-09");
  await page.locator("#endTime").fill("18:00");

  const section = page.getByRole("button", { name: "Weitere Angaben" });
  const timeZone = page.locator("#tz");
  await section.click();
  await timeZone.fill("");
  await section.click();
  await expect(timeZone).toBeHidden();

  await page.getByRole("button", { name: "Reise speichern" }).click();
  await expect(timeZone).toBeFocused();
  await expect(page).toHaveURL(/\/trips\/new$/);
  await shot(page, "section-trip-form");
});

test("an outlay in a foreign currency switches between rate and debited amount", async ({ page }) => {
  await loginWithEmployer(page);
  await page.goto("/outlays");
  await page.getByRole("button", { name: "Auslage", exact: true }).first().click();
  const dialog = page.getByRole("dialog");
  await dialog.getByLabel("Währung").selectOption("USD");

  const rate = dialog.getByRole("radio", { name: "Wechselkurs" });
  const debit = dialog.getByRole("radio", { name: "Tatsächliche Abbuchung" });
  await expect(rate).toBeChecked();
  await rate.press("ArrowRight");
  await expect(debit).toBeChecked();
  await expect(dialog.getByLabel("Abgebuchter Betrag in €")).toBeVisible();
  await dialog.getByText("Wechselkurs", { exact: true }).click();
  await expect(dialog.getByLabel("Kurs: USD je 1 €")).toBeVisible();

  const vat = dialog.getByRole("button", { name: /^Umsatzsteuer/ });
  await expect(vat).toHaveAttribute("aria-expanded", "false");
  await vat.click();
  await dialog.getByRole("button", { name: "Steuersatz hinzufügen" }).click();
  await expect(vat).toContainText("1");
  await shot(page, "section-vat-fx");
  await dialog.getByRole("button", { name: "Entfernen" }).click();
  await expect(vat).toHaveAttribute("aria-expanded", "false");
});
