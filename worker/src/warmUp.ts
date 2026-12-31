import { parsePostback } from "./postback";
import { addRetryQuickReply, weatherQuickReply } from "./quickReplies";
import type { WeatherOutput } from "./report";
import {
  asksUmbrella,
  findDay,
  findPlacePair,
  findPlaceWithReadings,
  hasGroupWeatherIntent,
  resolveCalendarDays,
  stripURLs,
  weekIntent,
} from "./understanding";
import type { Forecast, Weather } from "./weather";
import { weatherFlexMessage } from "./weatherCard";
import { presentWeather } from "./weatherPresenter";

const texts = [
  "東京",
  "明日の東京と大阪",
  "なごやの天気",
  "osaka tomorrow",
  "金曜の京都 傘いる？",
  "12/31の札幌 週間天気",
];

/**
 * 返信に使う処理を、見本のデータで先に動かす。通信はしない。
 * 初めて動かすコードと正規表現の準備には数ミリ秒かかる。無料プランの CPU 時間は 1 リクエスト 10 ms なので、
 * リクエストには数えられない起動の間に済ませる。
 */
export function warmUp(): void {
  const now = new Date(Date.UTC(2026, 11, 31));
  const sky: Weather = { id: 500, description: "小雨", icon: "10d" };
  const list = Array.from({ length: 40 }, (_, index) => ({
    dt: now.getTime() / 1000 + index * 3 * 60 * 60,
    main: { temp: index / 2 },
    pop: 0.4,
    weather: [sky],
  }));
  const forecast: Forecast = { city: { name: "", timezone: 9 * 60 * 60 }, list };
  const weather = {
    weather: [{ ...sky, id: 800 }],
    main: { temp: 6.5, feelsLike: 5.5, humidity: 45 },
    wind: { speed: 2.6 },
    dt: now.getTime() / 1000,
    name: "",
  };
  const common = { name: "東京都", location: undefined, week: undefined, weekFromToday: false };
  const reports: WeatherOutput[] = [
    { ...common, weather, forecast: { ...forecast, list: list.slice(0, 8) }, day: 0, umbrella: "needed" },
    { ...common, forecast: { ...forecast, list: list.slice(8, 16) }, day: 1, umbrella: "folding" },
    { ...common, week: [forecast], day: 0, umbrella: "none", weekFromToday: true },
  ];
  // 正規表現は 2 回目に実行用のコードへ変換されるので、2 回動かす
  for (let round = 0; round < 2; round += 1) {
    for (const text of texts) {
      const clean = stripURLs(text);
      findPlaceWithReadings(clean);
      findPlacePair(clean);
      hasGroupWeatherIntent(clean);
      const resolved = resolveCalendarDays(clean, now);
      weekIntent(resolved);
      findDay(resolved);
      asksUmbrella(resolved);
    }
    for (const data of [
      "day=1&place=%E6%9D%B1%E4%BA%AC%E9%83%BD&umbrella=0&v=2",
      "day=0&lat=35.69&lon=139.69&umbrella=1&v=1",
    ]) {
      const parsed = parsePostback(data);
      if (parsed !== undefined)
        addRetryQuickReply(weatherQuickReply(parsed.inputs, parsed.isPlace), parsed.inputs, parsed.isPlace);
    }
    for (const output of reports) JSON.stringify(weatherFlexMessage(presentWeather(output)));
  }
}
