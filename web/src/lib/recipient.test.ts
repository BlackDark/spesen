import { expect, test } from "vitest";
import { recipientFromName } from "./recipient";

test.each([
  ["Example Company GmbH", "Example Company", "employer"],
  ["EXAMPLE COMPANY, z. Hd. Max Muster", "Example Company", "employer"],
  ["Example Company", "Example Company GmbH & Co. KG", "employer"],
  ["Max Muster", "Example Company", "other"],
  ["Example Companyon", "Example Company", "other"],
  [undefined, "Example Company", undefined],
  ["Example Company", undefined, undefined],
])("recipient %s for employer %s", (name, employer, want) => {
  expect(recipientFromName(name, employer)).toBe(want);
});
