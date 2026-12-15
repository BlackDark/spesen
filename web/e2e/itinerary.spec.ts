import { expect, test } from "@playwright/test";
import { loginWithEmployer, shot } from "./helpers";

/** A16: a whole day in transit blocks the trip until its schedule is confirmed. */
test("A16 confirmed schedule for a day in transit", async ({ page }) => {
  await loginWithEmployer(page);
  await page.goto("/trips/new");
  await page.getByLabel("Anlass", { exact: true }).fill("Langstreckenflug");
  await page.getByLabel("Abfahrt", { exact: true }).fill("2025-09-01");
  await page.getByLabel("Rückkehr", { exact: true }).fill("2025-09-04");
  const nights = page.getByLabel(/^Nacht nach/);
  await expect(nights).toHaveCount(3);
  await nights.nth(0).selectOption("in_transit");
  await nights.nth(2).selectOption("employer");
  await nights.nth(1).selectOption("employer");
  await expect(page.getByText("Tagesplan bestätigen")).toHaveCount(0);
  await nights.nth(1).selectOption("in_transit");
  await expect(page.getByText("Tagesplan bestätigen")).toBeVisible();

  await page.getByRole("button", { name: "Reise speichern" }).click();
  await expect(page.getByText("Für diesen Sondertag fehlt der bestätigte Tagesplan")).toBeVisible();

  await page.getByRole("link", { name: "Bearbeiten" }).click();
  const day = page.getByRole("group").filter({ has: page.getByLabel("Land", { exact: true }) });
  await expect(day).toHaveCount(1);
  await day.getByLabel("Land", { exact: true }).selectOption({ label: "Frankreich" });
  await day.getByLabel("Tagesart").selectOption("full");
  await day.getByLabel("Begründung").fill("Flug über zwei Nächte");
  await shot(page, "itinerary-schedule");
  await page.getByRole("button", { name: "Änderungen speichern" }).click();
  await expect(page.getByRole("heading", { name: "Langstreckenflug" })).toBeVisible();
  await expect(page.getByText("Für diesen Sondertag fehlt der bestätigte Tagesplan")).toHaveCount(0);
  await expect(page.getByText("Ort bestätigt: Flug über zwei Nächte")).toBeVisible();
  await shot(page, "itinerary-detail");

  // The confirmed location must not outlive the special day.
  await page.getByRole("link", { name: "Bearbeiten" }).click();
  await nights.nth(1).selectOption("employer");
  await expect(page.getByText("Tagesplan bestätigen")).toHaveCount(0);
  await page.getByRole("button", { name: "Änderungen speichern" }).click();
  await expect(page.getByRole("heading", { name: "Langstreckenflug" })).toBeVisible();
  await expect(page.getByText("Ort bestätigt")).toHaveCount(0);
});
