import { describe, expect, it, vi } from "vitest";
import { createOpenWeatherMap } from "../src/openWeatherMap";
import type { WeatherRepository } from "../src/weather";
import { WeatherCache } from "../src/weatherCache";

function api(body: string, status = 200) {
  const calls: { url: string; init?: RequestInit }[] = [];
  const fetch: typeof globalThis.fetch = async (input, init) => {
    calls.push({ url: String(input), init });
    return new Response(body, { status });
  };
  return {
    repo: createOpenWeatherMap({
      fetch,
      weatherURL: "https://api.example/data/weather/",
      appid: "secret-key",
    }),
    calls,
  };
}
describe("OpenWeatherMap API", () => {
  it("parses omitted, null and timezone zero fields", async () => {
    expect(
      await api('{"city":{"name":null,"timezone":0},"list":[null]}').repo.getForecast("", "", 0),
    ).toEqual({ city: { name: "", timezone: 0 }, list: [{ dt: 0, main: { temp: 0 }, pop: 0, weather: [] }] });
    expect(await api("null").repo.getForecast("", "", 0)).toEqual({
      city: { name: "", timezone: undefined },
      list: [],
    });
  });
  it.each(["{bad", '{"main":{"temp":"1"}}', '{"weather":{}}', '{"dt":1.5}'])(
    "rejects invalid JSON shapes %s",
    async (body) => {
      expect(await api(body).repo.getCurrentWeather("1", "2")).toBeUndefined();
    },
  );
  it("derives the forecast URL, sets timeout and excludes URL and key from logs", async () => {
    const log = vi.spyOn(console, "log").mockImplementation(() => undefined);
    const { repo, calls } = api("{}");
    await repo.getForecast("1", "2", 8);
    expect(calls[0]?.url).toContain("/data/forecast?");
    expect(calls[0]?.init?.signal).toBeInstanceOf(AbortSignal);
    expect(log.mock.calls.flat().join(" ")).not.toContain("secret-key");
    expect(log.mock.calls.flat().join(" ")).not.toContain("https://api.example");
    log.mockRestore();
  });
  it("rejects a non-final weather URL", async () => {
    let count = 0;
    const repo = createOpenWeatherMap({
      fetch: async () => {
        count += 1;
        return new Response("{}");
      },
      weatherURL: "https://api.example/weather/other",
      appid: "x",
    });
    expect(await repo.getForecast("", "", 1)).toBeUndefined();
    expect(count).toBe(0);
  });
});
describe("weather cache", () => {
  it("expires at five minutes and shares entries across wrappers", async () => {
    let time = 0;
    let count = 0;
    const next: WeatherRepository = {
      getCurrentWeather: async () => {
        count += 1;
        return {
          name: "x",
          weather: [{ id: 800, description: "", icon: "" }],
          main: { temp: 1, feelsLike: 1, humidity: 1 },
          wind: { speed: 1 },
          dt: 1,
        };
      },
      getForecast: async () => undefined,
    };
    const cache = new WeatherCache(() => new Date(time));
    const a = cache.wrap(next);
    const b = cache.wrap(next);
    await a.getCurrentWeather("1", "2");
    await b.getCurrentWeather("1", "2");
    expect(count).toBe(1);
    time = 300_000;
    await b.getCurrentWeather("1", "2");
    expect(count).toBe(2);
  });
  it("does not cache failures, evicts beyond 200 and preserves full forecasts", async () => {
    let calls = 0;
    let fail = true;
    const next: WeatherRepository = {
      getCurrentWeather: async () => {
        calls += 1;
        if (fail) return undefined;
        return {
          name: "x",
          weather: [{ id: 800, description: "", icon: "" }],
          main: { temp: 0, feelsLike: 0, humidity: 0 },
          wind: { speed: 0 },
          dt: 0,
        };
      },
      getForecast: async () => ({
        city: { name: "", timezone: undefined },
        list: Array.from({ length: 40 }, (_, i) => ({ dt: i, main: { temp: i }, pop: 0, weather: [] })),
      }),
    };
    const wrapped = new WeatherCache(() => new Date(0)).wrap(next);
    await wrapped.getCurrentWeather("fail", "0");
    await wrapped.getCurrentWeather("fail", "0");
    expect(calls).toBe(2);
    fail = false;
    for (let i = 0; i < 201; i += 1) await wrapped.getCurrentWeather(String(i), "0");
    const before = calls;
    await wrapped.getCurrentWeather("0", "0");
    expect(calls).toBe(before + 1);
    const short = await wrapped.getForecast("1", "2", 8);
    expect(short?.list).toHaveLength(8);
    const full = await wrapped.getForecast("1", "2", 40);
    expect(full?.list[8]?.dt).toBe(8);
  });
});
