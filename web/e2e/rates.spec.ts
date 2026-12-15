import { expect, test } from "@playwright/test";
import { loginWithEmployer, noHorizontalScroll, shot } from "./helpers";

/** A28: an admin override with a reason changes the rate used by drafts. */
test("A28 admin overrides a rate", async ({ page }) => {
  await loginWithEmployer(page);
  // 2024 keeps this spec away from the rates other specs calculate with.
  const trip = await page.request.post("/api/trips", {
    data: {
      purpose: "Termin 2024",
      start: "2024-06-03T08:00",
      startTz: "Europe/Berlin",
      end: "2024-06-03T18:00",
      endTz: "Europe/Berlin",
    },
  });
  const id = (await trip.json()).trip.id;

  await page.goto("/admin");
  await page.getByLabel("Jahr", { exact: true }).selectOption("2024");
  await page.getByLabel("Land oder Ort suchen").fill("deutschland");
  await page.getByRole("button", { name: "Deutschland anpassen" }).click();
  await page.getByLabel("An-/Abreisetag").fill("15,50");
  await page.getByLabel("Begründung").fill("Korrektur laut Schreiben");
  await shot(page, "rates-dialog");
  await page.getByRole("button", { name: "Neuen Satz speichern" }).click();
  await expect(page.getByText("Korrektur laut Schreiben")).toBeVisible();
  await shot(page, "rates-list");

  await page.goto(`/trips/${id}`);
  await expect(page.getByText("15,50 €").first()).toBeVisible();

  await page.setViewportSize({ width: 360, height: 740 });
  await page.goto("/admin");
  await expect(page.getByLabel("Land oder Ort suchen")).toBeVisible();
  await noHorizontalScroll(page);
});
