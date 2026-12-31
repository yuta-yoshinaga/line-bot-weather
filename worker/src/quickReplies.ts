import type { WeatherInput } from "./postback";
import { makePostback } from "./postback";

export interface QuickReply {
  items: Record<string, unknown>[];
}
function weatherButton(label: string, display: string, data: string): Record<string, unknown> {
  return { type: "action", action: { type: "postback", label, data, displayText: display } };
}
function dayLabel(day: number): string {
  if (day === 0) return "今日";
  if (day === 1) return "明日";
  if (day === 2) return "明後日";
  return `${day}日後`;
}
function dayButtons(inputs: WeatherInput[], isPlace: boolean, ...days: number[]): Record<string, unknown>[] {
  const first = inputs[0];
  if (first === undefined) return [];
  return days.map((day) => {
    const label = dayLabel(day);
    return weatherButton(
      label,
      `${label}の天気`,
      makePostback(inputs, isPlace, { ...first, day, week: false, umbrella: false }),
    );
  });
}
function withWeek(
  buttons: Record<string, unknown>[],
  inputs: WeatherInput[],
  isPlace: boolean,
): Record<string, unknown>[] {
  return [
    ...buttons,
    weatherButton(
      "5日間",
      "5日間の天気",
      makePostback(inputs, isPlace, {
        ...(inputs[0] ?? {
          name: "",
          lat: "",
          lon: "",
          day: 0,
          umbrella: false,
          localDate: false,
          week: false,
        }),
        day: 0,
        week: true,
        umbrella: false,
      }),
    ),
  ];
}
export function guidanceQuickReply(): QuickReply {
  return {
    items: [
      { type: "action", action: { type: "location", label: "位置情報を送る" } },
      ...["大阪の天気", "明日の大阪", "大阪、傘いる？"].map((text) => ({
        type: "action",
        action: { type: "message", label: text, text },
      })),
    ],
  };
}
export function weatherQuickReply(inputs: WeatherInput[], isPlace: boolean): QuickReply {
  const input = inputs[0];
  if (input === undefined) return { items: [] };
  if (input.week) return { items: dayButtons(inputs, isPlace, 0, 1, 2) };
  const buttons = dayButtons(inputs, isPlace, ...[0, 1, 2].filter((day) => day !== input.day));
  if (!input.umbrella)
    buttons.push(
      weatherButton(
        "傘いる？",
        input.day > 0 ? `${dayLabel(input.day)}、傘いる？` : "傘いる？",
        makePostback(inputs, isPlace, { ...input, umbrella: true }),
      ),
    );
  return { items: withWeek(buttons, inputs, isPlace) };
}
export function weatherChoiceQuickReply(inputs: WeatherInput[], isPlace: boolean): QuickReply {
  return { items: withWeek(dayButtons(inputs, isPlace, 0, 1, 2), inputs, isPlace) };
}
export function addRetryQuickReply(reply: QuickReply, inputs: WeatherInput[], isPlace: boolean): QuickReply {
  return {
    items: [
      weatherButton(
        "もう一度",
        "もう一度",
        makePostback(
          inputs,
          isPlace,
          inputs[0] ?? { name: "", lat: "", lon: "", day: 0, umbrella: false, localDate: false, week: false },
        ),
      ),
      ...reply.items,
    ],
  };
}
