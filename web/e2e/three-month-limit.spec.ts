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
