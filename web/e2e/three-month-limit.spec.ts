import { expect, test } from "@playwright/test";
import { loginWithEmployer, shot } from "./helpers";

/** A15: long attendance at one work location warns until the user assesses or excludes it. */
test("A15 three-month limit warning and assessment", async ({ page }) => {
  await loginWithEmployer(page);
  let last = 0;
  for (const date of ["2025-01-13", "2025-02-03", "2025-02-24", "2025-03-17", "2025-04-14"]) {
    const res = await page.request.post("/api/trips", {
      data: {
        purpose: `Werkstermin ${date}`,
        workLocation: "Werk Hamburg",
        start: `${date}T08:00`,
        startTz: "Europe/Berlin",
        end: `${date}T18:00`,
        endTz: "Europe/Berlin",
      },
    });
    expect(res.ok()).toBeTruthy();
    last = (await res.json()).trip.id;
  }
  await page.goto(`/trips/${last}`);
  const warning = page.getByText("Seit 13.01.2025 ohne vierwöchige Unterbrechung an „Werk Hamburg“");
  await expect(warning).toBeVisible();

  await page.getByRole("link", { name: "Bearbeiten" }).click();
  await expect(page.getByLabel("Tätigkeitsstätte (optional)")).toHaveValue("Werk Hamburg");
  await page.getByText("Weitere Angaben", { exact: true }).click();
  await page.getByLabel("Beurteilung zur Dreimonatsfrist (optional)").fill("Nur ein Tag pro Woche vor Ort");
  await shot(page, "three-month-form");
  await page.getByRole("button", { name: "Änderungen speichern" }).click();
  await expect(page.getByText("nicht angewendet: Nur ein Tag pro Woche vor Ort")).toBeVisible();
  await expect(warning).toHaveCount(0);
  await shot(page, "three-month-detail");
});

test("A15 days of a trip longer than three months can be excluded", async ({ page }) => {
  await loginWithEmployer(page);
  await page.goto("/trips/new");
  await page.getByLabel("Anlass", { exact: true }).fill("Langer Einsatz");
  await page.getByLabel("Tätigkeitsstätte (optional)").fill("Werk Bremen");
  await page.getByLabel("Abfahrt", { exact: true }).fill("2024-01-08");
  await page.getByLabel("Rückkehr", { exact: true }).fill("2024-04-09");
  await page.getByLabel("Alle Nächte:").selectOption("employer");
  await page.getByText("Weitere Angaben", { exact: true }).click();
  for (const day of ["Mo., 08.04.", "Di., 09.04."]) {
    const row = page.locator("div", { has: page.getByRole("checkbox", { name: day, exact: true }) }).last();
    await row.getByRole("checkbox", { name: day, exact: true }).check();
    await row.getByPlaceholder("Begründung").fill("Dreimonatsfrist");
  }
  await page.getByRole("button", { name: "Reise speichern" }).click();
  await expect(page.getByRole("heading", { name: "Langer Einsatz" })).toBeVisible();
  await expect(page.getByText("ohne vierwöchige Unterbrechung")).toHaveCount(0);
});
