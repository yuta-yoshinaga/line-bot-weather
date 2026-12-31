import { roundGo } from "./goMath";
import type { WeatherInput } from "./postback";
import type { WeatherOutput, WeatherReport } from "./report";
import { type Forecast, isRainOrSnow, type Weather, type WeatherRepository } from "./weather";
import { presentWeather } from "./weatherPresenter";

const JST = 9 * 60 * 60;
export async function getWeatherReport(
  input: WeatherInput,
  repository: WeatherRepository,
  now: () => Date,
): Promise<WeatherReport> {
  if (input.week) return getWeekWeather(input, repository, now);
  if (input.day >= 1 && input.day <= 4) return getDayWeather(input, repository, now);
  const weather = await repository.getCurrentWeather(input.lat, input.lon);
  let name = "";
  let forecast: Forecast | undefined;
  let umbrella: WeatherOutput["umbrella"] = "none";
  if (weather !== undefined) {
    name = input.name || weather.name;
    if (weather.weather.length > 0) forecast = await repository.getForecast(input.lat, input.lon, 8);
  }
  if (input.umbrella && weather !== undefined && weather.weather.length > 0)
    umbrella = umbrellaAdvice(weather.weather, forecast);
  return presentWeather({
    weather,
    forecast,
    name,
    day: input.day,
    umbrella,
    location: undefined,
    week: undefined,
    weekFromToday: false,
  });
}
async function getWeekWeather(
  input: WeatherInput,
  repository: WeatherRepository,
  now: () => Date,
): Promise<WeatherReport> {
  const forecast = await repository.getForecast(input.lat, input.lon, 40);
  const location = input.localDate && forecast?.city.timezone !== undefined ? forecast.city.timezone : JST;
  let name = input.name;
  if (name === "" && forecast !== undefined) name = forecast.city.name;
  if (name === "") name = "送信された場所";
  const week: Forecast[] = [];
  let weekFromToday = false;
  const currentTime = now();
  // 夜は今日の予報が残っていないので、明日から数えて 5 日分にする
  for (let day = 0; day <= 5 && week.length < 5; day += 1) {
    const daily = dayForecast(forecast, currentTime, day, location);
    if (daily !== undefined) {
      week.push(daily);
      if (week.length === 1 && day === 0) weekFromToday = true;
    }
  }
  return presentWeather({ name, day: input.day, umbrella: "none", location, week, weekFromToday });
}
async function getDayWeather(
  input: WeatherInput,
  repository: WeatherRepository,
  now: () => Date,
): Promise<WeatherReport> {
  // 0 時に聞かれても対象日の 21 時まで届く件数。無料の予報は 40 件まで。
  const forecast = await repository.getForecast(input.lat, input.lon, 8 * (input.day + 1));
  const location = input.localDate && forecast?.city.timezone !== undefined ? forecast.city.timezone : JST;
  let name = input.name;
  if (name === "" && forecast !== undefined) name = forecast.city.name;
  if (name === "") name = "送信された場所";
  const daily = dayForecast(forecast, now(), input.day, location);
  const umbrella = input.umbrella && daily !== undefined ? umbrellaAdvice(undefined, daily) : "none";
  return presentWeather({
    name,
    day: input.day,
    umbrella,
    forecast: daily,
    location: input.localDate ? location : undefined,
    week: undefined,
    weekFromToday: false,
  });
}
function dayForecast(
  forecast: Forecast | undefined,
  at: Date,
  day: number,
  offset: number,
): Forecast | undefined {
  if (forecast === undefined || forecast.list.length === 0) return undefined;
  const local = new Date(at.getTime() + offset * 1000);
  const start =
    Date.UTC(local.getUTCFullYear(), local.getUTCMonth(), local.getUTCDate() + day) - offset * 1000;
  const end =
    Date.UTC(local.getUTCFullYear(), local.getUTCMonth(), local.getUTCDate() + day + 1) - offset * 1000;
  const entries = forecast.list.filter((entry) => entry.dt * 1000 >= start && entry.dt * 1000 < end);
  return entries.length === 0 ? undefined : { city: forecast.city, list: entries };
}
function umbrellaAdvice(
  weather: Weather[] | undefined,
  forecast: Forecast | undefined,
): WeatherOutput["umbrella"] {
  if (weather?.some(isRainOrSnow)) return "needed";
  if (forecast === undefined || forecast.list.length === 0) return "unknown";
  let maxPop = 0;
  let rainOrSnow = false;
  for (const entry of forecast.list) {
    maxPop = Math.max(maxPop, entry.pop);
    for (const condition of entry.weather) rainOrSnow = rainOrSnow || isRainOrSnow(condition);
  }
  let pop = roundGo(maxPop * 100);
  if (rainOrSnow && pop < 30) pop = 30;
  if (pop >= 50) return "needed";
  if (pop >= 30) return "folding";
  return "notNeeded";
}
