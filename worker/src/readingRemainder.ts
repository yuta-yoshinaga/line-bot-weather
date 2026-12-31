import { japaneseDayWordAlternation } from "./days";

// Go 版は (?:語|語|...)*$ という 1 つの正規表現を使う。JS で同じ形にすると、「、」を 30 個並べた文でも
// 組み合わせを試し続けて終わらない。そこで、語の切れ目になれる位置を前から順に調べる。
const particles = ["", "は", "が", "を", "って"];
const needs = ["", "いる", "要る", "いります", "必要", "ひつよう"];
const umbrellaWords = ["傘", "かさ"].flatMap((word) =>
  particles.flatMap((particle) => needs.map((need) => word + particle + need)),
);
const words = [
  ...Array.from("、。,.「」()!?\t\n\f\r "),
  ...japaneseDayWordAlternation().split("|"),
  ...Array.from("月火水木金土日", (day) => `${day}曜`),
  ...umbrellaWords,
  ..."今週 天気 てんき お天気 予報 よほう 気温 雨 あめ 雪 ゆき 晴れ はれ 降る ふる 降水確率 寒い さむい".split(
    " ",
  ),
  ..."暑い あつい 何度 どう 教えて おしえて 知りたい です ですか ください の は が に で も を って".split(
    " ",
  ),
  ..."だ だと だけど だって".split(" "),
];
const wordsByFirstLetter = Map.groupBy(new Set(words), (word) => word.charAt(0));
const daysAfterPattern = /[0-9０-９一二三四五六七八九十百千]+[ \u3000]*日(?:後|先)/uy;

/** 地名の読みの前後が、日や天気の語と助詞だけでできているかを返す。 */
export function isAllowedReadingRemainder(text: string): boolean {
  const reachable = new Set([0]);
  // Set は追加した要素も続けて回るので、届いた位置をすべて 1 回ずつ調べる
  for (const at of reachable) {
    if (at === text.length) return true;
    for (const word of wordsByFirstLetter.get(text.charAt(at)) ?? [])
      if (text.startsWith(word, at)) reachable.add(at + word.length);
    daysAfterPattern.lastIndex = at;
    const days = daysAfterPattern.exec(text);
    if (days !== null) reachable.add(at + days[0].length);
  }
  return false;
}
