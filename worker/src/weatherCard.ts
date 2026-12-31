import type { WeatherCard, WeatherKind, WeatherReport } from "./report";

const dark = "#1F2937";
const muted = "#4B5563";
type Flex = Record<string, unknown>;
function text(value: string, size: string, weight = "", color = dark, flex = 0, align = ""): Flex {
  return {
    flex,
    text: value,
    size,
    ...(align ? { align } : {}),
    color,
    ...(weight ? { weight } : {}),
    wrap: true,
    maxLines: 0,
    scaling: true,
    type: "text",
  };
}
function box(layout: string, contents: Flex[], spacing = "", flex = 0): Flex {
  return { layout, flex, ...(spacing ? { spacing } : {}), type: "box", contents };
}
function emoji(kind: WeatherKind): string {
  return (
    (
      {
        thunder: "⛈️ ",
        rain: "🌧️ ",
        snow: "❄️ ",
        fog: "🌫️ ",
        sunny: "☀️ ",
        clearNight: "🌙 ",
        partlyCloudy: "⛅ ",
        cloudy: "☁️ ",
      } as Partial<Record<WeatherKind, string>>
    )[kind] ?? ""
  );
}
function color(kind: WeatherKind): string {
  return (
    {
      sunny: "#FFE8B3",
      clearNight: "#D6DBF5",
      partlyCloudy: "#DCEBFA",
      cloudy: "#E3E7EC",
      fog: "#E3E7EC",
      rain: "#C9DDF5",
      thunder: "#C9DDF5",
      snow: "#E4F1FB",
      unknown: "#E3E7EC",
    } as Record<WeatherKind, string>
  )[kind];
}
function items(values: WeatherCard["details"]): Flex | undefined {
  const columns = values
    .filter((v) => v.label !== "" || v.value !== "")
    .map((v) =>
      box(
        "vertical",
        [
          ...(v.label ? [text(v.label, "xs", "", muted, 0, "center")] : []),
          ...(v.value ? [text(v.value, "md", "bold", dark, 0, "center")] : []),
        ],
        "xs",
        1,
      ),
    );
  return columns.length ? box("horizontal", columns, "xs") : undefined;
}
export function weatherFlexMessage(report: WeatherReport): Flex | undefined {
  const card = report.card;
  if (card === undefined) return undefined;
  const alt = Array.from(report.text).slice(0, 1500).join("");
  const header = [
    card.title && text(card.title, "sm", "bold"),
    card.place && text(card.place, "md", "bold"),
  ].filter((v): v is Flex => v !== "");
  if (!header.length) header.push(text("天気", "sm", "bold"));
  const body: Flex[] = [];
  const prefix =
    ({ needed: "☔ ", folding: "🌂 ", notNeeded: "👍 ", unknown: "❓ " } as Record<string, string>)[
      card.umbrella
    ] ?? "";
  if (card.answer) body.push(text(prefix + card.answer, "md", "bold"));
  const condition = card.condition ? emoji(card.kind) + card.condition : "";
  if (condition || card.temp)
    body.push(
      box("horizontal", [
        ...(condition ? [text(condition, "md", "", dark, 1)] : []),
        ...(card.temp ? [text(card.temp, "xxl", "bold", dark, 0, "end")] : []),
      ]),
    );
  const details = items(card.details);
  if (details) body.push(details);
  if (card.forecast.length) {
    body.push({ color: "#D1D5DB", type: "separator" });
    if (card.forecastTitle) body.push(text(card.forecastTitle, "sm", "", muted));
    const forecast = items(card.forecast);
    if (forecast) body.push(forecast);
  }
  if (card.note) body.push(text(card.note, "sm", "bold"));
  if (card.hours.length) {
    body.push({ color: "#D1D5DB", type: "separator" });
    body.push(
      box(
        "horizontal",
        card.hours.map((hour) =>
          box(
            "vertical",
            [
              text(hour.time, "xs", "", muted, 0, "center"),
              text(emoji(hour.kind).trim() || "－", "sm", "", dark, 0, "center"),
              text(hour.temp, "sm", "bold", dark, 0, "center"),
              text(hour.pop, "xs", "", muted, 0, "center"),
            ],
            "xs",
            1,
          ),
        ),
        "xs",
      ),
    );
  }
  if (card.days.length) {
    body.push(
      box(
        "horizontal",
        [
          text("日付", "xs", "", muted, 5),
          text("最高 / 最低", "xs", "", muted, 4, "center"),
          text("降水", "xs", "", muted, 2, "end"),
        ],
        "xs",
      ),
    );
    for (const day of card.days)
      body.push(
        box(
          "horizontal",
          [
            text(day.date, "sm", "", dark, 4),
            text(emoji(day.kind).trim() || "－", "sm", "", dark, 1),
            text(`${day.high} / ${day.low}`, "sm", "bold", dark, 4),
            text(day.pop, "sm", "", dark, 2, "end"),
          ],
          "xs",
        ),
      );
  }
  if (!body.length) body.push(text("天気情報", "md"));
  return {
    type: "flex",
    altText: alt,
    contents: {
      type: "bubble",
      direction: "ltr",
      size: card.days.length || card.hours.length ? "mega" : "kilo",
      header: { ...box("vertical", header, "xs"), backgroundColor: color(card.kind) },
      body: { ...box("vertical", body, "md"), backgroundColor: "#FFFFFF" },
    },
  };
}
