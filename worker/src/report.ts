import type { CurrentWeather, Forecast } from "./weather";
export type UmbrellaAdvice = "none" | "notNeeded" | "folding" | "needed" | "unknown";
export type WeatherKind =
  "unknown" | "thunder" | "rain" | "snow" | "fog" | "sunny" | "clearNight" | "partlyCloudy" | "cloudy";
export interface WeatherOutput {
  weather?: CurrentWeather;
  forecast?: Forecast;
  name: string;
  day: number;
  umbrella: UmbrellaAdvice;
  location: number | undefined;
  week: Forecast[] | undefined;
  weekFromToday: boolean;
}
export interface WeatherReport {
  text: string;
  card: WeatherCard | undefined;
}
export interface WeatherCard {
  title: string;
  place: string;
  answer: string;
  umbrella: UmbrellaAdvice;
  kind: WeatherKind;
  condition: string;
  temp: string;
  details: CardItem[];
  forecast: CardItem[];
  forecastTitle: string;
  hours: HourForecast[];
  note: string;
  days: DayForecast[];
}
export interface HourForecast {
  time: string;
  kind: WeatherKind;
  temp: string;
  pop: string;
}
export interface DayForecast {
  date: string;
  kind: WeatherKind;
  high: string;
  low: string;
  pop: string;
}
export interface CardItem {
  label: string;
  value: string;
}
