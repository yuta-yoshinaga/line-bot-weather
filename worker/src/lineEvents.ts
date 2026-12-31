import { parsePostback, type WeatherInput } from "./postback";
import {
  addRetryQuickReply,
  guidanceQuickReply,
  type QuickReply,
  weatherChoiceQuickReply,
  weatherQuickReply,
} from "./quickReplies";
import type { WeatherReport } from "./report";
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
import type { WeatherRepository } from "./weather";
import { weatherFlexMessage } from "./weatherCard";
import { getWeatherReport } from "./weatherInteractor";

const zeroToken = "00000000000000000000000000000000";
const usage =
  "地名（例: 大阪、横浜）か位置情報を送ると、その場所の天気をお知らせします。\n「明日の大阪」「大阪、傘いる？」のようにも聞けます。";
const unsupported =
  "お知らせできるのは、今日から4日後までの天気です。「明日」「明後日」「3日後」のように送ってください。";
export interface LineOptions {
  fetcher: typeof fetch;
  token: string;
  repository: WeatherRepository;
  now: () => Date;
}
function record(value: unknown): Record<string, unknown> | undefined {
  return typeof value === "object" && value !== null && !Array.isArray(value)
    ? (value as Record<string, unknown>)
    : undefined;
}
function string(value: unknown): string | undefined {
  return typeof value === "string" ? value : undefined;
}
function formatCoordinate(value: number): string {
  const raw = String(value);
  if (!/[eE]/u.test(raw)) return raw;
  const [coefficient = "0", exponentText = "0"] = raw.toLowerCase().split("e");
  const exponent = Number(exponentText);
  const negative = coefficient.startsWith("-");
  const digits = coefficient.replace(/^[+-]/u, "").replace(".", "");
  const decimalAt =
    (coefficient.replace(/^[+-]/u, "").indexOf(".") < 0
      ? digits.length
      : coefficient.replace(/^[+-]/u, "").indexOf(".")) + exponent;
  const expanded =
    decimalAt <= 0
      ? `0.${"0".repeat(-decimalAt)}${digits}`
      : decimalAt >= digits.length
        ? `${digits}${"0".repeat(decimalAt - digits.length)}`
        : `${digits.slice(0, decimalAt)}.${digits.slice(decimalAt)}`;
  return `${negative ? "-" : ""}${expanded}`;
}
function eventLog(kind: string, ok: boolean, redelivery: boolean): void {
  console.log(`LINE reply: kind=${kind} ok=${ok} redelivery=${redelivery}`);
}
function sourceGroup(source: unknown): boolean {
  const type = string(record(source)?.type);
  return type === "group" || type === "room";
}
function weatherLineReply(
  message: string,
  found: boolean,
  input: WeatherInput,
): { reply: string; get: boolean; kind: string } {
  message = stripURLs(message);
  if (!found) return { reply: usage, get: false, kind: "guidance" };
  const week = weekIntent(message);
  if (week.found) {
    const { day, supported } = findDay(week.without);
    if (!supported) return { reply: unsupported, get: false, kind: "unsupported-date" };
    if (week.direct || (day === 0 && !asksUmbrella(message))) {
      input.week = true;
      input.day = 0;
      input.umbrella = false;
      return { reply: "", get: true, kind: "week" };
    }
  }
  const { day, supported } = findDay(message);
  if (!supported) return { reply: unsupported, get: false, kind: "unsupported-date" };
  input.day = day;
  input.umbrella = asksUmbrella(message);
  return { reply: "", get: true, kind: day === 0 ? "now" : day === 1 ? "tomorrow" : `day${day}` };
}
function weatherReplyKind(inputs: WeatherInput[], isPlace: boolean): string {
  const prefix = inputs.length > 1 ? "pair-" : isPlace ? "place-" : "location-";
  const input = inputs[0];
  if (input === undefined) return `${prefix}now`;
  return (
    prefix +
    (input.week ? "week" : input.day === 0 ? "now" : input.day === 1 ? "tomorrow" : `day${input.day}`)
  );
}
async function sendReply(
  options: LineOptions,
  replyToken: string,
  messages: Record<string, unknown>[],
): Promise<{ status: number; detail: string; error: unknown }> {
  try {
    const fetcher = options.fetcher;
    const response = await fetcher("https://api.line.me/v2/bot/message/reply", {
      method: "POST",
      headers: { authorization: `Bearer ${options.token}`, "content-type": "application/json" },
      body: JSON.stringify({ replyToken, notificationDisabled: false, messages }),
      signal: AbortSignal.timeout(10000),
    });
    if (!response.ok) {
      let detail = "";
      try {
        const body: unknown = await response.json();
        detail = string(record(body)?.message) ?? "";
      } catch {
        // 本文が JSON でなくても、状態コードだけで送り直すかを決める
      }
      return { status: response.status, detail, error: new Error("LINE reply") };
    }
    // 送れた後なので、本文を捨てるのに失敗しても返信の失敗とはしない
    await response.body?.cancel().catch(() => {});
    return { status: 0, detail: "", error: undefined };
  } catch (error) {
    return { status: 0, detail: "", error };
  }
}
function reportMessages(
  reports: WeatherReport[],
  useCards: boolean,
  quickReply: QuickReply,
): { messages: Record<string, unknown>[]; hasCard: boolean } {
  let hasCard = false;
  const messages = reports.map((report, index) => {
    const buttons = index === reports.length - 1 ? { quickReply } : {};
    if (useCards) {
      const card = weatherFlexMessage(report);
      if (card !== undefined) {
        hasCard = true;
        return { ...card, ...buttons };
      }
    }
    return { type: "text", text: report.text, ...buttons };
  });
  return { messages, hasCard };
}
async function replyReports(
  options: LineOptions,
  token: string,
  reports: WeatherReport[],
  quickReply: QuickReply,
): Promise<boolean> {
  let built = reportMessages(reports, true, quickReply);
  let result = await sendReply(options, token, built.messages);
  if (result.status === 400 && built.hasCard) {
    console.log(`LINE card rejected: status 400: ${result.detail}`);
    built = reportMessages(reports, false, quickReply);
    result = await sendReply(options, token, built.messages);
  }
  if (result.error === undefined) return true;
  if (result.status === 0)
    console.log(`LINE reply failed: ${result.error instanceof Error ? result.error.name : "Error"}`);
  else console.log(`LINE reply failed: status ${result.status}: ${result.detail}`);
  return false;
}
async function replyWeatherFor(
  options: LineOptions,
  token: string,
  inputs: WeatherInput[],
  isPlace: boolean,
): Promise<boolean> {
  const reports: WeatherReport[] = [];
  let missing = false;
  for (const input of inputs) {
    const report = await getWeatherReport(input, options.repository, options.now);
    missing ||= report.card === undefined;
    reports.push(report);
  }
  let quick = weatherQuickReply(inputs, isPlace);
  if (missing) quick = addRetryQuickReply(quick, inputs, isPlace);
  return replyReports(options, token, reports, quick);
}
async function processEvent(options: LineOptions, value: unknown): Promise<void> {
  const event = record(value);
  if (event === undefined) throw new TypeError();
  const token = string(event.replyToken) ?? "";
  const delivery = record(event.deliveryContext);
  const redelivery = delivery?.isRedelivery === true;
  if (event.type === "postback") {
    if (token === zeroToken) return;
    const data = string(record(event.postback)?.data);
    const parsed = data === undefined ? undefined : parsePostback(data);
    if (parsed === undefined) {
      console.log("LINE postback: unsupported data");
      return;
    }
    eventLog(
      weatherReplyKind(parsed.inputs, parsed.isPlace),
      await replyWeatherFor(options, token, parsed.inputs, parsed.isPlace),
      redelivery,
    );
    return;
  }
  console.log("LINE event:", string(event.type) ?? "");
  if (event.type === "follow") {
    if (token === zeroToken) return;
    eventLog(
      "follow",
      await replyReports(
        options,
        token,
        [{ text: `友だち追加ありがとうございます。\n${usage}`, card: undefined }],
        guidanceQuickReply(),
      ),
      redelivery,
    );
    return;
  }
  if (event.type !== "message") return;
  const message = record(event.message);
  if (message?.type === "text") {
    console.log("LINE message: text");
    if (token === zeroToken) return;
    const clean = stripURLs(string(message.text) ?? "");
    const place = findPlaceWithReadings(clean);
    const input: WeatherInput = {
      name: place?.name ?? "",
      lat: place?.lat ?? "",
      lon: place?.lon ?? "",
      day: 0,
      umbrella: false,
      localDate: false,
      week: false,
    };
    const found = place !== undefined;
    if (sourceGroup(event.source) && (!found || !hasGroupWeatherIntent(clean))) return;
    const answer = weatherLineReply(resolveCalendarDays(clean, options.now()), found, input);
    let inputs = [input];
    let kind = answer.kind;
    const pair = found ? findPlacePair(clean) : undefined;
    if (pair !== undefined) {
      inputs = pair.map((p) => ({ ...input, name: p.name, lat: p.lat, lon: p.lon }));
      kind = `pair-${kind}`;
    }
    let ok: boolean;
    if (answer.get) ok = await replyWeatherFor(options, token, inputs, found);
    else if (found)
      ok = await replyReports(
        options,
        token,
        [{ text: answer.reply, card: undefined }],
        weatherChoiceQuickReply(inputs, found),
      );
    else
      ok = await replyReports(
        options,
        token,
        [{ text: answer.reply, card: undefined }],
        guidanceQuickReply(),
      );
    eventLog(kind, ok, redelivery);
    return;
  }
  if (message?.type === "location") {
    console.log("LINE message: location");
    if (token === zeroToken) return;
    const lat = message.latitude;
    const lon = message.longitude;
    if (typeof lat !== "number" || typeof lon !== "number") throw new TypeError();
    const input: WeatherInput = {
      name: "",
      lat: formatCoordinate(lat),
      lon: formatCoordinate(lon),
      day: 0,
      umbrella: false,
      localDate: false,
      week: false,
    };
    eventLog("location", await replyWeatherFor(options, token, [input], false), redelivery);
    return;
  }
  if (message?.type === "sticker") {
    if (sourceGroup(event.source) || token === zeroToken) return;
    eventLog(
      "sticker",
      await replyReports(options, token, [{ text: usage, card: undefined }], guidanceQuickReply()),
      redelivery,
    );
  }
}
export async function processEvents(options: LineOptions, events: unknown[]): Promise<void> {
  for (const event of events) {
    try {
      await processEvent(options, event);
    } catch {
      console.log("LINE event processing panicked");
    }
  }
}
