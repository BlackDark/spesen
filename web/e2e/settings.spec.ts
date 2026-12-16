import { expect, test } from "@playwright/test";
import { login, loginAsNewUser, receiptPng, shot } from "./helpers";

const reader = `http://127.0.0.1:${Number(process.env.E2E_PORT ?? 18090) + 1}`;

test.afterEach(({ page }) => page.request.put(reader, { data: {} }));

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
  await expect(page.getByRole("button", { name: "Verbindung testen" })).toHaveCount(0);

  await page.goBack();
  await expect(page.getByLabel("Neues Passwort")).toBeVisible();

  await page.goto("/settings?linked=1");
  await expect(page.getByText("Anmeldung verknüpft.")).toBeVisible();
  await expect(page.getByLabel("Neues Passwort")).toBeVisible();
});

test("A38 an admin tests the connections", async ({ page }) => {
  await login(page);
  await page.goto("/settings?section=integrations");
  const tests = page.getByRole("button", { name: "Verbindung testen" });
  await expect(tests).toHaveCount(2);
  await tests.first().click();
  await expect(page.getByText(/Verbindung funktioniert \(\d+,\d\ss\)/)).toBeVisible();

  await page.request.put(reader, { data: { fail: true } });
  await tests.first().click();
  await expect(page.getByText("Verbindung fehlgeschlagen")).toBeVisible();
  await expect(page.getByText("api: status 400")).toBeVisible();
  await shot(page, "settings-integrations");
});

test("A39 the import log shows uploads, rejections and readings", async ({ page }) => {
  await loginAsNewUser(page, "import-log-user");
  await page.goto("/settings?section=imports");
  await expect(page.getByText("Noch keine Einträge.")).toBeVisible();

  const upload = (name: string, data: Buffer) =>
    page.request.post(`/api/receipts?filename=${name}`, {
      data,
      headers: { "Content-Type": "application/octet-stream" },
    });
  expect((await upload("kaputt.pdf", Buffer.from("no pdf"))).status()).toBe(422);
  expect((await upload("taxi.png", receiptPng(91))).ok()).toBeTruthy();
  await expect(async () => {
    await page.reload();
    await expect(page.getByText("Ausgelesen", { exact: true })).toBeVisible({ timeout: 1_000 });
  }).toPass({ timeout: 20_000 });
  await expect(page.getByText("Nur JPEG, PNG und PDF werden unterstützt.")).toBeVisible();
  await expect(page.getByText(/e2e-model, \d+,\d\ss/)).toBeVisible();
  await shot(page, "settings-imports");

  await page.getByRole("link", { name: "taxi.png" }).first().click();
  await expect(page.getByRole("dialog").getByRole("button", { name: "Lesbar – bestätigen" })).toBeVisible();
});
