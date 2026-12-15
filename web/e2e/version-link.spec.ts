import { expect, test } from "@playwright/test";
import { login } from "./helpers";

test("sidebar shows version link to GitHub", async ({ page }) => {
  await login(page);
  await page.goto("/");
  const link = page.locator("aside a[target='_blank']");
  await expect(link).toBeVisible();
  await expect(link).toHaveAttribute(
    "href",
    /^https:\/\/github\.com\/BlackDark\/spesen(\/releases\/tag\/v.+)?$/,
  );
  await expect(link).toHaveAttribute("rel", /noopener/);
});
