import { newReplacer, trimLeft } from "./goStrings";

// 数字の並びの途中から探し直すと長い文で遅くなるので、(?<!数字) で並びの先頭だけから探す。結果は変わらない
const daysAfterPattern =
  /(?<![0-9０-９一二三四五六七八九十百千])([0-9０-９一二三四五六七八九十百千]+)[ \u3000]*日[ \u3000]*(?:後|先)/u;
const daysAfterAllPattern =
  /(?<![0-9０-９一二三四五六七八九十百千])([0-9０-９一二三四五六七八九十百千]+)[ \u3000]*日[ \u3000]*(?:後|先)/gu;
export const unsupportedDayPattern =
  /(?<![0-9０-９一二三四五六七八九十百千])[0-9０-９一二三四五六七八九十百千]+[ \u3000]*日/u;
export const unsupportedDayAllPattern =
  /(?<![0-9０-９一二三四五六七八九十百千])[0-9０-９一二三四五六七八九十百千]+[ \u3000]*日/gu;
const dayContinuationPattern = /^(?:後|先|間|市|町)/u;
// 「あすか」のような語を明日と読まないよう、前後の文字を見る
export const asuPattern = /あす(?:[のはも傘雨晴天、。？?! \u3000]|$)|(?:^|[、。 \u3000])あす(?:[^かた]|$)/u;
const tomorrowPlacePattern = /明日(香[川取美南芝])/u;
const tomorrowPlaceAllPattern = new RegExp(tomorrowPlacePattern.source, "gu");
const nonDateNames = newReplacer(
  "千日前",
  "",
  "三日月",
  "",
  "一日中",
  "",
  "あすなろ",
  "",
  "べんきょう",
  "",
  "とうきょう",
  "",
  "きょうと",
  "",
);
const dayUmbrellaPattern = /([明今後本昨土平休祝毎曜0-9０-９一二三四五六七八九十])日傘/u;
const dayUmbrellaAllPattern = new RegExp(dayUmbrellaPattern.source, "gu");
const unsupportedMonthDayPattern =
  /(?<![0-9０-９一二三四五六七八九十百千])[0-9０-９一二三四五六七八九十百千]+月[ \u3000]*[0-9０-９一二三四五六七八九十百千]+日/u;
const unsupportedSlashDatePattern =
  /(?<![0-9０-９一二三四五六七八九十百千])[0-9０-９一二三四五六七八九十百千]+\/[0-9０-９一二三四五六七八九十百千]+/u;
const japaneseDayWords = [
  "明々後日",
  "明明後日",
  "しあさって",
  "明後日",
  "あさって",
  "明日",
  "あした",
  "あす",
  "本日",
  "今日",
  "きょう",
  "再来週",
  "来週",
  "週末",
  "土日",
  "昨日",
  "おととい",
  "一昨日",
  "来月",
  "来年",
  "月曜",
  "火曜",
  "水曜",
  "木曜",
  "金曜",
  "土曜",
  "日曜",
];
const japaneseDayWordPattern = new RegExp(`(?:${japaneseDayWordAlternation()})`, "u");
export const sharedDayWordsPattern = new RegExp(
  `(?:${japaneseDayWordPattern.source}|(?<![0-9０-９一二三四五六七八九十百千])[0-9０-９一二三四五六七八九十百千]+[ \u3000]*日(?:後|先))`,
  "u",
);
const englishDayPattern = /\b(?:day +after +tomorrow|asatte|tomorrow|ashita|today|kyou)\b/u;
const englishUnsupportedDayPattern =
  /\b(?:yesterday|next +month|weekends?|next +week|(?:mon|tues|wednes|thurs|fri|satur|sun)days?)\b/u;
const kyotoDateContinuationPattern =
  /^(?:明日|明後日|あした|あす|あさって|[月火水木金土日]曜(?:日)?|[0-9０-９一二三四五六七八九十百千]+(?:日|月))/u;
const urlPattern = /https?:\/\/[!-~]+/gu;

function quoteMeta(word: string): string {
  return word.replace(/[.*+?^${}()|[\]\\]/gu, "\\$&");
}
export function japaneseDayWordAlternation(): string {
  return japaneseDayWords.map(quoteMeta).join("|");
}
export function stripURLs(text: string): string {
  return text.replace(urlPattern, " ");
}

// findDay は受信文から予報日を読み取る。明日香村は日付として扱わない。
export function findDay(text: string): { day: number; supported: boolean } {
  text = normalizeDayEnglish(stripURLs(normalizeKyotoDay(text)));
  const intentText = removeNonDatePhrases(text);
  let englishIndex = englishDayPattern.exec(text)?.index ?? -1;
  const unsupportedEnglishIndex = englishUnsupportedDayPattern.exec(text)?.index ?? -1;
  if (unsupportedEnglishIndex >= 0 && (englishIndex < 0 || unsupportedEnglishIndex < englishIndex))
    englishIndex = unsupportedEnglishIndex;
  const japaneseIndex = firstJapaneseDayIndex(removeNonDatePhrases(text));
  if (englishIndex >= 0 && japaneseIndex < 0) {
    if (englishUnsupportedDayPattern.exec(text) !== null && unsupportedEnglishIndex === englishIndex)
      return { day: 0, supported: false };
    const match = englishDayPattern.exec(text)?.[0] ?? "";
    if (match.startsWith("day") || match === "asatte") return { day: 2, supported: true };
    if (match === "tomorrow" || match === "ashita") return { day: 1, supported: true };
    return { day: 0, supported: true };
  }
  const match = validDaysAfterMatch(intentText);
  if (match !== null) {
    const [n, ok] = parseDayNumber(match[1]);
    if (!ok || n > 4) return { day: 0, supported: false };
    return { day: n, supported: true };
  }
  for (const word of ["明々後日", "明明後日", "しあさって"])
    if (intentText.includes(word)) return { day: 3, supported: true };
  for (const word of ["明後日", "あさって"])
    if (intentText.includes(word)) return { day: 2, supported: true };
  if (intentText.includes("明日") || intentText.includes("あした") || asuPattern.test(intentText))
    return { day: 1, supported: true };
  for (const word of ["再来週", "来週", "週末", "来月", "来年", "週間", "土日"])
    if (intentText.includes(word)) return { day: 0, supported: false };
  // 「今」だけでは今日と決めない。「今週の土曜」や「今治」にも含まれる。
  for (const word of ["今日", "きょう"]) if (intentText.includes(word)) return { day: 0, supported: true };
  if (
    unsupportedMonthDayPattern.test(intentText) ||
    unsupportedSlashDatePattern.test(intentText) ||
    containsUnsupportedDay(intentText)
  )
    return { day: 0, supported: false };
  for (const word of ["昨日", "おととい", "月曜", "火曜", "水曜", "木曜", "金曜", "土曜", "日曜"])
    if (intentText.includes(word)) return { day: 0, supported: false };
  return { day: 0, supported: true };
}

// validDaysAfterMatch は「3日後」「3日先」を返す。「15日先方と」「1日先に着く」のような別の言葉は除く。
export function validDaysAfterMatch(text: string): [string, string] | null {
  for (const match of text.matchAll(daysAfterAllPattern)) {
    const matched = match[0];
    const end = (match.index ?? 0) + matched.length;
    if (matched.endsWith("先") && end < text.length) {
      const next = String.fromCodePoint(text.codePointAt(end) ?? 0);
      if ([..."に方生輩着発勝"].includes(next)) continue;
    }
    return [matched, match[1] ?? ""];
  }
  return null;
}

export function firstJapaneseDayIndex(text: string): number {
  let first = -1;
  for (const word of japaneseDayWords) {
    const at = text.indexOf(word);
    if (at >= 0 && (first < 0 || at < first)) first = at;
  }
  const at = daysAfterPattern.exec(text)?.index;
  if (at !== undefined && (first < 0 || at < first)) first = at;
  return first;
}

// removeNonDatePhrases は、日付や傘と読み違える「明日香」と「日傘」を消す。
// 「千日前」「きょうと」のような地名や「一日中」も消す。「明日香川」は明日の香川、「明日傘」は明日の傘と読む。
export function removeNonDatePhrases(text: string): string {
  text = normalizeKyotoDay(text);
  text = nonDateNames(text);
  text = text.replace(tomorrowPlaceAllPattern, "明日、$1");
  text = text.replaceAll("明日香", "");
  text = text.replace(dayUmbrellaAllPattern, "$1日、傘");
  return text.replaceAll("日傘", "");
}

// normalizeKyotoDay は「きょうと明日」のように日の語が続く「きょうと」を、京都ではなく今日と読めるようにする。
export function normalizeKyotoDay(text: string): string {
  let result = "";
  for (;;) {
    const at = text.indexOf("きょうと");
    if (at < 0) {
      result += text;
      break;
    }
    result += text.slice(0, at);
    const after = text.slice(at + "きょうと".length);
    result += kyotoDateContinuationPattern.test(after) ? "きょう、" : "きょうと";
    text = after;
  }
  return result;
}

// normalizeDayEnglish は、英語の日や天気の語を読めるよう、全角の英数字と記号を半角の小文字にそろえる。
const dayEnglishReplacer = newReplacer("ō", "o", "ū", "u", "Ō", "o", "Ū", "u", "　", " ");
export function normalizeDayEnglish(text: string): string {
  text = dayEnglishReplacer(text);
  let result = "";
  for (const rune of text) {
    const code = rune.codePointAt(0) ?? 0;
    const normalized = code >= 0xff01 && code <= 0xff5e ? String.fromCodePoint(code - 0xff01 + 0x21) : rune;
    result += normalized.toLowerCase();
  }
  return result;
}

// containsUnsupportedDay は「30日」のような日付があるかを返す。「四日市」「十日町」のような地名は数えない。
export function containsUnsupportedDay(text: string): boolean {
  for (const match of text.matchAll(unsupportedDayAllPattern)) {
    const end = (match.index ?? 0) + match[0].length;
    const remainder = trimLeft(text.slice(end), " \u3000");
    if (!dayContinuationPattern.test(remainder)) return true;
  }
  return false;
}

const dayNumberReplacer = newReplacer(
  "０",
  "0",
  "１",
  "1",
  "２",
  "2",
  "３",
  "3",
  "４",
  "4",
  "５",
  "5",
  "６",
  "6",
  "７",
  "7",
  "８",
  "8",
  "９",
  "9",
);
export function parseDayNumber(value: string): [number, boolean] {
  if (/[一二三四五六七八九十百千]/u.test(value)) {
    if (/[百千]/u.test(value)) return [100, true];
    if (value === "十") return [10, true];
    if (value.startsWith("十") && Array.from(value).length === 2)
      return [10 + kanjiDigit(Array.from(value)[1] ?? ""), true];
    if (value.endsWith("十") && Array.from(value).length === 2)
      return [kanjiDigit(Array.from(value)[0] ?? "") * 10, true];
    if (Array.from(value).length === 1) return [kanjiDigit(Array.from(value)[0] ?? ""), true];
    return [0, false];
  }
  value = dayNumberReplacer(value);
  return [/^[+-]?[0-9]+$/u.test(value) ? Number(value) : 0, /^[+-]?[0-9]+$/u.test(value)];
}

// Go 版と同じく、漢数字でない文字は 1 とみなす。「2十日後」が今日にならず、範囲外の案内になる
export function kanjiDigit(rune: string): number {
  return Math.max("一二三四五六七八九".indexOf(rune), 0) + 1;
}
