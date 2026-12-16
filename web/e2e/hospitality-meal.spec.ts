import { expect, test } from "@playwright/test";
import { loginAsNewUser, shot } from "./helpers";

test("A34 the user's own meal at a hospitality reduces the allowance", async ({ page }) => {
  await loginAsNewUser(page, "hospitality-user");
  const created = await page.request.post("/api/trips", {
    data: {
      purpose: "Kundentermin",
      start: "2026-05-04T08:00",
      startTz: "Europe/Berlin",
      end: "2026-05-04T22:00",
      endTz: "Europe/Berlin",
    },
  });
  expect(created.ok()).toBeTruthy();
  await page.goto(`/trips/${(await created.json()).trip.id}`);
  await page.getByRole("button", { name: "Ausgabe", exact: true }).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByLabel("Kostenart", { exact: true }).selectOption("hospitality");
  await dialog.getByLabel("Betrag brutto", { exact: true }).fill("120");
  await dialog.getByLabel("Lieferant / Händler", { exact: true }).fill("Gasthaus");
  await dialog.getByLabel("Anlass der Bewirtung").fill("Projektstart");
  await dialog.getByLabel("Ort / Restaurant").fill("Gasthaus, Hamburg");
  await dialog.getByLabel("Teilnehmer", { exact: true }).fill("User\nKundin");
  await dialog.getByLabel("Deine eigene Mahlzeit").selectOption("dinner");
  await dialog.getByRole("checkbox", { name: "Angaben sind vollständig und richtig" }).check();
  await shot(page, "hospitality-meal");
  await dialog.getByRole("button", { name: "Speichern" }).click();
  await expect(dialog).toHaveCount(0);

  await expect(page.getByText("2,80 €").first()).toBeVisible();
  await page.getByRole("link", { name: "Bearbeiten" }).click();
  await expect(page.getByText("aus Bewirtung vorgeschlagen")).toBeVisible();
  await expect(page.getByRole("checkbox", { name: "Abendessen" }).first()).toBeChecked();
});
