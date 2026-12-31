import { describe, expect, it } from "vitest";
import { weatherFlexMessage } from "../src/weatherCard";
import { env, eventsBody, harness, REPLY_URL, signed, textEvent } from "./helpers";

const current = {
  weather: [{ id: 800, description: "晴れ", icon: "01d" }],
  main: { temp: 10, feels_like: 9, humidity: 40 },
  wind: { speed: 1 },
  name: "Tokyo",
  dt: 1,
};
const forecast = {
  city: { name: "Tokyo", timezone: 32400 },
  list: [{ dt: 1798434000, main: { temp: 9 }, pop: 0.1, weather: [{ id: 800, description: "晴れ" }] }],
};
const answer =
  (status = 200) =>
  (sent: { url: string }) =>
    sent.url === REPLY_URL
      ? Response.json({ message: "bad card" }, { status })
      : Response.json(new URL(sent.url).pathname.endsWith("/forecast") ? forecast : current);

describe("line events and cards", () => {
  it.each([
    null,
    [],
    "wrong",
    { type: "message", message: null },
    { type: "message", message: { type: "other" } },
  ])("continues after malformed event %j", async (broken) => {
    const h = harness(answer(), new Date("2026-12-28T01:00:00Z"));
    await h.request("/callback", signed(eventsBody(broken, textEvent("東京"))));
    await h.settle();
    expect(h.sent.filter((s) => s.url === REPLY_URL)).toHaveLength(1);
  });
  it("caps alt text at 1500 code points without splitting emoji", () => {
    const message = weatherFlexMessage({
      text: `${"あ".repeat(1499)}😀x`,
      card: {
        title: "",
        place: "",
        answer: "",
        umbrella: "none",
        kind: "unknown",
        condition: "",
        temp: "",
        details: [],
        forecast: [],
        forecastTitle: "",
        hours: [],
        note: "",
        days: [],
      },
    });
    const alt = typeof message?.altText === "string" ? message.altText : "";
    expect(alt).toBe(`${"あ".repeat(1499)}😀`);
    expect(Array.from(alt)).toHaveLength(1500);
  });
  it("formats tiny coordinates without exponent notation", async () => {
    const h = harness(answer(), new Date("2026-12-28T01:00:00Z"));
    const location = {
      ...textEvent(""),
      message: { type: "location", id: "l", latitude: 0.0000001, longitude: -0.0000001 },
    };
    await h.request("/callback", signed(eventsBody(location)));
    await h.settle();
    expect(h.sent.filter((s) => s.url !== REPLY_URL).every((s) => !/[0-9]e-[0-9]/u.test(s.url))).toBe(true);
    const reply = h.sent.find((s) => s.url === REPLY_URL);
    expect(reply?.body).toContain("lat=0.00");
  });
  it.each([
    [400, 2],
    [500, 1],
  ])("retries card with text only on 400 (status %i)", async (status, count) => {
    const h = harness(answer(status), new Date("2026-12-28T01:00:00Z"));
    await h.request("/callback", signed(eventsBody(textEvent("東京"))), env);
    await h.settle();
    const replies = h.sent.filter((s) => s.url === REPLY_URL);
    expect(replies).toHaveLength(count);
    if (count === 2) expect(replies[1]?.body).toContain('"type":"text"');
  });
  it("sends text again when LINE rejects the card with a body that is not JSON", async () => {
    let replies = 0;
    const h = harness((sent) => {
      if (sent.url !== REPLY_URL) return answer()(sent);
      replies += 1;
      return replies === 1 ? new Response("<html>", { status: 400 }) : new Response(null, { status: 200 });
    }, new Date("2026-12-28T01:00:00Z"));
    await h.request("/callback", signed(eventsBody(textEvent("東京"))));
    await h.settle();
    const sent = h.sent.filter((s) => s.url === REPLY_URL).map((s) => JSON.parse(s.body).messages[0].type);
    expect(sent).toEqual(["flex", "text"]);
  });
  it("keeps an empty card body valid", () => {
    const message = weatherFlexMessage({
      text: "weather",
      card: {
        title: "",
        place: "",
        answer: "",
        umbrella: "none",
        kind: "unknown",
        condition: "",
        temp: "",
        details: [],
        forecast: [],
        forecastTitle: "",
        hours: [],
        note: "",
        days: [],
      },
    });
    expect(message?.contents).toMatchObject({ type: "bubble", size: "kilo" });
  });
});
