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
  const q3 = dialog.getByRole("button", { name: /^Q3/ });
  const year = new Date().getFullYear() - 1;

  // The current quarter is preselected; two clicks still give Q1–Q2, not Q1–Q4.
  await expect(dialog.getByRole("button", { name: "Nächstes Jahr" })).toBeDisabled();
  await q1.click();
  await q2.click();
  await expect(from).toHaveValue(`${year + 1}-01-01`);
  await expect(to).toHaveValue(`${year + 1}-06-30`);

  // A year change drops a pending first click; focus stays in the stepper.
  await q3.click();
  await dialog.getByRole("button", { name: "Vorheriges Jahr" }).click();
  await dialog.getByRole("button", { name: "Nächstes Jahr" }).click();
  await expect(dialog.getByRole("button", { name: "Vorheriges Jahr" })).toBeFocused();
  await q1.click();
  await expect(from).toHaveValue(`${year + 1}-01-01`);
  await expect(to).toHaveValue(`${year + 1}-03-31`);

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

  // A hand-edited date clears the highlight.
  await to.fill(`${year}-06-15`);
  await expect(q1).toHaveAttribute("aria-pressed", "false");
  await expect(q2).toHaveAttribute("aria-pressed", "false");

  // Reverse order selects the same run; a click inside a finished range starts over.
  await q3.click();
  await q1.click();
  await expect(from).toHaveValue(`${year}-01-01`);
  await expect(to).toHaveValue(`${year}-09-30`);
  await q2.click();
  await expect(from).toHaveValue(`${year}-04-01`);
  await expect(to).toHaveValue(`${year}-06-30`);
  await expect(q1).toHaveAttribute("aria-pressed", "false");
  await expect(q3).toHaveAttribute("aria-pressed", "false");

  // Months across the row break; no quarter matches, so none is highlighted.
  await dialog.getByRole("button", { name: `Mai ${year}`, exact: true }).click();
  await dialog.getByRole("button", { name: `August ${year}`, exact: true }).click();
  await expect(from).toHaveValue(`${year}-05-01`);
  await expect(to).toHaveValue(`${year}-08-31`);
  for (const q of [q1, q2, q3]) await expect(q).toHaveAttribute("aria-pressed", "false");

  await q1.click();
  await q2.click();

  await dialog.getByLabel("Bezeichnung (optional)", { exact: true }).fill("Erstes Halbjahr Vorjahr");
  await dialog.getByRole("button", { name: "Abrechnung erstellen" }).click();
  await expect(page.getByRole("heading", { name: "Erstes Halbjahr Vorjahr" })).toBeVisible();
  await expect(page.getByText(`01.01.${year} – 30.06.${year}`)).toBeVisible();
});

/** Dates typed for another year move the year stepper there, so the matching quarter lights up. */
test("typed dates move the period picker to their year", async ({ page }) => {
  await loginWithEmployer(page);
  await page.goto("/claims");
  await page.getByRole("button", { name: "Abrechnung" }).first().click();
  const dialog = page.getByRole("dialog");
  const year = new Date().getFullYear() - 1;

  await dialog.getByLabel("Von", { exact: true }).fill(`${year}-04-01`);
  await dialog.getByLabel("Bis", { exact: true }).fill(`${year}-06-30`);
  await expect(dialog.getByText(String(year), { exact: true })).toBeVisible();
  await expect(dialog.getByRole("button", { name: /^Q2/ })).toHaveAttribute("aria-pressed", "true");
});
