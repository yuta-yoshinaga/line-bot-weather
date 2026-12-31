import { expect, it } from "vitest";
import { formatFloat } from "../src/postback";
import { isAllowedReadingRemainder } from "../src/readingRemainder";
import {
  asksUmbrella,
  findDay,
  findPlacePair,
  findPlaceWithReadings,
  hasGroupWeatherIntent,
  resolveCalendarDays,
  weekIntent,
} from "../src/understanding";

const fill = (text: string, length: number) => text.repeat(Math.ceil(length / text.length)).slice(0, length);

// LINE の文は 5000 文字まで。Go の正規表現と違い、JS では作り方しだいで終わらなくなる
it.each([
  ["なら", "、", "x"],
  ["なら", "だって", "x"],
  ["なら", "傘は", "x"],
  ["なら", "明日", "x"],
  ["", "なら ", ""],
  ["", "みと", ""],
  ["東京", "1", ""],
  ["東京", "一", ""],
  ["東京1", " ", "x"],
  ["", "大分寒", ""],
  ["", "きょうと", ""],
  ["", "東京と", ""],
])("reads %s + %s repeated + %s in a short time", (before, repeated, after) => {
  const text = before + fill(repeated, 4990) + after;
  const start = performance.now();
  findPlaceWithReadings(text);
  findPlacePair(text);
  hasGroupWeatherIntent(text);
  resolveCalendarDays(text, new Date());
  weekIntent(text);
  findDay(text);
  asksUmbrella(text);
  expect(performance.now() - start).toBeLessThan(1500);
});

it.each([
  ["", true],
  ["の天気", true],
  ["、明日の傘はいる？".replace("？", "?"), true],
  ["は3日後だって", true],
  ["１０ 日先の予報", true],
  ["の天気x", false],
  ["いる", false],
  ["3日", false],
])("allows %s: %s", (text, allowed) => {
  expect(isAllowedReadingRemainder(text)).toBe(allowed);
});

it("does not treat names of object members as allowed words", () => {
  expect(findPlaceWithReadings("nara constructor")).toBeUndefined();
});

// 期待値は Go の strconv.FormatFloat(x, 'f', 2, 64)
it.each([
  [35.125, "35.12"],
  [35.375, "35.38"],
  [35.625, "35.62"],
  [-35.875, "-35.88"],
  [0.125, "0.12"],
  [35.135, "35.13"],
  [-0.001, "-0.00"],
  [180, "180.00"],
])("formats %d as Go does", (value, text) => {
  expect(formatFloat(value)).toBe(text);
});
