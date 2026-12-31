import { formatFloat, parseFloatGo } from "./postback";
import type { CurrentWeather, Forecast, WeatherRepository } from "./weather";

const TTL = 5 * 60 * 1000;
const MAX = 200;
type CacheValue = CurrentWeather | Forecast;
interface Entry {
  value: CacheValue;
  expires: number;
  created: number;
}
export class WeatherCache {
  private readonly entries = new Map<string, Entry>();
  constructor(private readonly now: () => Date) {}
  wrap(next: WeatherRepository): WeatherRepository {
    const cached = async <T extends CacheValue>(
      key: string,
      fetch: () => Promise<T | undefined>,
      valid: (value: CacheValue | undefined) => value is T,
    ): Promise<T | undefined> => {
      const now = this.now().getTime();
      const hit = this.entries.get(key);
      if (hit !== undefined && now < hit.expires && valid(hit.value)) return hit.value;
      this.entries.delete(key);
      const value = await fetch();
      if (!valid(value)) return value;
      const created = this.now().getTime();
      for (const [entryKey, entry] of this.entries)
        if (created >= entry.expires) this.entries.delete(entryKey);
      if (this.entries.size >= MAX) {
        let oldestKey: string | undefined;
        let oldest = Infinity;
        for (const [entryKey, entry] of this.entries)
          if (entry.created < oldest) {
            oldest = entry.created;
            oldestKey = entryKey;
          }
        if (oldestKey !== undefined) this.entries.delete(oldestKey);
      }
      this.entries.set(key, { value, expires: created + TTL, created });
      return value;
    };
    return {
      getCurrentWeather: async (lat, lon) => {
        const roundedLat = roundCoordinate(lat);
        const roundedLon = roundCoordinate(lon);
        return cached(
          `current:${roundedLat}:${roundedLon}`,
          () => next.getCurrentWeather(roundedLat, roundedLon),
          (v): v is CurrentWeather => v !== undefined && "weather" in v && v.weather.length > 0,
        );
      },
      getForecast: async (lat, lon, count) => {
        const roundedLat = roundCoordinate(lat);
        const roundedLon = roundCoordinate(lon);
        const forecast = await cached(
          `forecast:${roundedLat}:${roundedLon}`,
          () => next.getForecast(roundedLat, roundedLon, 40),
          (v): v is Forecast => v !== undefined && "list" in v && v.list.length > 0,
        );
        if (forecast === undefined || count <= 0 || forecast.list.length <= count) return forecast;
        return { city: forecast.city, list: forecast.list.slice(0, count) };
      },
    };
  }
}
function roundCoordinate(value: string): string {
  const n = parseFloatGo(value);
  if (n === undefined || !Number.isFinite(n)) return value;
  return formatFloat(n);
}
