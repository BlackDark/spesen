import { expect, test } from "@playwright/test";
import { loginAsNewUser, noHorizontalScroll, receiptPng } from "./helpers";

test("list pages filter by year and text search across desktop and mobile", async ({ page }) => {
  await loginAsNewUser(page, "filters-user");

  // Trips in 2025 and 2026.
  for (const data of [
    {
      purpose: "Messe Berlin",
      destination: "Berlin",
      start: "2025-11-04T08:00",
      startTz: "Europe/Berlin",
      end: "2025-11-04T18:00",
      endTz: "Europe/Berlin",
    },
    {
      purpose: "Kundentermin Hamburg",
      destination: "Hamburg",
      start: "2026-03-10T08:00",
      startTz: "Europe/Berlin",
      end: "2026-03-10T18:00",
      endTz: "Europe/Berlin",
    },
  ]) {
    expect((await page.request.post("/api/trips", { data })).ok()).toBeTruthy();
  }

  // Outlays in 2025 and 2026.
  for (const data of [
    {
      date: "2025-09-12",
      costType: "software_services",
      payer: "user",
      supplier: "AlphaCloud",
      description: "Lizenz 2025",
      currency: "EUR",
      grossMinor: 1500,
      vatUnknown: true,
    },
    {
      date: "2026-02-15",
      costType: "tools_equipment",
      payer: "user",
      supplier: "Baumarkt",
      description: "Kabeltrommel",
      currency: "EUR",
      grossMinor: 2900,
      vatUnknown: true,
    },
  ]) {
    expect((await page.request.post("/api/expenses", { data })).ok()).toBeTruthy();
  }

  // Claims in 2025 and 2026.
  for (const data of [
    { title: "Q4 2025", periodStart: "2025-10-01", periodEnd: "2025-12-31" },
    { title: "Q1 2026", periodStart: "2026-01-01", periodEnd: "2026-03-31" },
  ]) {
    expect((await page.request.post("/api/claims", { data })).ok()).toBeTruthy();
  }

  // Two receipts with distinct filenames.
  for (const [name, n] of [
    ["bahn-ticket.png", 201],
    ["hotel-rechnung.png", 202],
  ] as const) {
    const r = await page.request.post(`/api/receipts?filename=${name}`, {
      headers: { "content-type": "image/png" },
      data: receiptPng(n),
    });
    expect(r.ok()).toBeTruthy();
  }

  // Trips: year selector updates URL and filters list; text search narrows further; clear resets.
  await page.goto("/trips");
  await expect(page.getByText("Messe Berlin")).toBeVisible();
  await expect(page.getByText("Kundentermin Hamburg")).toBeVisible();

  await page.getByLabel("Nach Jahr filtern").selectOption("2025");
  await expect(page).toHaveURL(/\/trips\?year=2025$/);
  await expect(page.getByText("Messe Berlin")).toBeVisible();
  await expect(page.getByText("Kundentermin Hamburg")).toHaveCount(0);

  await page.getByPlaceholder("Reisen durchsuchen…").fill("hamburg");
  await expect(page.getByText("Keine passenden Einträge.")).toBeVisible();
  await page.getByRole("button", { name: "Filter zurücksetzen" }).click();
  await expect(page).toHaveURL(/\/trips$/);
  await expect(page.getByText("Messe Berlin")).toBeVisible();
  await expect(page.getByText("Kundentermin Hamburg")).toBeVisible();

  // Outlays: year + supplier search.
  await page.goto("/outlays");
  await page.getByLabel("Nach Jahr filtern").selectOption("2026");
  await expect(page.getByText("Kabeltrommel")).toBeVisible();
  await expect(page.getByText("Lizenz 2025")).toHaveCount(0);
  await page.getByPlaceholder("Auslagen durchsuchen…").fill("baumarkt");
  await expect(page.getByText("Kabeltrommel")).toBeVisible();

  // Claims: year + title search.
  await page.goto("/claims");
  await page.getByLabel("Nach Jahr filtern").selectOption("2025");
  await expect(page.getByText("Q4 2025")).toBeVisible();
  await expect(page.getByText("Q1 2026")).toHaveCount(0);

  // Receipts: search by filename & mobile 360px layout has no horizontal overflow.
  await page.setViewportSize({ width: 360, height: 800 });
  await page.goto("/receipts");
  await noHorizontalScroll(page);
  await page.getByPlaceholder("Belege durchsuchen…").fill("hotel");
  await expect(page.getByText("hotel-rechnung.png")).toBeVisible();
  await expect(page.getByText("bahn-ticket.png")).toHaveCount(0);
});
