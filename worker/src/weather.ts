export interface Weather {
  id: number;
  description: string;
  icon: string;
}
export interface CurrentWeather {
  weather: Weather[];
  main: { temp: number; feelsLike: number; humidity: number };
  wind: { speed: number };
  dt: number;
  name: string;
}
export interface Forecast {
  city: { name: string; timezone: number | undefined };
  list: ForecastEntry[];
}
export interface ForecastEntry {
  dt: number;
  main: { temp: number };
  pop: number;
  weather: Weather[];
}
export interface WeatherRepository {
  getCurrentWeather(lat: string, lon: string): Promise<CurrentWeather | undefined>;
  getForecast(lat: string, lon: string, count: number): Promise<Forecast | undefined>;
}
export function isRainOrSnow(weather: Weather): boolean {
  return weather.id >= 200 && weather.id <= 699;
}
