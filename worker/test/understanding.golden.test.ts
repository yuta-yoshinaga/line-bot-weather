import { readFileSync } from "node:fs";
import { expect, it } from "vitest";
import {
  asksUmbrella,
  findDay,
  findPlacePair,
  findPlaceWithReadings,
  hasGroupWeatherIntent,
  resolveCalendarDays,
  stripURLs,
  weekIntent,
} from "../src/understanding";

// 期待値は Go 版の関数に作らせたもの。手で直さない。
interface Case {
  text: string;
  place: string[] | null;
  pair: string[] | null;
  umbrella: boolean;
  group: boolean;
  week: [boolean, boolean, string];
  day: [number, boolean];
  resolved: string[];
}
const golden: { clocks: string[]; cases: Case[] } = JSON.parse(
  readFileSync(new URL("./golden/understanding.json", import.meta.url), "utf8"),
);

function compare(actual: (c: Case) => unknown, expected: (c: Case) => unknown) {
  expect(golden.cases.length).toBe(2966);
  const wrong = golden.cases
    .map((c) => ({ text: c.text, actual: actual(c), expected: expected(c) }))
    .filter((r) => JSON.stringify(r.actual) !== JSON.stringify(r.expected));
  expect({ count: wrong.length, first: wrong.slice(0, 15) }).toEqual({ count: 0, first: [] });
}

it("finds the same place", () => {
  compare(
    (c) => {
      const place = findPlaceWithReadings(stripURLs(c.text));
      return place ? [place.word, place.name, place.lat, place.lon] : null;
    },
    (c) => c.place,
  );
});
it("finds the same two places", () => {
  compare(
    (c) => findPlacePair(stripURLs(c.text))?.map((place) => place.name) ?? null,
    (c) => c.pair,
  );
});
it("reads the same day", () => {
  compare(
    (c) => {
      const { day, supported } = findDay(c.text);
      return [day, supported];
    },
    (c) => c.day,
  );
});
it("reads the same five-day intent", () => {
  compare(
    (c) => {
      const { found, direct, without } = weekIntent(c.text);
      return [found, direct, without];
    },
    (c) => c.week,
  );
});
it("reads the same umbrella question", () => {
  compare(
    (c) => asksUmbrella(c.text),
    (c) => c.umbrella,
  );
});
it("reads the same group intent", () => {
  compare(
    (c) => hasGroupWeatherIntent(c.text),
    (c) => c.group,
  );
});
it("resolves the same calendar days", () => {
  compare(
    (c) => golden.clocks.map((clock) => resolveCalendarDays(c.text, new Date(clock))),
    (c) => c.resolved,
  );
});
