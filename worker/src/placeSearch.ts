import { newReplacer } from "./goStrings";
import type { Place } from "./places";
import { cities, prefectures } from "./places";

const otherPlaces = newReplacer(
  "東松山",
  "、",
  "浜松町",
  "、",
  "北広島",
  "、",
  "河内長野",
  "、",
  "金沢八景",
  "、",
  "金沢文庫",
  "、",
  "小石川",
  "、",
  "宮崎台",
  "、",
  "長野原",
  "、",
  "福島区",
  "、",
  "金沢区",
  "、",
  "石川台",
  "、",
  "上福岡",
  "、",
  "奈良井",
  "、",
  "愛知川",
  "、",
  "佐賀関",
  "、",
  "高松塚",
  "、",
  "大和郡山",
  "、",
  "長岡京",
  "、",
  "大津波",
  "、",
  "箱根駅伝",
  "、",
);
const notOita = [
  "寒",
  "暖",
  "暑",
  "涼",
  "温",
  "冷",
  "蒸",
  "明る",
  "暗",
  "良",
  "よく",
  "よさ",
  "回復",
  "落ち着",
  "遅",
  "前",
  "違",
  "楽",
  "疲",
  "慣",
  "天気が良",
  "天気がよ",
  "天気が回復",
];

type PlaceIndex = (text: string, candidate: Place) => [number, number];
export function findPlace(text: string): Place | undefined {
  return searchPlaces(otherPlaces(text), indexPlace);
}
function searchPlaces(text: string, index: PlaceIndex): Place | undefined {
  const prefecture = firstPlace(text, prefectures, index);
  if (prefecture === undefined) return firstPlace(text, cities, index);
  const inPrefecture = cities.filter((city) => city.pref === prefecture.word);
  return firstPlace(text, inPrefecture, index) ?? prefecture;
}
function firstPlace(text: string, places: Place[], index: PlaceIndex): Place | undefined {
  let first: Place | undefined;
  let firstAt = -1;
  let firstLength = 0;
  for (const candidate of places) {
    const [at, length] = index(text, candidate);
    if (at < 0) continue;
    if (firstAt < 0 || at < firstAt || (at === firstAt && length > firstLength)) {
      first = candidate;
      firstAt = at;
      firstLength = length;
    }
  }
  return first;
}
export function indexPlace(text: string, candidate: Place): [number, number] {
  const word = candidate.word;
  for (let from = 0; ; ) {
    const at = text.indexOf(word, from);
    if (at < 0) return [-1, 0];
    const end = at + word.length;
    if (word === "大分" && isNotOita(text.slice(end))) {
      from = end;
      continue;
    }
    // 「石川町」は別の土地。「箱根町」のように町そのものを表す地名は残す
    if (!candidate.name.endsWith("町") && text.startsWith("町", end)) {
      from = end;
      continue;
    }
    if (isPersonAddress(text.slice(end))) {
      from = end;
      continue;
    }
    return [at, word.length];
  }
}
function isNotOita(after: string): boolean {
  return notOita.some((continuation) => after.startsWith(continuation));
}
function isPersonAddress(after: string): boolean {
  if (after.startsWith("さんぽ") || after.startsWith("君津")) return false;
  return ["さん", "くん", "ちゃん", "君", "先生", "部長", "課長"].some((suffix) => after.startsWith(suffix));
}

export { otherPlaces, searchPlaces };
