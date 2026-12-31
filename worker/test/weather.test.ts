import { describe, expect, it } from "vitest";
import type { WeatherInput } from "../src/postback";
import type { Forecast, Weather, WeatherRepository } from "../src/weather";
import { getWeatherReport } from "../src/weatherInteractor";
import { presentWeather } from "../src/weatherPresenter";

const sunny: Weather = { id: 800, description: "晴れ", icon: "01d" };
const baseInput: WeatherInput = {
  name: "",
  lat: "1",
  lon: "2",
  day: 0,
  umbrella: false,
  localDate: false,
  week: false,
};
function repository(
  current: Awaited<ReturnType<WeatherRepository["getCurrentWeather"]>>,
  forecast: Forecast | undefined,
): WeatherRepository {
  return { getCurrentWeather: async () => current, getForecast: async () => forecast };
}
describe("weather presenter", () => {
  it.each([
    [-2.5, "-3"],
    [-0.4, "0"],
    [0.5, "1"],
  ])("rounds temperature %s like Go", (temperature, rounded) => {
    const report = presentWeather({
      weather: {
        name: "大阪",
        weather: [sunny],
        main: { temp: temperature, feelsLike: temperature, humidity: 50 },
        wind: { speed: 1 },
        dt: 1,
      },
      name: "大阪",
      day: 0,
      umbrella: "none",
      location: undefined,
      week: undefined,
      weekFromToday: false,
    });
    expect(report.text).toContain(`気温は${rounded}°`);
  });
  it.each([
    [0.295, "30%"],
    [0.495, "50%"],
  ])("rounds precipitation %s", (pop, rounded) => {
    const report = presentWeather({
      weather: {
        name: "X",
        weather: [sunny],
        main: { temp: 1, feelsLike: 1, humidity: 1 },
        wind: { speed: 1 },
        dt: 1,
      },
      forecast: {
        city: { name: "", timezone: undefined },
        list: [{ dt: 1, main: { temp: 1 }, pop, weather: [] }],
      },
      name: "X",
      day: 0,
      umbrella: "none",
      location: undefined,
      week: undefined,
      weekFromToday: false,
    });
    expect(report.text).toContain(`最大${rounded}です。`);
  });
  it.each([
    [0.295, "30%", "折りたたみ傘があると安心です。"],
    [0.495, "50%", "傘を持っていくのがおすすめです。"],
  ])("rounds pop %s and chooses umbrella guidance", async (pop, rounded, advice) => {
    const repo: WeatherRepository = {
      getCurrentWeather: async () => ({
        name: "X",
        weather: [sunny],
        main: { temp: 1, feelsLike: 1, humidity: 1 },
        wind: { speed: 1 },
        dt: 1,
      }),
      getForecast: async () => ({
        city: { name: "", timezone: undefined },
        list: [{ dt: 1, main: { temp: 1 }, pop, weather: [] }],
      }),
    };
    const report = await getWeatherReport(
      { ...baseInput, umbrella: true },
      repo,
      () => new Date("2025-01-01T00:00:00Z"),
    );
    expect(report.text).toContain(`最大${rounded}です。`);
    expect(report.text).toContain(advice);
  });
  it("uses the earlier entry when two entries are equally distant from noon", () => {
    const report = presentWeather({
      name: "X",
      day: 1,
      umbrella: "none",
      location: 32400,
      week: undefined,
      weekFromToday: false,
      forecast: {
        city: { name: "X", timezone: 32400 },
        list: [
          {
            dt: Date.UTC(2025, 0, 2, 9) / 1000,
            main: { temp: 1 },
            pop: 0,
            weather: [{ id: 800, description: "先の天気", icon: "01d" }],
          },
          {
            dt: Date.UTC(2025, 0, 2, 15) / 1000,
            main: { temp: 2 },
            pop: 0,
            weather: [{ id: 801, description: "後の天気", icon: "02d" }],
          },
        ],
      },
    });
    expect(report.text).toContain("昼の天気は先の天気");
  });
  it("keeps a half hour forecast timezone offset", async () => {
    const entries = [{ dt: Date.UTC(2025, 0, 2, 2) / 1000, main: { temp: 8 }, pop: 0, weather: [sunny] }];
    const report = await getWeatherReport(
      { ...baseInput, day: 1, localDate: true },
      repository(undefined, { city: { name: "X", timezone: 19800 }, list: entries }),
      () => new Date("2025-01-01T00:00:00Z"),
    );
    expect(report.card?.title).toContain("1/2");
  });
  it("distinguishes UTC timezone from an omitted timezone", async () => {
    const entries = [{ dt: Date.UTC(2025, 0, 2, 4) / 1000, main: { temp: 8 }, pop: 0, weather: [sunny] }];
    const at = () => new Date("2025-01-01T20:00:00Z");
    const utc = await getWeatherReport(
      { ...baseInput, day: 1, localDate: true },
      repository(undefined, { city: { name: "X", timezone: 0 }, list: entries }),
      at,
    );
    const missing = await getWeatherReport(
      { ...baseInput, day: 1, localDate: true },
      repository(undefined, { city: { name: "X", timezone: undefined }, list: entries }),
      at,
    );
    expect(utc.text).toContain("明日のX");
    expect(missing.text).toContain("天気を取得できませんでした");
  });
  it("gives unknown umbrella advice when only the forecast request fails", async () => {
    const repo: WeatherRepository = {
      getCurrentWeather: async () => ({
        name: "X",
        weather: [sunny],
        main: { temp: 1, feelsLike: 1, humidity: 1 },
        wind: { speed: 1 },
        dt: 1,
      }),
      getForecast: async () => undefined,
    };
    const report = await getWeatherReport(
      { ...baseInput, umbrella: true },
      repo,
      () => new Date("2025-01-01T00:00:00Z"),
    );
    expect(report.text).toContain("予報を取得できなかったため、傘が必要かはわかりません。");
  });
  it("keeps a nil week distinct from an empty week", () => {
    expect(
      presentWeather({
        name: "x",
        day: 0,
        umbrella: "none",
        location: undefined,
        week: [],
        weekFromToday: false,
      }).text,
    ).toContain("天気を取得できませんでした");
    expect(
      presentWeather({
        name: "x",
        day: 0,
        umbrella: "none",
        location: undefined,
        week: undefined,
        weekFromToday: false,
      }).card,
    ).toBeUndefined();
  });
  it("adds the tomorrow prefix across a local day boundary", () => {
    const report = presentWeather({
      weather: {
        name: "x",
        weather: [sunny],
        main: { temp: 1, feelsLike: 1, humidity: 1 },
        wind: { speed: 1 },
        dt: Date.UTC(2025, 0, 1, 0) / 1000,
      },
      forecast: {
        city: { name: "", timezone: undefined },
        list: [
          {
            dt: Date.UTC(2025, 0, 1, 15) / 1000,
            main: { temp: 1 },
            pop: 0.5,
            weather: [{ id: 500, description: "雨", icon: "10n" }],
          },
        ],
      },
      name: "x",
      day: 0,
      umbrella: "none",
      location: undefined,
      week: undefined,
      weekFromToday: false,
    });
    expect(report.text).toContain("明日の0時ごろから雨の見込みです。");
  });
});
describe("weather interactor", () => {
  it("uses current weather and requests eight entries when conditions exist", async () => {
    const calls: number[] = [];
    const repo = repository(
      {
        name: "API",
        weather: [sunny],
        main: { temp: 20, feelsLike: 20, humidity: 50 },
        wind: { speed: 1 },
        dt: 1,
      },
      { city: { name: "", timezone: undefined }, list: [] },
    );
    const wrapped: WeatherRepository = {
      getCurrentWeather: (...args) => repo.getCurrentWeather(...args),
      getForecast: async (_lat, _lon, count) => {
        calls.push(count);
        return repo.getForecast("", "", count);
      },
    };
    await getWeatherReport(baseInput, wrapped, () => new Date("2025-01-01T00:00:00Z"));
    expect(calls).toEqual([8]);
  });
  it("fetches 40 and returns five future local dates for a week", async () => {
    const entries = Array.from({ length: 40 }, (_, i) => ({
      dt: Date.UTC(2025, 0, 1, 24 + i * 3) / 1000,
      main: { temp: 1 },
      pop: 0,
      weather: [sunny],
    }));
    const calls: number[] = [];
    const repo: WeatherRepository = {
      getCurrentWeather: async () => undefined,
      getForecast: async (_a, _b, count) => {
        calls.push(count);
        return { city: { name: "X", timezone: 0 }, list: entries };
      },
    };
    const report = await getWeatherReport(
      { ...baseInput, week: true, localDate: true },
      repo,
      () => new Date("2025-01-01T23:00:00Z"),
    );
    expect(calls).toEqual([40]);
    expect(report.card?.days).toHaveLength(5);
    expect(report.card?.days[0]?.date).toBe("1/2（木）");
  });
});
