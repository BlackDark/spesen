import { expect, test } from "@playwright/test";
import { loginAsNewUser, receiptPng } from "./helpers";

test("an outlay saved during a slow upload keeps its receipt", async ({ page }) => {
  await loginAsNewUser(page, "user-slow-upload");
  let finishUpload = () => {};
  const held = new Promise<void>((resolve) => {
    finishUpload = resolve;
  });
  await page.route("**/api/receipts?filename=*", async (route) => {
    await held;
    await route.continue();
  });
  await page.goto("/outlays?new=true");
  const dialog = page.getByRole("dialog");
  await dialog.getByLabel("Zweck", { exact: true }).fill("Bohrer");
  await dialog.getByLabel("Betrag brutto", { exact: true }).fill("20,00");
  await dialog
    .locator('input[type="file"]')
    .first()
    .setInputFiles({ name: "langsam.png", mimeType: "image/png", buffer: receiptPng(141) });
  const save = dialog.getByRole("button", { name: "Speichern", exact: true });
  await expect(save).toBeDisabled();
  finishUpload();
  await save.click();
  await expect(page.getByRole("button", { name: /Bohrer/ })).toContainText("unbestätigt");
});
