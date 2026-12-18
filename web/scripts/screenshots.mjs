#!/usr/bin/env node
// Generates dark-theme desktop and mobile README screenshots into docs/assets/.
import { execFileSync, spawn } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, statSync } from "node:fs";
import { createRequire } from "node:module";
import { createServer } from "node:net";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const root = resolve(here, "../..");
const require = createRequire(resolve(here, "../package.json"));
const { chromium } = require("@playwright/test");

function freePort() {
  return new Promise((res, rej) => {
    const s = createServer();
    s.listen(0, "127.0.0.1", () => {
      const { port } = s.address();
      s.close(() => res(port));
    });
    s.on("error", rej);
  });
}

async function waitHealthy(url) {
  for (let i = 0; i < 60; i++) {
    try {
      const r = await fetch(`${url}/healthz`);
      if (r.ok) return;
    } catch {}
    await new Promise((r) => setTimeout(r, 250));
  }
  throw new Error(`server did not become healthy at ${url}`);
}

const dataDir = mkdtempSync(join(tmpdir(), "spesen-shots-"));
const outDir = join(root, "docs/assets");
mkdirSync(outDir, { recursive: true });

const port = await freePort();
const baseURL = `http://127.0.0.1:${port}`;
const bin = process.env.SPESEN_BIN || join(root, "bin/spesen");
const server = spawn(bin, [], {
  env: {
    ...process.env,
    SPESEN_DATA_DIR: dataDir,
    SPESEN_LISTEN: `127.0.0.1:${port}`,
    SPESEN_BASE_URL: baseURL,
    SPESEN_SETUP_TOKEN: "shots-setup-token",
  },
  stdio: "inherit",
});

try {
  await waitHealthy(baseURL);
  const browser = await chromium.launch({
    executablePath: process.env.PW_CHROMIUM_PATH || undefined,
  });

  try {
    const context = await browser.newContext({
      viewport: { width: 1440, height: 900 },
      locale: "en-US",
      timezoneId: "Europe/Berlin",
      colorScheme: "dark",
    });
    const page = await context.newPage();

    // Setup user & employer via API.
    const setupRes = await page.request.post(`${baseURL}/api/setup`, {
      data: {
        token: "shots-setup-token",
        username: "alex",
        name: "Alex Example",
        password: "correct horse battery",
      },
    });
    if (!setupRes.ok()) throw new Error(`setup failed: ${setupRes.status()}`);
    await page.request.put(`${baseURL}/api/employer`, {
      data: { name: "Example GmbH", address: "Musterstraße 1\n10115 Berlin" },
    });

    // Seed a realistic domestic business trip with hotel lodging and meals.
    const tripRes = await page.request.post(`${baseURL}/api/trips`, {
      data: {
        purpose: "Client Workshop Hamburg",
        destination: "Hamburg",
        start: "2026-04-13T08:00",
        startTz: "Europe/Berlin",
        end: "2026-04-15T18:00",
        endTz: "Europe/Berlin",
        nights: [
          { date: "2026-04-13", kind: "private_actual" },
          { date: "2026-04-14", kind: "private_actual" },
        ],
      },
    });
    if (!tripRes.ok()) throw new Error(`createTrip failed: ${tripRes.status()} ${await tripRes.text()}`);
    const trip = await tripRes.json();
    const tripID = trip.trip?.id ?? trip.id;

    const expRes = await page.request.post(`${baseURL}/api/expenses`, {
      data: {
        tripId: tripID,
        costType: "lodging",
        date: "2026-04-15",
        grossMinor: 17800,
        currency: "EUR",
        supplier: "Hotel Hafen Hamburg",
        payer: "user",
        includesBreakfast: true,
        nights: ["2026-04-13", "2026-04-14"],
      },
    });
    if (!expRes.ok()) throw new Error(`createExpense failed: ${expRes.status()} ${await expRes.text()}`);

    const trainRes = await page.request.post(`${baseURL}/api/expenses`, {
      data: {
        tripId: tripID,
        costType: "transport",
        date: "2026-04-13",
        grossMinor: 8990,
        currency: "EUR",
        supplier: "Deutsche Bahn ICE",
        payer: "user",
      },
    });
    if (!trainRes.ok())
      throw new Error(`createExpense train failed: ${trainRes.status()} ${await trainRes.text()}`);

    const tripURL = `${baseURL}/trips/${tripID}`;
    await page.goto(tripURL, { waitUntil: "networkidle" });
    await page.waitForTimeout(400);
    const heroPng = join(dataDir, "hero.png");
    await page.screenshot({ path: heroPng, fullPage: false });

    const mobileCtx = await browser.newContext({
      viewport: { width: 390, height: 844 },
      deviceScaleFactor: 2,
      locale: "en-US",
      timezoneId: "Europe/Berlin",
      colorScheme: "dark",
      storageState: await context.storageState(),
    });
    const mobilePage = await mobileCtx.newPage();
    await mobilePage.goto(tripURL, { waitUntil: "networkidle" });
    await mobilePage.waitForTimeout(400);
    const mobilePng = join(dataDir, "mobile.png");
    await mobilePage.screenshot({ path: mobilePng, fullPage: false });

    const heroWebp = join(outDir, "hero.webp");
    const mobileWebp = join(outDir, "mobile.webp");
    execFileSync("cwebp", ["-quiet", "-q", "80", heroPng, "-o", heroWebp]);
    execFileSync("cwebp", ["-quiet", "-q", "80", mobilePng, "-o", mobileWebp]);

    console.log(
      `Wrote hero.webp (${(statSync(heroWebp).size / 1024).toFixed(1)} KB) and mobile.webp (${(statSync(mobileWebp).size / 1024).toFixed(1)} KB)`,
    );
  } finally {
    await browser.close();
  }
} finally {
  server.kill("SIGTERM");
  rmSync(dataDir, { recursive: true, force: true });
}
