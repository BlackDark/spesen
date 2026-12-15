import { expect, test } from "@playwright/test";
import { loginAsNewUser, receiptPng, shot } from "./helpers";

/** A26 and A30: an outlay is claimed without a trip, with the whole interface in English. */
test("F03 standalone outlay in English", async ({ page }) => {
  await loginAsNewUser(page, "user-f03");
  await page.goto("/settings");
  const language = page.getByLabel("Sprache", { exact: true });
  await language.selectOption("en");
  await page
    .locator("form")
    .filter({ has: page.locator("#locale") })
    .getByRole("button", { name: "Speichern" })
    .click();
  await expect(page.getByRole("heading", { name: "Settings", exact: true })).toBeVisible();

  await page.goto("/outlays");
  await page.getByRole("button", { name: "Outlay", exact: true }).first().click();
  const dialog = page.getByRole("dialog");
  await dialog
    .locator('input[type="file"]')
    .first()
    .setInputFiles({ name: "f03.png", mimeType: "image/png", buffer: receiptPng(111) });
  await dialog.getByLabel("Cost type", { exact: true }).selectOption({ label: "Tools / equipment" });
  await dialog.getByLabel("Date", { exact: true }).fill("2026-06-02");
  await dialog.getByLabel("Purpose", { exact: true }).fill("Cordless drill");

  // A rejected amount keeps the entered data.
  await dialog.getByLabel("Gross amount", { exact: true }).fill("80.001");
  await dialog.getByRole("button", { name: "Save", exact: true }).click();
  await expect(dialog.getByText("Please enter a valid amount.")).toBeVisible();
  await expect(dialog.getByLabel("Purpose", { exact: true })).toHaveValue("Cordless drill");
  await dialog.getByLabel("Gross amount", { exact: true }).fill("80.00");
  await dialog.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.getByText("Cordless drill")).toBeVisible();
  await expect(page.getByText("€80.00").first()).toBeVisible();
  await expect(page.getByText("02/06/2026")).toBeVisible();

  await page.goto("/claims");
  await page.getByRole("button", { name: "Claim", exact: true }).first().click();
  const claim = page.getByRole("dialog");
  await claim.getByLabel("From", { exact: true }).fill("2026-04-01");
  await claim.getByLabel("To", { exact: true }).fill("2026-06-30");
  await claim.getByRole("button", { name: "Create claim" }).click();

  // The unconfirmed receipt blocks the claim until it is confirmed.
  await expect(page.getByText("Linked receipt is not confirmed yet.").first()).toBeVisible();
  await expect(page.getByRole("button", { name: "Submit", exact: true })).toBeDisabled();
  const claimUrl = page.url();
  await page.goto("/receipts");
  await page.getByRole("tabpanel").getByRole("button").first().click();
  await page.getByRole("dialog").getByRole("button", { name: "Legible – confirm" }).click();
  await expect(page.getByText(/Receipt B-\d{4}-\d{4} confirmed\./)).toBeVisible();

  await page.goto(claimUrl);
  await expect(page.getByText("Ready to submit")).toBeVisible();
  await shot(page, "f03-claim-en");
  await page.getByRole("button", { name: "Submit", exact: true }).click();
  await expect(page.getByText(/Claim A-\d{4}-\d{3} submitted\./)).toBeVisible();
  await expect(page.getByText("€80.00").first()).toBeVisible();
  await expect(page.getByRole("link", { name: "Download PDF" })).toBeVisible();
});
