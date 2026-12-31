import { roundGo } from "./goMath";
import type {
  DayForecast,
  UmbrellaAdvice,
  WeatherCard,
  WeatherKind,
  WeatherOutput,
  WeatherReport,
} from "./report";
import type { CurrentWeather, Forecast, ForecastEntry, Weather } from "./weather";

const unavailable = "天気を取得できませんでした。時間をおいてお試しください。";
const JST = 9 * 60 * 60;
export function presentWeather(output: WeatherOutput): WeatherReport {
  return { text: weatherText(output), card: weatherCard(output) };
}
function weatherText(output: WeatherOutput): string {
  if (output.week !== undefined) return weekText(output);
  if (output.day >= 1 && output.day <= 4) {
    if (!hasForecast(output)) return unavailable;
    const text = dayText(output);
    const note = precipitationNote(output.forecast.list, output.location ?? JST, undefined, false);
    return note === "" ? text : `${text}\n${note}`;
  }
  if (!validate(output)) return unavailable;
  const weather = output.weather;
  const currentText = `${output.name}の現在の天気は${weather.weather[0]?.description ?? ""}、気温は${formatTemp(weather.main.temp)}°（体感${formatTemp(weather.main.feelsLike)}°）、湿度${weather.main.humidity}%、風速${formatTemp(weather.wind.speed)}m/sです。`;
  if (output.forecast === undefined || output.forecast.list.length === 0)
    return output.umbrella === "none" ? currentText : `${umbrellaText(output.umbrella)}\n${currentText}`;
  // 予報は次の3時間から始まるので、今の気温も範囲に含める
  const location = hourlyLocation(output.forecast, output.location);
  let [maxTemp, minTemp, maxPop] = forecastValues(output.forecast.list, location);
  maxTemp = Math.max(maxTemp, weather.main.temp);
  minTemp = Math.min(minTemp, weather.main.temp);
  let result = `${currentText}\n${forecastSummary("これから24時間の", maxTemp, minTemp, maxPop)}`;
  if (output.umbrella !== "none") result = `${umbrellaText(output.umbrella)}\n${result}`;
  const note = precipitationNote(output.forecast.list, location, weather, true);
  if (note !== "") result += `\n${note}`;
  return result;
}
function weekText(output: WeatherOutput): string {
  if ((output.week?.length ?? 0) === 0) return unavailable;
  const lines = [`${output.name}の5日間の天気です。`];
  for (const [index, day] of weekForecastDays(output.week ?? [], output.location ?? JST).entries()) {
    let line = index === 0 && output.weekFromToday ? "今日これから" : day.values.date;
    if (day.description !== "") line += ` ${day.description}`;
    line += ` 最高${day.values.high} 最低${day.values.low} 降水${day.values.pop}`;
    lines.push(line);
  }
  return lines.length === 1 ? unavailable : lines.join("\n");
}
function dayText(output: WeatherOutput): string {
  if (!hasForecast(output)) return unavailable;
  const forecast = output.forecast;
  const location = output.location ?? JST;
  const [maxTemp, minTemp, maxPop, daytime] = forecastValues(forecast.list, location);
  let dayName = "明日";
  if (output.day >= 2) {
    dayName = output.day === 2 ? "明後日" : `${output.day}日後`;
    const at = localDate(forecast.list[0]?.dt ?? 0, location);
    dayName += `（${at.getUTCMonth() + 1}月${at.getUTCDate()}日）`;
  }
  let text = `${dayName}の${output.name}の`;
  if (daytime !== undefined) text += `昼の天気は${daytime.weather[0]?.description ?? ""}、`;
  text += forecastSummary("", maxTemp, minTemp, maxPop);
  if (output.umbrella !== "none") text = `${umbrellaText(output.umbrella)}\n${text}`;
  return text;
}
function weatherCard(output: WeatherOutput): WeatherCard | undefined {
  if (output.week !== undefined) return weatherWeekCard(output);
  const card: WeatherCard = {
    title: "",
    place: output.name,
    answer: output.umbrella === "none" ? "" : umbrellaText(output.umbrella),
    umbrella: output.umbrella,
    kind: "unknown",
    condition: "",
    temp: "",
    details: [],
    forecast: [],
    forecastTitle: "",
    hours: [],
    note: "",
    days: [],
  };
  const location = output.location ?? JST;
  if (output.day >= 1 && output.day <= 4) {
    if (!hasForecast(output)) return undefined;
    const at = localDate(output.forecast.list[0]?.dt ?? 0, location);
    const labels = ["", "明日", "明後日", "3日後", "4日後"];
    card.title = `${labels[output.day] ?? ""} ${formatForecastDate(at)}`;
    const [maxTemp, minTemp, maxPop, daytime] = forecastValues(output.forecast.list, location);
    if (daytime !== undefined) {
      card.condition = daytime.weather[0]?.description ?? "";
      card.kind = weatherKind(daytime.weather[0] ?? emptyWeather);
    }
    card.forecast = [
      { label: "最高", value: `${formatTemp(maxTemp)}°` },
      { label: "最低", value: `${formatTemp(minTemp)}°` },
      { label: "降水確率", value: `${roundedPop(maxPop)}%` },
    ];
    card.hours = hourlyForecasts(output.forecast.list, location, false);
    card.note = precipitationNote(output.forecast.list, location, undefined, false);
    return card;
  }
  if (!validate(output)) return undefined;
  const weather = output.weather;
  const current = weather.weather[0] ?? emptyWeather;
  card.title = "今の天気";
  card.kind = weatherKind(current);
  card.condition = current.description;
  card.temp = `${formatTemp(weather.main.temp)}°`;
  card.details = [
    { label: "体感", value: `${formatTemp(weather.main.feelsLike)}°` },
    { label: "湿度", value: `${weather.main.humidity}%` },
    { label: "風速", value: `${formatTemp(weather.wind.speed)}m/s` },
  ];
  if (output.forecast !== undefined && output.forecast.list.length > 0) {
    let [maxTemp, minTemp, maxPop] = forecastValues(output.forecast.list, location);
    maxTemp = Math.max(maxTemp, weather.main.temp);
    minTemp = Math.min(minTemp, weather.main.temp);
    card.forecastTitle = "これから24時間";
    card.forecast = [
      { label: "最高", value: `${formatTemp(maxTemp)}°` },
      { label: "最低", value: `${formatTemp(minTemp)}°` },
      { label: "降水確率", value: `${roundedPop(maxPop)}%` },
    ];
    const forecastLocation = hourlyLocation(output.forecast, output.location);
    card.hours = hourlyForecasts(output.forecast.list, forecastLocation, true);
    card.note = precipitationNote(output.forecast.list, forecastLocation, weather, true);
  }
  return card;
}
interface WeekDayValues {
  values: DayForecast;
  description: string;
  kind: WeatherKind;
}
function weatherWeekCard(output: WeatherOutput): WeatherCard | undefined {
  const days = weekForecastDays(output.week ?? [], output.location ?? JST);
  if (days.length === 0) return undefined;
  const card: WeatherCard = {
    title: "5日間の天気",
    place: output.name,
    answer: "",
    umbrella: output.umbrella,
    kind: "unknown",
    condition: "",
    temp: "",
    details: [],
    forecast: [],
    forecastTitle: "",
    hours: [],
    note: "",
    days: [],
  };
  for (const [index, day] of days.entries())
    card.days.push({
      ...day.values,
      date: index === 0 && output.weekFromToday ? "今日これから" : day.values.date,
      kind: day.kind,
    });
  return card;
}
function weekForecastDays(week: Forecast[], location: number): WeekDayValues[] {
  const days: WeekDayValues[] = [];
  for (const forecast of week) {
    if (forecast.list.length === 0) continue;
    const [maxTemp, minTemp, maxPop, daytime] = forecastValues(forecast.list, location);
    const at = localDate(forecast.list[0]?.dt ?? 0, location);
    const day: WeekDayValues = {
      values: {
        date: formatForecastDate(at),
        kind: "unknown",
        high: `${formatTemp(maxTemp)}°`,
        low: `${formatTemp(minTemp)}°`,
        pop: `${roundedPop(maxPop)}%`,
      },
      description: "",
      kind: "unknown",
    };
    if (daytime !== undefined) {
      day.description = daytime.weather[0]?.description ?? "";
      day.kind = weatherKind(daytime.weather[0] ?? emptyWeather);
    }
    days.push(day);
  }
  return days;
}
function formatForecastDate(at: Date): string {
  return `${at.getUTCMonth() + 1}/${at.getUTCDate()}（${["日", "月", "火", "水", "木", "金", "土"][at.getUTCDay()] ?? ""}）`;
}
function weatherKind(weather: Weather): WeatherKind {
  if (weather.id >= 200 && weather.id <= 299) return "thunder";
  if (weather.id >= 300 && weather.id <= 599) return "rain";
  if (weather.id >= 600 && weather.id <= 699) return "snow";
  if (weather.id >= 700 && weather.id <= 799) return "fog";
  if (weather.id === 800 && weather.icon.length > 0 && weather.icon.at(-1) === "n") return "clearNight";
  if (weather.id === 800) return "sunny";
  if (weather.id === 801 || weather.id === 802) return "partlyCloudy";
  if (weather.id === 803 || weather.id === 804) return "cloudy";
  return "unknown";
}
function forecastValues(
  entries: ForecastEntry[],
  location: number,
): [number, number, number, ForecastEntry | undefined] {
  const first = entries[0];
  if (first === undefined) return [0, 0, 0, undefined];
  let maxTemp = first.main.temp;
  let minTemp = first.main.temp;
  let maxPop = 0;
  let daytime: ForecastEntry | undefined;
  let dayDistance = Infinity;
  for (const entry of entries) {
    maxTemp = Math.max(maxTemp, entry.main.temp);
    minTemp = Math.min(minTemp, entry.main.temp);
    maxPop = Math.max(maxPop, entry.pop);
    if (entry.weather.length === 0) continue;
    const at = localDate(entry.dt, location);
    const distance = Math.abs(
      at.getTime() - Date.UTC(at.getUTCFullYear(), at.getUTCMonth(), at.getUTCDate(), 12),
    );
    if (daytime === undefined || distance < dayDistance) {
      daytime = entry;
      dayDistance = distance;
    }
  }
  return [maxTemp, minTemp, maxPop, daytime];
}
function forecastSummary(period: string, maxTemp: number, minTemp: number, maxPop: number): string {
  return `${period}最高気温は${formatTemp(maxTemp)}°、最低気温は${formatTemp(minTemp)}°、降水確率は最大${roundedPop(maxPop)}%です。`;
}
function roundedPop(pop: number): number {
  return roundGo(pop * 100);
}
function umbrellaText(advice: UmbrellaAdvice): string {
  if (advice === "needed") return "傘を持っていくのがおすすめです。";
  if (advice === "folding") return "折りたたみ傘があると安心です。";
  if (advice === "notNeeded") return "傘はなくても大丈夫そうです。";
  if (advice === "unknown") return "予報を取得できなかったため、傘が必要かはわかりません。";
  return "";
}
function formatTemp(temp: number): string {
  return String(roundGo(temp));
}
function validate(output: WeatherOutput): output is WeatherOutput & { weather: CurrentWeather } {
  return output.weather !== undefined && output.weather.weather.length > 0;
}
function hasForecast(output: WeatherOutput): output is WeatherOutput & { forecast: Forecast } {
  return output.forecast !== undefined && output.forecast.list.length > 0;
}
const emptyWeather: Weather = { id: 0, description: "", icon: "" };
function hourlyLocation(forecast: Forecast, location: number | undefined): number {
  return forecast.city.timezone ?? location ?? JST;
}
function hourlyForecasts(entries: ForecastEntry[], location: number, current: boolean): WeatherCard["hours"] {
  const hours: WeatherCard["hours"] = [];
  for (const entry of entries) {
    if (entry.dt === 0 || entry.weather.length === 0) continue;
    const at = localDate(entry.dt, location);
    if (!current && at.getUTCHours() < 6) continue;
    hours.push({
      time: `${at.getUTCHours()}時`,
      kind: weatherKind(entry.weather[0] ?? emptyWeather),
      temp: `${formatTemp(entry.main.temp)}°`,
      pop: `${roundedPop(entry.pop)}%`,
    });
    if (current && hours.length === 6) break;
  }
  return hours;
}
function precipitationNote(
  entries: ForecastEntry[],
  location: number,
  currentWeather: CurrentWeather | undefined,
  current: boolean,
): string {
  if (current && currentWeather !== undefined && rainOrSnow(currentWeather.weather) !== "") return "";
  let observed: Date | undefined;
  if (current && currentWeather !== undefined && currentWeather.dt !== 0)
    observed = localDate(currentWeather.dt, location);
  for (const entry of entries) {
    const kind = rainOrSnow(entry.weather);
    if (entry.dt === 0 || kind === "" || roundedPop(entry.pop) < 30) continue;
    const at = localDate(entry.dt, location);
    const likelihood = roundedPop(entry.pop) < 50 ? "の可能性があります。" : "の見込みです。";
    let prefix = "";
    if (observed !== undefined) {
      const tomorrow = new Date(
        Date.UTC(observed.getUTCFullYear(), observed.getUTCMonth(), observed.getUTCDate() + 1),
      );
      if (
        at.getUTCFullYear() === tomorrow.getUTCFullYear() &&
        at.getUTCMonth() === tomorrow.getUTCMonth() &&
        at.getUTCDate() === tomorrow.getUTCDate()
      )
        prefix = "明日の";
    }
    return `${prefix}${at.getUTCHours()}時ごろから${kind}${likelihood}`;
  }
  return "";
}
function rainOrSnow(conditions: Weather[]): string {
  for (const condition of conditions)
    if (condition.id >= 200 && condition.id <= 699) return condition.id >= 600 ? "雪" : "雨";
  return "";
}
function localDate(seconds: number, offset: number): Date {
  return new Date(seconds * 1000 + offset * 1000);
}
