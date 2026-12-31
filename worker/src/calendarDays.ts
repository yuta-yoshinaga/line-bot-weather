import {
  asuPattern,
  normalizeDayEnglish,
  removeNonDatePhrases,
  unsupportedDayAllPattern,
  validDaysAfterMatch,
} from "./days";
import { trimLeft, trimRight } from "./goStrings";

// lastForecastDay は、予報で答えられる最後の日 (今日から数えた日数)。
const lastForecastDay = 4;
const relativeDayPattern =
  /今日|きょう|本日|明日|あした|明後日|あさって|昨日|おととい|\b(?:today|kyou|tomorrow|ashita|asatte|yesterday)\b/u;
const otherCalendarPattern =
  /週間|日間|先月|来月|去年|昨年|来年|毎日|毎週|毎月|先週|再来週|来週(?:の)? *週末|来週(?:の)? *末|来週(?:の)? *土日|\b(?:next|last|every)\b/u;
const slashDatePattern = /(?:\b([0-9]{4})\/)?\b([0-9]{1,2})\/([0-9]{1,2})\b/u;
const monthDayPattern =
  /(?:([0-9]{4})年 *)?([0-9]{1,2}|[一二三四五六七八九十]{1,3})月 *([0-9]{1,2}|[一二三四五六七八九十]{1,3})日/u;
const dateWeekdayPattern = /^ *(?:\([月火水木金土日](?:曜日?)?\)|[月火水木金土日]曜日?)/u;
const weekdayPattern = /(?:(今週|来週)の? *)?([月火水木金土日])曜日?/u;
const englishWeekday = /\b(?:(this) +)?(mon|tues|wednes|thurs|fri|satur|sun)days?\b/u;
const weekendPattern = /今?週末|土日|\b(?:this +)?weekends?\b/u;
const yearEndHolidays = /年末年始/u;
const yearEndPattern = /年末/u;
const newYearPattern = /お?正月|年始|三が日/u;
const calendarEventPattern = /クリスマスイ[ブヴ]|クリスマス|大晦日|おおみそか|元日|元旦/u;
const calendarEvents = new Map<string, [number, number]>([
  ["クリスマスイブ", [12, 24]],
  ["クリスマスイヴ", [12, 24]],
  ["クリスマス", [12, 25]],
  ["大晦日", [12, 31]],
  ["おおみそか", [12, 31]],
  ["元日", [1, 1]],
  ["元旦", [1, 1]],
]);
const weekdayIndex = new Map<string, number>([
  ["月", 0],
  ["火", 1],
  ["水", 2],
  ["木", 3],
  ["金", 4],
  ["土", 5],
  ["日", 6],
  ["mon", 0],
  ["tues", 1],
  ["wednes", 2],
  ["thurs", 3],
  ["fri", 4],
  ["satur", 5],
  ["sun", 6],
]);

// resolveCalendarDays は、曜日・日付・行事の語を、findDay と weekIntent が読める「3日後」「5日間の天気」などに書き換える。
// 当てはまる語がなければ、文をそのまま返す。
export function resolveCalendarDays(text: string, now: Date): string {
  const message = removeNonDatePhrases(normalizeDayEnglish(text));
  if (
    relativeDayPattern.test(message) ||
    asuPattern.test(message) ||
    validDaysAfterMatch(message) !== null ||
    otherCalendarPattern.test(message)
  )
    return text;
  const shifted = new Date(now.getTime() + 9 * 60 * 60 * 1000);
  const today = dateUTC(shifted.getUTCFullYear(), shifted.getUTCMonth() + 1, shifted.getUTCDate());
  for (const find of [findCalendarDate, findCalendarEvent, findCalendarWeekday, findCalendarPeriod]) {
    const [from, to, word] = find(message, today);
    if (word !== "") return `${message.slice(0, from)}${word}、${message.slice(to)}`;
  }
  return text;
}

// relativeDayWord は、今日からの日数を、findDay が読める語にする。予報の範囲の外は「5日後」にまとめる。
export function relativeDayWord(day: number): string {
  if (day < 0 || day > lastForecastDay) return `${lastForecastDay + 1}日後`;
  if (day === 0) return "今日";
  if (day === 1) return "明日";
  return `${day}日後`;
}

// findCalendarDate は「12/30」「12月30日」「30日」を探す。ありえない日付は読まない。
export function findCalendarDate(message: string, today: Date): [number, number, string] {
  for (const pattern of [slashDatePattern, monthDayPattern]) {
    const loc = pattern.exec(message);
    if (loc === null) continue;
    const year = loc[1] === undefined ? 0 : (atoi(loc[1]) ?? 0);
    const [date, ok] = nextDate(today, year, calendarNumber(loc[2] ?? ""), calendarNumber(loc[3] ?? ""));
    if (!ok) return [0, 0, ""];
    return [
      loc.index,
      endOfDate(message, loc.index + loc[0].length),
      relativeDayWord(daysBetween(today, date)),
    ];
  }
  for (const match of message.matchAll(unsupportedDayAllPattern)) {
    const start = match.index ?? 0;
    const end = start + match[0].length;
    const number = trimRight(match[0].slice(0, -1), " ");
    // 「四日市」「15日先方」は日付ではなく、「一日」は一日中の意味にもなる
    if (number === "一" || dayContinuationPattern.test(trimLeft(message.slice(end), " "))) continue;
    const day = calendarNumber(number);
    for (let months = 0; months < 3; months += 1) {
      const month = addMonths(dateUTC(today.getUTCFullYear(), today.getUTCMonth() + 1, 1), months);
      const [date, ok] = validDate(month.getUTCFullYear(), month.getUTCMonth() + 1, day);
      if (ok && date.getTime() >= today.getTime())
        return [start, endOfDate(message, end), relativeDayWord(daysBetween(today, date))];
    }
  }
  return [0, 0, ""];
}

const dayContinuationPattern = /^(?:後|先|間|市|町)/u;
// endOfDate は、日付のすぐ後の「（水）」や「水曜日」も日付に含める。
function endOfDate(message: string, end: number): number {
  return end + (dateWeekdayPattern.exec(message.slice(end))?.[0].length ?? 0);
}

export function findCalendarEvent(message: string, today: Date): [number, number, string] {
  const loc = calendarEventPattern.exec(message);
  if (loc === null) return [0, 0, ""];
  const event = calendarEvents.get(loc[0]) ?? [0, 0];
  const [date] = nextDate(today, 0, event[0], event[1]);
  return [loc.index, loc.index + loc[0].length, relativeDayWord(daysBetween(today, date))];
}

// findCalendarWeekday は曜日を探す。週は月曜から始まり、「今週」「来週」がなければ、今日を含めて次に来る曜日とする。
export function findCalendarWeekday(message: string, today: Date): [number, number, string] {
  const loc = weekdayPattern.exec(message) ?? englishWeekday.exec(message);
  if (loc === null) return [0, 0, ""];
  let day = (weekdayIndex.get(loc[2] ?? "") ?? 0) - ((today.getUTCDay() + 6) % 7);
  const week = loc[1] ?? "";
  if (week === "来週") day += 7;
  else if (week === "" && day < 0) day += 7;
  return [loc.index, loc.index + loc[0].length, relativeDayWord(day)];
}

// findCalendarPeriod は、週末や年末年始を探す。その中の日が予報の範囲に入るときは、5 日間の天気にする。
export function findCalendarPeriod(message: string, today: Date): [number, number, string] {
  const periods: { pattern: RegExp; contains: (date: Date) => boolean }[] = [
    { pattern: weekendPattern, contains: (date) => date.getUTCDay() === 6 || date.getUTCDay() === 0 },
    { pattern: yearEndHolidays, contains: (date) => isYearEnd(date) || isNewYear(date) },
    { pattern: yearEndPattern, contains: isYearEnd },
    { pattern: newYearPattern, contains: isNewYear },
  ];
  for (const period of periods) {
    const loc = period.pattern.exec(message);
    if (loc === null) continue;
    for (let day = 0; day <= lastForecastDay; day += 1)
      if (period.contains(addDays(today, day))) return [loc.index, loc.index + loc[0].length, "5日間の天気"];
    return [loc.index, loc.index + loc[0].length, relativeDayWord(lastForecastDay + 1)];
  }
  return [0, 0, ""];
}

export function isYearEnd(date: Date): boolean {
  return date.getUTCMonth() + 1 === 12 && date.getUTCDate() >= 28;
}
export function isNewYear(date: Date): boolean {
  return date.getUTCMonth() === 0 && date.getUTCDate() <= 3;
}

// nextDate は、年がないとき (0) は今日以降で最も近いその日を返す。
export function nextDate(today: Date, year: number, month: number, day: number): [Date, boolean] {
  if (year !== 0) return validDate(year, month, day);
  const date = validDate(today.getUTCFullYear(), month, day);
  if (!date[1] || date[0].getTime() < today.getTime())
    return validDate(today.getUTCFullYear() + 1, month, day);
  return date;
}

// validDate は、2 月 30 日のように存在しない日付なら false を返す。
export function validDate(year: number, month: number, day: number): [Date, boolean] {
  const date = dateUTC(year, month, day);
  return [
    date,
    date.getUTCFullYear() === year && date.getUTCMonth() + 1 === month && date.getUTCDate() === day,
  ];
}
// daysBetween は暦日の差を返す。日本には夏時間がないので、1 日は必ず 24 時間になる。
export function daysBetween(from: Date, to: Date): number {
  return (to.getTime() - from.getTime()) / (24 * 60 * 60 * 1000);
}
// calendarNumber は、日付の数字か「三十一」までの漢数字を読む。読めなければ 0 を返す。
export function calendarNumber(value: string): number {
  const parsed = atoi(value);
  if (parsed !== null) return parsed;
  const [tensRaw, onesRaw, found] = cut(value, "十");
  const tens = found ? tensRaw : "";
  const ones = found ? onesRaw : value;
  let total = 0;
  for (const [index, digits] of [tens, ones].entries()) {
    let n = 0;
    if (digits !== "") {
      if (Array.from(digits).length !== 1 || !"一二三四五六七八九".includes(digits)) return 0;
      n = Math.floor("一二三四五六七八九".indexOf(digits) / digits.length) + 1;
    } else if (index === 0 && found) n = 1;
    if (index === 0) n *= 10;
    total += n;
  }
  return total;
}

function dateUTC(year: number, month: number, day: number): Date {
  const date = new Date(0);
  date.setUTCHours(0, 0, 0, 0);
  date.setUTCFullYear(year, month - 1, day);
  return date;
}
function addDays(date: Date, days: number): Date {
  return dateUTC(date.getUTCFullYear(), date.getUTCMonth() + 1, date.getUTCDate() + days);
}
function addMonths(date: Date, months: number): Date {
  return dateUTC(date.getUTCFullYear(), date.getUTCMonth() + 1 + months, date.getUTCDate());
}
function atoi(value: string): number | null {
  return /^[+-]?[0-9]+$/u.test(value) ? Number(value) : null;
}
function cut(value: string, separator: string): [string, string, boolean] {
  const at = value.indexOf(separator);
  return at < 0 ? [value, "", false] : [value.slice(0, at), value.slice(at + separator.length), true];
}
