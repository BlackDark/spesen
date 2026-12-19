import { expect, type Page, test } from "@playwright/test";
import { loginAsNewUser, receiptPng, shot } from "./helpers";

const MISSING = "Kein Beleg verknüpft (ggf. Eigenbeleg erstellen).";
const tooltip = (page: Page) => page.locator('[data-slot="tooltip-content"]');

async function post(page: Page, path: string, data: object) {
  const res = await page.request.post(path, { data });
  expect(res.ok(), await res.text()).toBeTruthy();
  return res.json();
}

const taxi = (tripId?: number) => ({
  tripId,
  date: "2026-05-04",
  costType: tripId ? "transport" : "tools_equipment",
  payer: "user",
  supplier: tripId ? "Taxi Nord" : "Werkzeug GmbH",
  currency: "EUR",
  grossMinor: 2500,
  vatUnknown: true,
});

test("badges explain warnings on hover and the opened item shows the reason", async ({ page }) => {
  await loginAsNewUser(page, "user-issue-hints");
  const { trip } = await post(page, "/api/trips", {
    purpose: "Messe Kiel",
    start: "2026-05-04T08:00",
    startTz: "Europe/Berlin",
    end: "2026-05-04T18:00",
    endTz: "Europe/Berlin",
  });
  await post(page, "/api/expenses", taxi(trip.id));
  await post(page, "/api/expenses", taxi());

  await page.goto("/trips");
  await page.getByText("1 Warnungen").hover();
  await expect(tooltip(page)).toContainText(MISSING);
  await shot(page, "issue-hints-trips");

  await page.getByText("Messe Kiel").click();
  await expect(page.getByText(`Taxi Nord: ${MISSING}`)).toBeVisible();
  await page.getByText("Beleg fehlt").hover();
  await expect(tooltip(page)).toContainText(MISSING);
  await shot(page, "issue-hints-trip");
  await page.getByRole("button", { name: /Taxi Nord/ }).click();
  await expect(page.getByRole("dialog").getByText(MISSING)).toBeInViewport();
  await shot(page, "issue-hints-expense");

  await page.goto("/outlays");
  await page.getByText("1 Warnungen").hover();
  await expect(tooltip(page)).toContainText(MISSING);
  await page.getByRole("button", { name: /Werkzeug GmbH/ }).click();
  await expect(page.getByRole("dialog").getByText(MISSING)).toBeInViewport();

  const claim = await post(page, "/api/claims", {
    title: "Mai",
    periodStart: "2026-05-01",
    periodEnd: "2026-05-31",
  });
  await page.goto(`/claims/${claim.id}`);
  const warnings = page.getByRole("status").filter({ hasText: "Bitte prüfen" });
  await expect(warnings.getByRole("listitem").filter({ hasText: "Messe Kiel · Taxi Nord" })).toContainText(
    MISSING,
  );
  await expect(warnings.getByRole("link", { name: "Werkzeug GmbH" })).toBeVisible();
  await shot(page, "issue-hints-claim");

  // Locked outlays cannot be opened, so their badges must still react to hover.
  await page.getByRole("checkbox").check();
  await page.getByRole("button", { name: "Einreichen", exact: true }).click();
  await expect(page.getByText(/Abrechnung A-\d{4}-\d{3} eingereicht/)).toBeVisible();
  await page.goto("/outlays");
  await page.getByText(/A-\d{4}-\d{3} · Eingereicht/).hover();
  await expect(tooltip(page)).toContainText("Zum Ändern die Abrechnung mit Begründung entsperren.");
});

test("receipt badges explain what is left to do", async ({ page }) => {
  await loginAsNewUser(page, "user-receipt-hints");
  await page.goto("/receipts");
  await page
    .locator('main input[type="file"]')
    .first()
    .setInputFiles({ name: "hinweis.png", mimeType: "image/png", buffer: receiptPng(131) });
  await expect(page.getByRole("dialog")).toBeVisible();
  await page.keyboard.press("Escape");
  await page.getByText("prüfen", { exact: true }).hover();
  await expect(tooltip(page)).toContainText("Öffne den Beleg und bestätige");
  await page.getByText("nicht zugeordnet", { exact: true }).hover();
  await expect(tooltip(page).filter({ hasText: "Ordne den Beleg beim Erfassen" })).toBeVisible();
});
