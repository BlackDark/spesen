import { expect, test } from "@playwright/test";
import { loginAsNewUser, noHorizontalScroll, receiptPng } from "./helpers";

test("list pages split open and paid items with URL-persisted tabs", async ({ page }) => {
  await loginAsNewUser(page, "tabs-user");

  // Create one trip, one outlay, one advance, and three receipts (inbox, unassigned, assigned).
  const upload = async (name: string, n: number) => {
    const res = await page.request.post(`/api/receipts?filename=${name}`, {
      headers: { "content-type": "image/png" },
      data: receiptPng(n),
    });
    expect(res.ok()).toBeTruthy();
    return (await res.json()) as { id: number };
  };

  const inboxReceipt = await upload("inbox.png", 101);
  const unassignedReceipt = await upload("unassigned.png", 102);
  const assignedReceipt = await upload("assigned.png", 103);
  expect((await page.request.post(`/api/receipts/${unassignedReceipt.id}/confirm`)).ok()).toBeTruthy();
  expect((await page.request.post(`/api/receipts/${assignedReceipt.id}/confirm`)).ok()).toBeTruthy();

  const tripRes = await page.request.post("/api/trips", {
    data: {
      purpose: "Bezahlte Reise",
      start: "2026-04-06T08:00",
      startTz: "Europe/Berlin",
      end: "2026-04-06T18:00",
      endTz: "Europe/Berlin",
    },
  });
  expect(tripRes.ok()).toBeTruthy();
  const { trip } = (await tripRes.json()) as { trip: { id: number } };

  const outlayRes = await page.request.post("/api/expenses", {
    data: {
      date: "2026-04-07",
      costType: "software_services",
      payer: "user",
      supplier: "CloudTool",
      description: "Abo April",
      currency: "EUR",
      grossMinor: 1900,
      vatUnknown: true,
      receiptIds: [assignedReceipt.id],
    },
  });
  expect(outlayRes.ok()).toBeTruthy();

  const advRes = await page.request.post("/api/advances", {
    data: { date: "2026-04-01", amount: 500, note: "Vorschuss April" },
  });
  expect(advRes.ok()).toBeTruthy();

  // Creating a claim auto-includes unclaimed trips, outlays and advances in its period.
  const claimRes = await page.request.post("/api/claims", {
    data: { title: "April 2026", periodStart: "2026-04-01", periodEnd: "2026-04-30" },
  });
  expect(claimRes.ok()).toBeTruthy();
  const claim = (await claimRes.json()) as { id: number };

  const pv = (await (await page.request.get(`/api/claims/${claim.id}`)).json()) as {
    revision: string;
  };
  const sub = await page.request.post(`/api/claims/${claim.id}/submit`, {
    data: { revision: pv.revision, acknowledgeWarnings: true },
  });
  expect(sub.ok()).toBeTruthy();

  // Submitted (unpaid) items stay in Open.
  await page.goto("/trips");
  await expect(page.getByRole("tab", { name: /Offen/ })).toHaveAttribute("aria-selected", "true");
  await expect(page.getByText("Bezahlte Reise")).toBeVisible();

  // Mark claim paid -> items move from Open to Paid.
  const paid = await page.request.post(`/api/claims/${claim.id}/paid`, {
    data: { date: "2026-05-02" },
  });
  expect(paid.ok()).toBeTruthy();

  // Trips: Open is empty with shortcut to Paid; Back from detail returns to ?tab=paid.
  await page.goto("/trips");
  await expect(page.getByText("Keine offenen Reisen")).toBeVisible();
  await page.getByRole("button", { name: "Bezahlte anzeigen (1)" }).click();
  await expect(page).toHaveURL(/\/trips\?tab=paid$/);
  await expect(page.getByText("Bezahlte Reise")).toBeVisible();
  await page.getByRole("link", { name: /Bezahlte Reise/ }).click();
  await expect(page).toHaveURL(`/trips/${trip.id}`);
  await page.goBack();
  await expect(page).toHaveURL(/\/trips\?tab=paid$/);
  await expect(page.getByText("Bezahlte Reise")).toBeVisible();

  // Outlays: Open is empty, Paid shows the paid outlay.
  await page.goto("/outlays");
  await expect(page.getByText("Keine offenen Auslagen")).toBeVisible();
  await page.getByRole("button", { name: "Bezahlte anzeigen (1)" }).click();
  await expect(page).toHaveURL(/\/outlays\?tab=paid$/);
  await expect(page.getByText("Abo April")).toBeVisible();

  // Claims & Advances: Open is empty, Paid shows both claim and advance.
  await page.goto("/claims");
  await expect(page.getByText("Keine offenen Abrechnungen")).toBeVisible();
  await expect(page.getByText("Vorschuss April")).toHaveCount(0);
  await page.getByRole("button", { name: "Bezahlte anzeigen (1)" }).click();
  await expect(page).toHaveURL(/\/claims\?tab=paid$/);
  await expect(page.getByText("April 2026")).toBeVisible();
  await expect(page.getByText("Vorschuss April")).toBeVisible();

  // Receipts: 4 mutually exclusive tabs, no horizontal page overflow at 360px.
  await page.setViewportSize({ width: 360, height: 800 });
  await page.goto("/receipts");
  await noHorizontalScroll(page);
  await expect(page.getByRole("tab", { name: /Eingang/ })).toHaveAttribute("aria-selected", "true");
  await expect(page.getByText("inbox.png")).toBeVisible();

  await page.getByRole("tab", { name: /Nicht zugeordnet/ }).click();
  await expect(page).toHaveURL(/\/receipts\?tab=unassigned$/);
  await expect(page.getByRole("tabpanel").getByRole("button")).toHaveCount(1);

  await page.getByRole("tab", { name: /^Zugeordnet/ }).click();
  await expect(page).toHaveURL(/\/receipts\?tab=assigned$/);
  await expect(page.getByRole("tabpanel").getByRole("button")).toHaveCount(1);
  expect(inboxReceipt.id).toBeGreaterThan(0);
});
