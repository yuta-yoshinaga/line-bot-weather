import { encode, get, parseQuery, type QueryValues, set } from "./goQuery";
import { cities, prefectures } from "./places";

export interface WeatherInput {
  name: string;
  lat: string;
  lon: string;
  day: number;
  umbrella: boolean;
  localDate: boolean;
  week: boolean;
}
const allPlaces = [...prefectures, ...cities];
export function makeLocationPostback(lat: string, lon: string, day: number, umbrella: boolean): string {
  if (day < 0 || day > 4) return "";
  return makeLocationPostbackDay(lat, lon, String(day), umbrella);
}
export function makeLocationWeekPostback(lat: string, lon: string): string {
  return makeLocationPostbackDay(lat, lon, "week", false);
}
export function makeLocationPostbackDay(lat: string, lon: string, day: string, umbrella: boolean): string {
  const values: QueryValues = new Map();
  set(values, "v", "1");
  set(values, "lat", formatFloat(parseFloatGo(lat) ?? 0));
  set(values, "lon", formatFloat(parseFloatGo(lon) ?? 0));
  set(values, "day", day);
  set(values, "umbrella", umbrella ? "1" : "0");
  return encode(values);
}
export function parseLocationPostback(data: string): WeatherInput | undefined {
  const values = parseQuery(data);
  if (
    values === undefined ||
    values.size !== 5 ||
    [...values.values()].some((value) => value.length !== 1) ||
    get(values, "v") !== "1"
  )
    return undefined;
  const lat = parseFloatGo(get(values, "lat"));
  const lon = parseFloatGo(get(values, "lon"));
  const [day, week] = parsePostbackDay(get(values, "day"));
  const umbrella = parseAtoi(get(values, "umbrella"));
  if (
    lat === undefined ||
    lon === undefined ||
    day === undefined ||
    umbrella === undefined ||
    !Number.isFinite(lat) ||
    !Number.isFinite(lon) ||
    lat < -90 ||
    lat > 90 ||
    lon < -180 ||
    lon > 180 ||
    day < 0 ||
    day > 4 ||
    (umbrella !== 0 && umbrella !== 1) ||
    (week && umbrella !== 0)
  )
    return undefined;
  return {
    name: "",
    lat: formatFloat(lat),
    lon: formatFloat(lon),
    day: week ? 0 : day,
    umbrella: umbrella === 1,
    localDate: true,
    week,
  };
}
export function makePlacePostback(name: string, day: number, umbrella: boolean): string {
  return day < 0 || day > 4 ? "" : makePlacePostbackDay(name, String(day), umbrella);
}
export function makePlaceWeekPostback(name: string): string {
  return makePlacePostbackDay(name, "week", false);
}
export function makePostback(inputs: WeatherInput[], isPlace: boolean, want: WeatherInput): string {
  const first = inputs[0];
  if (first === undefined) return "";
  if (inputs.length > 1) return makePlacePairPostback([first.name, inputs[1]?.name ?? ""], want);
  if (isPlace && want.week) return makePlaceWeekPostback(first.name);
  if (isPlace) return makePlacePostback(first.name, want.day, want.umbrella);
  if (want.week) return makeLocationWeekPostback(first.lat, first.lon);
  return makeLocationPostback(first.lat, first.lon, want.day, want.umbrella);
}
export function parsePostback(data: string): { inputs: WeatherInput[]; isPlace: boolean } | undefined {
  const pair = parsePlacePairPostback(data);
  if (pair !== undefined) return { inputs: pair, isPlace: true };
  const parsed = parseWeatherPostback(data);
  return parsed === undefined ? undefined : { inputs: [parsed.input], isPlace: parsed.isPlace };
}
export function makePlacePairPostback(names: string[], want: WeatherInput): string {
  const values: QueryValues = new Map([
    ["v", ["3"]],
    ["place", names],
    ["day", [String(want.day)]],
    ["umbrella", ["0"]],
  ]);
  if (want.week) set(values, "day", "week");
  else if (want.umbrella) set(values, "umbrella", "1");
  return encode(values);
}
export function parsePlacePairPostback(data: string): WeatherInput[] | undefined {
  const values = parseQuery(data);
  if (
    values === undefined ||
    get(values, "v") !== "3" ||
    values.get("v")?.length !== 1 ||
    values.get("place")?.length !== 2
  )
    return undefined;
  const inputs: WeatherInput[] = [];
  const names = values.get("place") ?? [];
  set(values, "v", "2");
  for (const name of names) {
    set(values, "place", name);
    const parsed = parseWeatherPostback(encode(values));
    if (parsed === undefined) return undefined;
    inputs.push(parsed.input);
  }
  return inputs;
}
export function makePlacePostbackDay(name: string, day: string, umbrella: boolean): string {
  return encode(
    new Map([
      ["v", ["2"]],
      ["place", [name]],
      ["day", [day]],
      ["umbrella", [umbrella ? "1" : "0"]],
    ]),
  );
}
export function parseWeatherPostback(data: string): { input: WeatherInput; isPlace: boolean } | undefined {
  const values = parseQuery(data);
  if (values === undefined) return undefined;
  if (get(values, "v") !== "2") {
    const input = parseLocationPostback(data);
    return input === undefined ? undefined : { input, isPlace: false };
  }
  if (
    values.size !== 4 ||
    values.get("v")?.length !== 1 ||
    values.get("place")?.length !== 1 ||
    values.get("day")?.length !== 1 ||
    values.get("umbrella")?.length !== 1
  )
    return undefined;
  const [day, week] = parsePostbackDay(get(values, "day"));
  const umbrella = parseAtoi(get(values, "umbrella"));
  if (
    day === undefined ||
    umbrella === undefined ||
    day < 0 ||
    day > 4 ||
    (umbrella !== 0 && umbrella !== 1) ||
    (week && umbrella !== 0)
  )
    return undefined;
  const name = get(values, "place");
  for (const candidate of allPlaces)
    if (candidate.name === name)
      return {
        input: {
          name: candidate.name,
          lat: candidate.lat,
          lon: candidate.lon,
          day,
          umbrella: umbrella === 1,
          localDate: false,
          week,
        },
        isPlace: true,
      };
  return undefined;
}
export function parsePostbackDay(value: string): [number, boolean] | [undefined, false] {
  if (value === "week") return [0, true];
  const day = parseAtoi(value);
  return day === undefined ? [undefined, false] : [day, false];
}
function parseAtoi(value: string): number | undefined {
  return /^[+-]?[0-9]+$/u.test(value) ? Number(value) : undefined;
}
export function parseFloatGo(value: string): number | undefined {
  if (/^[+-]?(?:Inf|Infinity)$/u.test(value)) return value.startsWith("-") ? -Infinity : Infinity;
  if (value === "NaN") return Number.NaN;
  const decimal =
    /^[+-]?(?:(?:[0-9](?:_?[0-9])*)(?:\.(?:[0-9](?:_?[0-9])*)?)?|\.[0-9](?:_?[0-9])*)(?:[eE][+-]?[0-9](?:_?[0-9])*)?$/u;
  if (decimal.test(value)) return Number(value.replaceAll("_", ""));
  const hex =
    /^([+-]?)0[xX]([0-9a-fA-F](?:_?[0-9a-fA-F])*(?:\.[0-9a-fA-F](?:_?[0-9a-fA-F])*)?|\.[0-9a-fA-F](?:_?[0-9a-fA-F])*)[pP]([+-]?[0-9](?:_?[0-9])*)$/u.exec(
      value,
    );
  if (hex === null) return undefined;
  const sign = hex[1] === "-" ? -1 : 1;
  const mantissa = (hex[2] ?? "0").replaceAll("_", "");
  const [whole = "0", fraction = ""] = mantissa.split(".");
  const fractionalValue = [...fraction].reduce(
    (sum, digit, index) => sum + Number.parseInt(digit, 16) / 16 ** (index + 1),
    0,
  );
  return (
    sign *
    (Number.parseInt(whole || "0", 16) + fractionalValue) *
    2 ** Number((hex[3] ?? "0").replaceAll("_", ""))
  );
}
export function formatFloat(value: number): string {
  if (Number.isNaN(value)) return "NaN";
  if (value === Infinity) return "+Inf";
  if (value === -Infinity) return "-Inf";
  const size = Math.abs(value);
  // ちょうど中間の値 (35.125 など) を、Go は偶数の側へ、toFixed は大きい側へ丸める
  const tie = Number.isInteger(size * 8) && (size * 100) % 1 === 0.5;
  const formatted = tie ? ((2 * Math.round(size * 50)) / 100).toFixed(2) : size.toFixed(2);
  return `${value < 0 || Object.is(value, -0) ? "-" : ""}${formatted}`;
}
