import { expect, test } from "@playwright/test";
import { loginAsNewUser, shot } from "./helpers";

test("A37 settings sections and integration status", async ({ page }) => {
  await loginAsNewUser(page, "settings-user");
  await page.goto("/settings");
  const sections = page.getByRole("navigation", { name: "Bereiche der Einstellungen" });
  await expect(page.getByLabel("Firmenname", { exact: true })).toBeVisible();
  await expect(page.getByLabel("Neues Passwort")).toHaveCount(0);

  await sections.getByRole("link", { name: "Sicherheit" }).click();
  await expect(page).toHaveURL(/section=security/);
  await expect(page.getByLabel("Neues Passwort")).toBeVisible();

  await sections.getByRole("link", { name: "Integrationen" }).click();
  await page.reload();
  await expect(page.getByText("Neue Belege werden zum Auslesen an e2e-model gesendet.")).toBeVisible();
  await expect(page.getByText("Für dein Konto wird kein Ordner importiert.")).toBeVisible();
  await shot(page, "settings-integrations");

  await page.goBack();
  await expect(page.getByLabel("Neues Passwort")).toBeVisible();

  await page.goto("/settings?linked=1");
  await expect(page.getByText("Anmeldung verknüpft.")).toBeVisible();
  await expect(page.getByLabel("Neues Passwort")).toBeVisible();
});
