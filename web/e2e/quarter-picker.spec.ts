import { expect, test } from "@playwright/test";
import { loginWithEmployer, shot } from "./helpers";

/** Quarters of an earlier year are picked by clicks, without typing dates (P13, #100). */
test("claim period from quarter chips of the previous year", async ({ page }) => {
  await loginWithEmployer(page);
  await page.goto("/claims");
  await page.getByRole("button", { name: "Abrechnung" }).first().click();
  const dialog = page.getByRole("dialog");
  const from = dialog.getByLabel("Von", { exact: true });
  const to = dialog.getByLabel("Bis", { exact: true });
  const q1 = dialog.getByRole("button", { name: /^Q1/ });
  const q2 = dialog.getByRole("button", { name: /^Q2/ });
  const year = new Date().getFullYear() - 1;

  // The current quarter is preselected; two clicks still give Q1–Q2, not Q1–Q4.
  await expect(dialog.getByRole("button", { name: "Nächstes Jahr" })).toBeDisabled();
  await q1.click();
  await q2.click();
  await expect(from).toHaveValue(`${year + 1}-01-01`);
  await expect(to).toHaveValue(`${year + 1}-06-30`);

  await dialog.getByRole("button", { name: "Vorheriges Jahr" }).click();
  await expect(q1).toHaveAttribute("aria-pressed", "false");
  await expect(dialog.getByText(String(year), { exact: true })).toBeVisible();
  await q1.click();
  await q2.click();
  await expect(q1).toHaveAttribute("aria-pressed", "true");
  await expect(q2).toHaveAttribute("aria-pressed", "true");
  await expect(from).toHaveValue(`${year}-01-01`);
  await expect(to).toHaveValue(`${year}-06-30`);
  await shot(page, "claim-period-q1-q2");

  // A hand-edited date clears the highlight; a click inside the range starts over.
  await to.fill(`${year}-06-15`);
  await expect(q2).toHaveAttribute("aria-pressed", "false");
  await q2.click();
  await q1.click();
  await expect(to).toHaveValue(`${year}-06-30`);
  await dialog.getByRole("group", { name: "Monat" }).getByRole("button").nth(2).click();
  await expect(from).toHaveValue(`${year}-03-01`);
  await expect(to).toHaveValue(`${year}-03-31`);
  await q1.click();
  await q2.click();

  await dialog.getByLabel("Bezeichnung (optional)", { exact: true }).fill("Erstes Halbjahr Vorjahr");
  await dialog.getByRole("button", { name: "Abrechnung erstellen" }).click();
  await expect(page.getByRole("heading", { name: "Erstes Halbjahr Vorjahr" })).toBeVisible();
  await expect(page.getByText(`01.01.${year} – 30.06.${year}`)).toBeVisible();
});
