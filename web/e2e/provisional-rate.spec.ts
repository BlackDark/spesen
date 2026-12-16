import { expect, test } from "@playwright/test";
import { loginAsNewUser, shot } from "./helpers";

test("A36 a foreign trip in 2027 warns about provisional rates", async ({ page }) => {
  await loginAsNewUser(page, "provisional-user");
  const created = await page.request.post("/api/trips", {
    data: {
      purpose: "Kundentermin Paris",
      start: "2027-01-12T08:00",
      startTz: "Europe/Berlin",
      end: "2027-01-13T18:00",
      endTz: "Europe/Berlin",
      stops: [{ arrival: "2027-01-12T12:00", tz: "Europe/Paris", country: "FR", business: true }],
      nights: [{ date: "2027-01-12", kind: "employer" }],
    },
  });
  expect(created.ok(), await created.text()).toBeTruthy();
  await page.goto(`/trips/${(await created.json()).trip.id}`);
  await expect(page.getByText(/Die Auslandssätze 2027 sind vorläufig berechnet/)).toHaveCount(1);
  await expect(page.getByText("88,00 €").first()).toBeVisible();
  await shot(page, "provisional-rate");
});
