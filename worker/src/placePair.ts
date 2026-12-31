import { indexPlace, otherPlaces } from "./placeSearch";
import type { Place } from "./places";
import { cities, prefectures } from "./places";

const placeConnector = /^(?:の天気)?(?:[\t\n\f\r 　]*[とや、・,，&＆][\t\n\f\r 　]*|[\t\n\f\r 　]+)$/u;
export function findPlacePair(text: string): Place[] | undefined {
  text = otherPlaces(text);
  let [first, , end, found] = nextPlace(text, 0);
  while (found) {
    const [second, start, secondEnd, ok] = nextPlace(text, end);
    if (!ok) return undefined;
    const sameArea = first.name === second.name || first.pref === second.word || second.pref === first.word;
    if (!sameArea && placeConnector.test(text.slice(end, start))) return [first, second];
    first = second;
    end = secondEnd;
    found = true;
  }
  return undefined;
}
function nextPlace(text: string, from: number): [Place, number, number, boolean] {
  const rest = text.slice(from);
  let found: Place | undefined;
  let start = -1;
  let length = 0;
  for (const table of [prefectures, cities])
    for (const candidate of table) {
      const [at, size] = indexPlace(rest, candidate);
      if (at >= 0 && (start < 0 || at < start || (at === start && size > length))) {
        found = candidate;
        start = at;
        length = size;
      }
    }
  if (found === undefined) return [{ word: "", pref: "", name: "", lat: "", lon: "" }, 0, 0, false];
  let end = start + length;
  if (found.pref === "") {
    end = skipSuffix(rest, end, "都", "府", "県");
    const cityAt = end + rest.slice(end).length - trimLeftSpaces(rest.slice(end)).length;
    for (const city of cities)
      if (city.pref === found.word && indexPlace(rest.slice(cityAt), city)[0] === 0) {
        found = city;
        end = cityAt + indexPlace(rest.slice(cityAt), city)[1];
        break;
      }
  }
  return [found, from + start, from + skipSuffix(rest, end, "市", "区", "町"), true];
}
function trimLeftSpaces(text: string): string {
  return text.replace(/^[ 　]+/u, "");
}
function skipSuffix(text: string, at: number, ...suffixes: string[]): number {
  for (const suffix of suffixes) if (text.startsWith(suffix, at)) return at + suffix.length;
  return at;
}
