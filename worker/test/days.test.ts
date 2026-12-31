import { describe, expect, it } from "vitest";
import { resolveCalendarDays } from "../src/calendarDays";
import { findDay, stripURLs } from "../src/days";
import { isSpace, newReplacer } from "../src/goStrings";
import { asksUmbrella, weekIntent } from "../src/intent";

describe("Go string compatibility", () => {
  it("scans once and uses the first matching replacer argument", () => {
    const replace = newReplacer("ab", "first", "a", "second", "first", "last");
    expect(replace("ab a first")).toBe("first second last");
    expect(newReplacer("a", "x", "x", "y")("a")).toBe("x");
  });
  it("matches unicode.IsSpace for NEL and ideographic space, but not BOM", () => {
    expect(isSpace("\u0085")).toBe(true);
    expect(isSpace("\u3000")).toBe(true);
    expect(isSpace("\ufeff")).toBe(false);
  });
});
describe("repeated reading calls", () => {
  it("keeps results stable", () => {
    const day = () => findDay("明後日の天気");
    const calendar = () => resolveCalendarDays("土曜日の天気", new Date("2026-12-31T12:00:00Z"));
    const week = () => weekIntent("週間天気");
    const umbrella = () => asksUmbrella("明日は傘いる？");
    const url = () => stripURLs("天気 https://example.com");
    expect([day(), calendar(), week(), umbrella(), url()]).toEqual([
      day(),
      calendar(),
      week(),
      umbrella(),
      url(),
    ]);
  });
});
