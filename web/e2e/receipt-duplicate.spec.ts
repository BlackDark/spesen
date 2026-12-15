import { expect, test } from "@playwright/test";
import { loginAsNewUser, receiptPng } from "./helpers";

/** A21: uploading the same file twice warns, but only within the owner's receipts. */
test("A21 duplicate receipt warning", async ({ page }) => {
  const file = { name: "doppelt.png", mimeType: "image/png", buffer: receiptPng(121) };
  const upload = async () => {
    await page.goto("/receipts");
    await page.locator('main input[type="file"]').first().setInputFiles(file);
    await expect(page.getByRole("dialog")).toBeVisible();
  };
  const warning = page.getByRole("dialog").getByText("Diese Datei wurde bereits hochgeladen.");
  const receipts = page.getByRole("tabpanel").getByRole("button");

  await loginAsNewUser(page, "user-duplicate");
  await upload();
  await expect(page.getByRole("dialog").getByRole("button", { name: "Lesbar – bestätigen" })).toBeVisible();
  await expect(warning).toHaveCount(0);
  await upload();
  await expect(warning).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(receipts.filter({ hasText: "Duplikat" })).toHaveCount(2);

  await loginAsNewUser(page, "user-no-duplicate");
  await upload();
  await expect(page.getByRole("dialog").getByRole("button", { name: "Lesbar – bestätigen" })).toBeVisible();
  await expect(warning).toHaveCount(0);
});
