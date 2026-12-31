import { readFileSync } from "node:fs";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { eventsBody, harness, REPLY_URL, signed } from "./helpers";

// 期待値は Go 版が実際に送った内容。手で直さない。
interface Answer {
  status: number;
  body: string;
}
interface Case {
  name: string;
  now: string;
  weather: string;
  line: number[] | null;
  event: unknown;
  requests: string[];
  sends: { body: unknown }[];
}
const golden: { weather: Record<string, { current: Answer; forecast: Answer }>; cases: Case[] } = JSON.parse(
  readFileSync(new URL("./golden/replies.json", import.meta.url), "utf8"),
);

beforeEach(() => {
  vi.spyOn(console, "log").mockImplementation(() => {});
  vi.spyOn(console, "error").mockImplementation(() => {});
  vi.spyOn(console, "warn").mockImplementation(() => {});
});
afterEach(() => vi.restoreAllMocks());

it("has every case", () => expect(golden.cases.length).toBe(239));
it.each(golden.cases)("$name", async (c) => {
  const weather = golden.weather[c.weather];
  if (!weather) throw new Error("no weather");
  const h = harness((sent, all) => {
    if (sent.url === REPLY_URL) {
      const nth = all.filter((s) => s.url === REPLY_URL).length - 1;
      return Response.json({ message: "m" }, { status: c.line?.[nth] ?? 200 });
    }
    const answer = new URL(sent.url).pathname.endsWith("/forecast") ? weather.forecast : weather.current;
    if (answer.status === 0) throw new TypeError("network down");
    return new Response(answer.body, { status: answer.status });
  }, new Date(c.now));
  const response = await h.request("/callback", signed(eventsBody(c.event)));
  expect(response.status).toBe(200);
  await h.settle();
  const replies = h.sent.filter((s) => s.url === REPLY_URL);
  const query = (url: string) => {
    const parsed = new URL(url);
    parsed.searchParams.sort();
    return parsed.toString();
  };
  expect(h.sent.filter((s) => s.url !== REPLY_URL).map((s) => query(s.url))).toEqual(c.requests.map(query));
  expect(replies.map((s) => ({ body: JSON.parse(s.body) }))).toEqual(c.sends);
  for (const reply of replies) {
    expect(reply.method).toBe("POST");
    expect(reply.headers.get("authorization")).toBe("Bearer token");
    expect(reply.headers.get("content-type")).toMatch(/^application\/json/);
  }
});
