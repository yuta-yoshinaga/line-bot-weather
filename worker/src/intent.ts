import { normalizeDayEnglish, removeNonDatePhrases, stripURLs } from "./days";
import { trimLeft, trimRight } from "./goStrings";

const umbrellaReadingPattern = /かさ(?:は|が)?(?:いる|要る|いります|必要|ひつよう)/u;
const umbrellaEnglishPattern = /\b(?:umbrella|kasa)\b/u;
const weeklyEnglishPattern = /\bweekly[\t\n\f\r ]+(?:weather|forecast)\b/u;
export const weekRangePattern = /(?:[1１一][ \u3000]*)?週間/u;
const weekRangeAllPattern = /(?:[1１一][ \u3000]*)?週間/gu;
export const fiveDayRangePattern = /(?:5|５|五)[ \u3000]*日間/u;
const fiveDayRangeAllPattern = /(?:5|５|五)[ \u3000]*日間/gu;
const weekPreviousDigits = "0123456789０１２３４５６７８９一二三四五六七八九十数何第先今来毎";
const fiveDayPreviousDigits = "0123456789０１２３４５６７８９一二三四五六七八九十";

export function weekIntent(message: string): { found: boolean; direct: boolean; without: string } {
  const text = normalizeDayEnglish(stripURLs(message));
  const weekly = weeklyEnglishPattern.exec(text);
  if (weekly !== null)
    return {
      found: true,
      direct: true,
      without: text.slice(0, weekly.index) + text.slice(weekly.index + weekly[0].length),
    };
  for (const [allPattern, isWeekRange] of [
    [weekRangeAllPattern, true],
    [fiveDayRangeAllPattern, false],
  ] as const) {
    for (const loc of text.matchAll(allPattern)) {
      const start = loc.index ?? 0;
      const end = start + loc[0].length;
      const before = trimRight(text.slice(0, start), " \u3000");
      const after = trimLeft(text.slice(end), " \u3000");
      const prev = lastRune(before);
      if (isWeekRange) {
        if (prev !== "" && weekPreviousDigits.includes(prev)) continue;
      } else if (prev !== "" && fiveDayPreviousDigits.includes(prev)) continue;
      if (after.startsWith("後") || after.startsWith("前")) continue;
      let weather = trimLeft(after, "の");
      weather = trimLeft(weather, " \u3000");
      const direct = weather.startsWith("天気") || weather.startsWith("予報");
      return { found: true, direct, without: text.slice(0, start) + text.slice(end) };
    }
  }
  return { found: false, direct: false, without: message };
}

export function asksUmbrella(message: string): boolean {
  const text = removeNonDatePhrases(message);
  return (
    text.includes("傘") ||
    umbrellaReadingPattern.test(text) ||
    umbrellaEnglishPattern.test(normalizeDayEnglish(text))
  );
}

export function lastRune(text: string): string {
  const runes = Array.from(text);
  return runes[runes.length - 1] ?? "";
}
