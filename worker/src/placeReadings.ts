import { normalizeDayEnglish, normalizeKyotoDay, sharedDayWordsPattern, stripURLs } from "./days";
import { isHan, isSpace, trimSpace } from "./goStrings";
import { findPlace, searchPlaces } from "./placeSearch";
import type { Place } from "./places";
import { placeReadings } from "./places";
import { isAllowedReadingRemainder } from "./readingRemainder";

const placeReadingAliases: Record<string, string[]> = {
  北海道: ["hokkaidou"],
  群馬: ["gumma"],
  東京: ["toukyou"],
  京都: ["kyouto"],
  大阪: ["oosaka", "ohsaka"],
  兵庫: ["hyougo"],
  高知: ["kouchi"],
  大分: ["ooita"],
  神戸: ["koube"],
  東大阪: ["higashi osaka", "higashi-osaka"],
  東広島: ["higashi hiroshima", "higashi-hiroshima"],
};
const ambiguousKanaReadings: Record<string, boolean> = {
  あきた: true,
  さが: true,
  しが: true,
  みえ: true,
  ちば: true,
  ぎふ: true,
  おおいた: true,
  さかい: true,
  こうち: true,
  なら: true,
  みと: true,
  なは: true,
  あかし: true,
  なりた: true,
  とよた: true,
  やお: true,
};
const romajiAllowedWord: Record<string, boolean> = {
  weather: true,
  forecast: true,
  in: true,
  at: true,
  for: true,
  the: true,
  is: true,
  it: true,
  what: true,
  how: true,
  today: true,
  tomorrow: true,
  day: true,
  after: true,
  umbrella: true,
  rain: true,
  tenki: true,
  no: true,
  wa: true,
  ashita: true,
  kyou: true,
  asatte: true,
  kasa: true,
  ken: true,
  shi: true,
  city: true,
  prefecture: true,
};
const romajiWordsPattern = /[a-z]+/gu;
const dayAtEndPattern = new RegExp(`${sharedDayWordsPattern.source}$`, "u");
const kanaTodayStartsPattern = /(?:明日|あした|あす|明後日|あさって|今日|きょう)は$/u;
const kanaEndsDaPattern = /^だ(?:と|けど|って|よ|ね)/u;
const kanaStartsWeekPattern = /(?:再来週|来週|今週|週末|土日|[月火水木金土日]曜(?:日)?)$/u;
const forbiddenRomajiContextPattern = /\b(?:ame +nara|mie +goreng|the +saga)\b/u;
const romajiWeatherContext =
  /\b(?:weather|forecast|rain|raining|rainy|snow|sunny|umbrella|tenki|temperature|today|tomorrow|monday|tuesday|wednesday|thursday|friday|saturday|sunday|weekends?|next week)\b/u;
const readingPunctuation = "、。,.「」()!?";

export function findPlaceWithReadings(text: string): Place | undefined {
  const readingText = normalizeKyotoDay(stripURLs(text));
  const found = findPlace(text);
  if (found !== undefined) return found;
  text = normalizeDayEnglish(readingText);
  return searchPlaces(normalizePlaceReading(text), indexReading);
}
function indexReading(text: string, candidate: Place): [number, number] {
  let first = -1;
  let length = 0;
  for (const reading of placeReadings) {
    if (reading.word !== candidate.word) continue;
    for (const form of [reading.kana, reading.romaji, ...(placeReadingAliases[reading.word] ?? [])]) {
      const isKana = form === reading.kana;
      for (let from = 0; ; ) {
        const at = text.indexOf(form, from);
        if (at < 0) break;
        from = at + form.length;
        if (
          (isKana ? kanaMatches(text, at, form) : romajiMatches(text, at, form)) &&
          (isKana ||
            ((reading.word !== "松山" ||
              (!text.slice(0, at).endsWith("higashi ") && !text.slice(0, at).endsWith("higashi-"))) &&
              (!restrictedRomajiReading(form) || romajiContextAllowed(text, at, form.length))))
        ) {
          if (first < 0 || at < first || (at === first && form.length > length)) {
            first = at;
            length = form.length;
          }
          break;
        }
      }
    }
  }
  return [first, length];
}
function restrictedRomajiReading(form: string): boolean {
  return ["mie", "nara", "saga", "mito", "sakai", "naha", "yao"].includes(form);
}
function romajiContextAllowed(text: string, at: number, length: number): boolean {
  if (forbiddenRomajiContextPattern.test(text)) return false;
  const before = text.slice(0, at);
  const after = text.slice(at + length);
  if (before.endsWith("in ") || romajiWeatherContext.test(text)) return true;
  const context = `${before} ${after}`;
  for (const word of context.match(romajiWordsPattern) ?? [])
    if (!Object.hasOwn(romajiAllowedWord, word)) return false;
  return true;
}
function normalizePlaceReading(text: string): string {
  let result = "";
  for (const rune of text) {
    const code = rune.codePointAt(0) ?? 0;
    if (rune === "　") result += " ";
    else if (code >= 0xff01 && code <= 0xff5e) result += String.fromCodePoint(code - 0xfee0);
    else if (code >= 0x30a1 && code <= 0x30f6) result += String.fromCodePoint(code - 0x60);
    else result += rune;
  }
  return result.toLowerCase();
}
function romajiMatches(text: string, at: number, form: string): boolean {
  const end = at + form.length;
  return (at === 0 || !asciiWord(text[at - 1] ?? "")) && (end === text.length || !asciiWord(text[end] ?? ""));
}
function asciiWord(char: string): boolean {
  return (char >= "a" && char <= "z") || (char >= "0" && char <= "9");
}
function kanaMatches(text: string, at: number, form: string): boolean {
  const before = text.slice(0, at);
  const after = text.slice(at + form.length);
  if (form === "みと" && before.endsWith("の")) {
    const prefix = before.slice(0, -1);
    if (!onlyDayPhrase(prefix) || after.startsWith("との") || after.startsWith("の予報")) return false;
  }
  if (!kanaStarts(before)) return false;
  if (ambiguousKanaReadings[form]) return ambiguousKanaMatches(before, after, form);
  if (after.startsWith("町") || after.startsWith("ちょう")) return false;
  if (isAllowedReadingRemainder(after)) return true;
  if (kanaEnds(after)) return true;
  for (const suffix of ["けん", "ふ", "し", "と"])
    if (after.startsWith(suffix) && kanaEnds(after.slice(suffix.length))) return true;
  return false;
}
function onlyDayPhrase(text: string): boolean {
  return ["明日", "あした", "あす", "今日", "きょう", "明後日", "あさって"].includes(text);
}
function ambiguousKanaMatches(before: string, after: string, form: string): boolean {
  if (after.startsWith("町") || after.startsWith("ちょう")) return false;
  if (trimReadingSpace(before + after) === "") return true;
  if (after.startsWith("市場")) return false;
  if (form === "なら" && dayAtEndPattern.test(before)) return false;
  for (const prefix of ["県", "市", "の天気", "のてんき"]) if (after.startsWith(prefix)) return true;
  if (after.startsWith("けん") && kanaEnds(after.slice(2))) return true;
  const rest = after.startsWith("し") ? after.slice(1) : undefined;
  if (rest !== undefined && form !== "さが" && form !== "なら" && kanaEnds(rest)) return true;
  const left = trimSpace(before);
  const right = trimSpace(after);
  if (left !== "" && !left.endsWith("の") && !sharedDayWordsPattern.test(left) && !left.endsWith("、"))
    return false;
  return isAllowedReadingRemainder(left) && isAllowedReadingRemainder(right);
}
function kanaStarts(before: string): boolean {
  const runes = Array.from(before);
  const last = runes[runes.length - 1] ?? "";
  if (before === "" || last === "の" || isReadingSeparator(last)) return true;
  return (
    dayAtEndPattern.test(before) || kanaTodayStartsPattern.test(before) || kanaStartsWeekPattern.test(before)
  );
}
function kanaEnds(after: string): boolean {
  const next = Array.from(after)[0] ?? "";
  return (
    after === "" ||
    after.startsWith("って") ||
    after.startsWith("から") ||
    after.startsWith("まで") ||
    "のはにでもがへ".includes(next) ||
    (next === "だ" && (Array.from(after).length === 1 || kanaEndsDaPattern.test(after))) ||
    isReadingSeparator(next) ||
    isHan(next)
  );
}
function isReadingSeparator(rune: string): boolean {
  return isSpace(rune) || readingPunctuation.includes(rune);
}
function trimReadingSpace(text: string): string {
  return Array.from(text)
    .filter((rune) => !isReadingSeparator(rune))
    .join("");
}
