import { expect, test } from "@playwright/test";
import { loginWithEmployer, shot } from "./helpers";

/** A21: every page of a PDF receipt is visible before the user confirms it. */
test("A21 multipage PDF preview", async ({ page }) => {
  await loginWithEmployer(page);
  await page.setContent(
    ["Seite eins", "Seite zwei", "Seite drei"].map((t) => `<h1 style="break-after:page">${t}</h1>`).join(""),
  );
  const pdf = await page.pdf({ format: "A5" });
  await page.goto("/receipts");
  await page
    .locator('main input[type="file"]')
    .first()
    .setInputFiles({ name: "rechnung.pdf", mimeType: "application/pdf", buffer: pdf });
  const dialog = page.getByRole("dialog");
  const pages = dialog.getByAltText(/^Belegvorschau, Seite \d von \d$/);
  await expect(pages.first()).toBeVisible();
  const count = await pages.count();
  expect(count).toBeGreaterThanOrEqual(3);
  for (const img of await pages.all()) {
    await img.scrollIntoViewIfNeeded();
    await expect.poll(() => img.evaluate((el: HTMLImageElement) => el.naturalWidth)).toBeGreaterThan(0);
  }
  await shot(page, "receipt-pages");
  await dialog.getByRole("button", { name: "Lesbar – bestätigen" }).click();
  await expect(page.getByText(/Beleg B-\d{4}-\d{4} bestätigt/)).toBeVisible();
});
