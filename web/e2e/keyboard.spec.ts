import { expect, type Locator, type Page, test } from "@playwright/test";
import { loginAsNewUser } from "./helpers";

/** Presses Tab until the target has focus, as a keyboard user would. */
async function tabTo(page: Page, target: Locator, maxSteps = 40) {
  for (let i = 0; i < maxSteps; i++) {
    if (await target.evaluate((el) => el === document.activeElement)) return;
    await page.keyboard.press("Tab");
  }
  await expect(target).toBeFocused();
}

/** A26: an outlay is recorded with the keyboard alone. */
test("A26 keyboard navigation", async ({ page }) => {
  await loginAsNewUser(page, "user-keyboard");
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();

  const skip = page.getByRole("link", { name: "Zum Inhalt springen" });
  await page.keyboard.press("Tab");
  await expect(skip).toBeFocused();
  await expect(skip).toBeInViewport();

  const nav = page.getByRole("navigation", { name: "Hauptnavigation" });
  await tabTo(page, nav.getByRole("link", { name: "Auslagen" }));
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(/\/outlays/);

  // The skip link passes the navigation.
  await page.reload();
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  await page.keyboard.press("Tab");
  await expect(skip).toBeFocused();
  await page.keyboard.press("Enter");
  await page.keyboard.press("Tab");
  const add = page.getByRole("button", { name: "Auslage", exact: true }).first();
  await expect(add).toBeFocused();
  await page.keyboard.press("Enter");

  // Focus stays in the dialog; Escape closes it and returns focus.
  const dialog = page.getByRole("dialog");
  const amount = dialog.getByLabel("Betrag brutto", { exact: true });
  await expect(amount).toBeFocused();
  for (let i = 0; i < 25; i++) {
    await page.keyboard.press("Tab");
    // At the edge of the dialog the focus wraps around asynchronously.
    await expect.poll(() => dialog.evaluate((el) => el.contains(document.activeElement))).toBe(true);
  }
  await page.keyboard.press("Escape");
  await expect(dialog).toHaveCount(0);
  await expect(add).toBeFocused();

  await page.keyboard.press("Enter");
  await expect(amount).toBeFocused();
  await page.keyboard.type("12,50");
  await tabTo(page, dialog.getByLabel("Zweck", { exact: true }));
  await page.keyboard.type("Tastatur");
  await page.keyboard.press("Enter");
  await expect(dialog).toHaveCount(0);
  await expect(page.getByText("Tastatur")).toBeVisible();
  await expect(page.getByText("12,50 €")).toBeVisible();
});
