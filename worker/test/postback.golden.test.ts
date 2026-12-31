import { readFileSync } from "node:fs";
import { expect, it } from "vitest";
import { parsePostback } from "../src/postback";

// 期待値は Go 版の関数に作らせたもの。手で直さない。
interface Case {
  data: string;
  valid: boolean;
  isPlace: boolean;
  inputs: unknown;
}
const cases: Case[] = JSON.parse(readFileSync(new URL("./golden/postbacks.json", import.meta.url), "utf8"));

it("has every case", () => expect(cases.length).toBe(213));
it.each(cases)("reads $data", (c) => {
  const parsed = parsePostback(c.data);
  if (!c.valid) expect(parsed).toBeUndefined();
  else expect(parsed).toEqual({ inputs: c.inputs, isPlace: c.isPlace });
});
