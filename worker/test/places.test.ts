import { describe, expect, it } from "vitest";
import { encode, parseQuery } from "../src/goQuery";
import { findPlacePair } from "../src/placePair";
import { findPlaceWithReadings } from "../src/placeReadings";
import { findPlace } from "../src/placeSearch";
import { makeLocationPostback, makePlacePostback, parsePostback } from "../src/postback";

it.each([
  ["東京都の天気", "東京都"],
  ["大阪府堺市", "堺市"],
  ["石川町の天気", undefined],
  ["大分寒い", undefined],
  ["福岡さんぽ", "福岡県（福岡市）"],
])("findPlace(%s)", (text, name) => expect(findPlace(text)?.name).toBe(name));
it.each([
  ["おおさかしの天気", "大阪府（大阪市）"],
  ["おおさかふの天気", "大阪府（大阪市）"],
  ["とうきょうとは？", "東京都"],
  ["ならけんの天気", "奈良県（奈良市）"],
  ["ちばしの天気", "千葉県（千葉市）"],
  ["なら市、傘いる？", "奈良県（奈良市）"],
  ["かながわけん、よこはま", "横浜市"],
  ["Yokohama, Kanagawa", "横浜市"],
  ["weather in Osaka", "大阪府（大阪市）"],
  ["きょうとの天気", "京都府（京都市）"],
  ["ちば、傘いる？", "千葉県（千葉市）"],
  ["mie goreng", undefined],
  ["Tokyo umbrella", "東京都"],
  ["premier", undefined],
])("findPlaceWithReadings(%s)", (text, name) => expect(findPlaceWithReadings(text)?.name).toBe(name));
it.each([
  ["東京都、渋谷と横浜", ["渋谷区", "横浜市"]],
  ["大阪と東京", ["大阪府（大阪市）", "東京都"]],
  ["大阪、堺", undefined],
])("findPlacePair(%s)", (text, names) =>
  expect(findPlacePair(text)?.map((place) => place.name)).toEqual(names),
);

describe("Go query compatibility", () => {
  it.each([
    ["a=one&a=two", [["a", ["one", "two"]]]],
    ["x=a+b", [["x", ["a b"]]]],
    ["bad=%", undefined],
    ["a=1;b=2", undefined],
    ["x=%FF", [["x", ["�"]]]],
  ])("parses %s", (query, expected) => {
    const parsed = parseQuery(query);
    expect(parsed === undefined ? undefined : [...parsed]).toEqual(expected);
  });
  it("encodes keys by code order and escapes query punctuation", () => {
    expect(
      encode(
        new Map([
          ["z", ["a b!"]],
          ["A", ["'()*"]],
        ]),
      ),
    ).toBe("A=%27%28%29%2A&z=a+b%21");
    expect(
      encode(
        new Map([
          ["𐀀", ["x"]],
          ["", ["y"]],
        ]),
      ),
    ).toBe("%EE%80%80=y&%F0%90%80%80=x");
  });
});
it.each([
  ["v=1&lat=35&lon=139&day=week&umbrella=0", false, true],
  ["v=2&place=%E6%9D%B1%E4%BA%AC%E9%83%BD&day=1&umbrella=0", true, false],
  [
    "v=3&place=%E6%9D%B1%E4%BA%AC%E9%83%BD&place=%E5%A4%A7%E9%98%AA%E5%BA%9C%EF%BC%88%E5%A4%A7%E9%98%AA%E5%B8%82%EF%BC%89&day=2&umbrella=1",
    true,
    false,
  ],
])("parses postback %s", (data, isPlace, week) => {
  const parsed = parsePostback(data);
  expect(parsed?.isPlace).toBe(isPlace);
  expect(parsed?.inputs[0]?.week).toBe(week);
});
it("preserves postback formats and rejects malformed coordinates", () => {
  expect(makeLocationPostback("+35", ".5", 1, false)).toBe("day=1&lat=35.00&lon=0.50&umbrella=0&v=1");
  expect(makePlacePostback("東京都", 0, false)).toBe(
    "day=0&place=%E6%9D%B1%E4%BA%AC%E9%83%BD&umbrella=0&v=2",
  );
  expect(parsePostback("v=1&lat=NaN&lon=1&day=0&umbrella=0")).toBeUndefined();
  expect(parsePostback("v=1&lat=0x1p-2&lon=1&day=0&umbrella=0")?.inputs[0]?.lat).toBe("0.25");
  expect(parsePostback("v=1&lat=1_0&lon=1&day=0&umbrella=0")?.inputs[0]?.lat).toBe("10.00");
  expect(parsePostback("v=1&lat=Inf&lon=1&day=0&umbrella=0")).toBeUndefined();
});
