import type { CurrentWeather, Forecast, ForecastEntry, Weather, WeatherRepository } from "./weather";

export function createOpenWeatherMap(options: {
  fetch: typeof fetch;
  weatherURL: string;
  appid: string;
}): WeatherRepository {
  const request = async (url: string): Promise<Response | undefined> => {
    try {
      const response = await ((...args: Parameters<typeof fetch>) => options.fetch(...args))(url, {
        signal: AbortSignal.timeout(5000),
      });
      console.log("OpenWeatherMap status:", response.status);
      return response;
    } catch (error) {
      console.log("HTTP GET error:", errorName(error));
      return undefined;
    }
  };
  const json = async (url: string): Promise<unknown | undefined> => {
    const response = await request(url);
    if (response === undefined) return undefined;
    if (response.status !== 200) {
      await response.body?.cancel().catch(() => {});
      return undefined;
    }
    try {
      return JSON.parse(await response.text()) as unknown;
    } catch (error) {
      console.log("JSON parse error:", errorName(error));
      return undefined;
    }
  };
  const query = (lat: string, lon: string, count: number): string => {
    const values = new URLSearchParams();
    if (lat !== "") values.set("lat", lat);
    if (lon !== "") values.set("lon", lon);
    values.set("appid", options.appid);
    values.set("lang", "ja");
    values.set("units", "metric");
    if (count > 0) values.set("cnt", String(count));
    return values.toString();
  };
  const get = async (base: string, lat: string, lon: string, count: number): Promise<unknown | undefined> =>
    json(`${base}?${query(lat, lon, count)}`);
  return {
    getCurrentWeather: async (lat, lon) => {
      const value = await get(options.weatherURL, lat, lon, 0);
      if (value === undefined) return undefined;
      try {
        return parseCurrent(value);
      } catch {
        console.log("JSON type error");
        return undefined;
      }
    },
    getForecast: async (lat, lon, count) => {
      let parsed: URL;
      try {
        parsed = new URL(options.weatherURL);
      } catch {
        return undefined;
      }
      const parts = parsed.pathname.replace(/\/$/u, "").split("/");
      if (parts.at(-1) !== "weather") {
        console.log("Forecast skipped: WEATHER_URL does not end in /weather");
        return undefined;
      }
      parts[parts.length - 1] = "forecast";
      parsed.pathname = parts.join("/");
      const value = await get(parsed.toString(), lat, lon, count);
      if (value === undefined) return undefined;
      try {
        return parseForecast(value);
      } catch {
        console.log("JSON type error");
        return undefined;
      }
    },
  };
}
function errorName(error: unknown): string {
  return error instanceof Error ? error.name : "Error";
}
function object(value: unknown): Record<string, unknown> | undefined {
  if (value === null || value === undefined) return undefined;
  if (typeof value !== "object" || Array.isArray(value)) throw new TypeError();
  return value as Record<string, unknown>;
}
function number(value: unknown, integer = false): number {
  if (value === undefined || value === null) return 0;
  if (typeof value !== "number" || (integer && !Number.isInteger(value))) throw new TypeError();
  return value;
}
function string(value: unknown): string {
  if (value === undefined || value === null) return "";
  if (typeof value !== "string") throw new TypeError();
  return value;
}
function list(value: unknown, parse: (value: unknown) => Weather): Weather[] {
  if (value === undefined || value === null) return [];
  if (!Array.isArray(value)) throw new TypeError();
  return value.map(parse);
}
function parseWeather(value: unknown): Weather {
  const source = object(value);
  return {
    id: number(source?.id, true),
    description: string(source?.description),
    icon: string(source?.icon),
  };
}
function parseCurrent(value: unknown): CurrentWeather {
  const source = object(value);
  const main = object(source?.main);
  const wind = object(source?.wind);
  return {
    weather: list(source?.weather, parseWeather),
    main: {
      temp: number(main?.temp),
      feelsLike: number(main?.feels_like),
      humidity: number(main?.humidity, true),
    },
    wind: { speed: number(wind?.speed) },
    dt: number(source?.dt, true),
    name: string(source?.name),
  };
}
function parseEntry(value: unknown): ForecastEntry {
  const source = object(value);
  const main = object(source?.main);
  return {
    dt: number(source?.dt, true),
    main: { temp: number(main?.temp) },
    pop: number(source?.pop),
    weather: list(source?.weather, parseWeather),
  };
}
function parseForecast(value: unknown): Forecast {
  const source = object(value);
  const city = object(source?.city);
  let timezone: number | undefined;
  if (city?.timezone !== undefined && city.timezone !== null) timezone = number(city.timezone, true);
  const sourceList = source?.list;
  if (sourceList !== undefined && sourceList !== null && !Array.isArray(sourceList)) throw new TypeError();
  return {
    city: { name: string(city?.name), timezone },
    list: Array.isArray(sourceList) ? sourceList.map(parseEntry) : [],
  };
}
