import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { env, eventsBody, harness, REPLY_URL, type Sent, signed, textEvent } from "./helpers";

const start = new Date("2026-12-28T01:00:00Z");
const current = {
  weather: [{ id: 800, description: "晴天", icon: "01d" }],
  main: { temp: 10 },
  name: "Tokyo",
};
const forecast = {
  city: { name: "Tokyo", timezone: 32400 },
  list: [{ dt: 1798434000, main: { temp: 9 }, pop: 0.1, weather: [{ id: 800, description: "晴天" }] }],
};
const answer = (sent: Sent) => {
  if (sent.url === REPLY_URL) return Response.json({ sentMessages: [] });
  return Response.json(new URL(sent.url).pathname.endsWith("/forecast") ? forecast : current);
};
const weatherCalls = (sent: Sent[]) => sent.filter((s) => s.url !== REPLY_URL).length;
const replies = (sent: Sent[]) => sent.filter((s) => s.url === REPLY_URL).map((s) => JSON.parse(s.body));

let logs: string[];
beforeEach(() => {
  logs = [];
  for (const level of ["log", "info", "warn", "error"] as const)
    vi.spyOn(console, level).mockImplementation((...args: unknown[]) => {
      logs.push(
        args.map((a) => (a instanceof Error ? `${a.stack} ${String(a.cause)}` : String(a))).join(" "),
      );
    });
});
afterEach(() => vi.restoreAllMocks());

describe("routes", () => {
  it.each([
    ["GET", "/healthz", 200],
    ["HEAD", "/healthz", 200],
    ["GET", "/", 200],
    ["POST", "/", 405],
    ["GET", "/callback", 405],
    ["GET", "/callback/", 404],
    ["GET", "/no-such-page", 404],
    ["POST", "/no-such-page", 404],
    ["GET", "/favicon.ico", 404],
  ])("%s %s is %i", async (method, path, status) => {
    const h = harness(answer, start);
    expect((await h.request(path, { method })).status).toBe(status);
    expect(weatherCalls(h.sent)).toBe(path === "/" && method === "GET" ? 2 : 0);
  });
  it("answers the health check as plain text without configuration", async () => {
    const h = harness(answer, start);
    const empty = { APPID: "", WEATHER_URL: "", CHANNEL_SECRET: "", CHANNEL_TOKEN: "" };
    const response = await h.request("/healthz", undefined, empty);
    expect(await response.text()).toBe("ok");
    expect(response.headers.get("content-type")).toBe("text/plain; charset=utf-8");
  });
  it("answers / with the weather in Tokyo as UTF-8 text", async () => {
    const h = harness(answer, start);
    const response = await h.request("/");
    expect(await response.text()).toMatch(/^東京都の現在の天気は晴天、/);
    expect(response.headers.get("content-type")).toBe("text/plain; charset=utf-8");
  });
  it.each(["APPID", "WEATHER_URL"] as const)("answers 500 when %s is missing", async (name) => {
    const h = harness(answer, start);
    expect((await h.request("/", undefined, { ...env, [name]: "" })).status).toBe(500);
    const body = eventsBody(textEvent("東京"));
    expect((await h.request("/callback", signed(body), { ...env, [name]: "" })).status).toBe(500);
    expect(h.sent).toEqual([]);
  });
});

describe("callback", () => {
  const body = eventsBody(textEvent("東京"));
  it.each(["CHANNEL_SECRET", "CHANNEL_TOKEN"] as const)("answers 500 when %s is missing", async (name) => {
    for (const value of ["", undefined as unknown as string]) {
      const h = harness(answer, start);
      expect((await h.request("/callback", signed(body), { ...env, [name]: value })).status).toBe(500);
      expect(h.sent).toEqual([]);
    }
  });
  it.each([
    ["wrong secret", signed(body, "other")],
    ["no signature", { method: "POST", body }],
    ["not base64", { method: "POST", body, headers: { "x-line-signature": "%%%" } }],
    ["changed body", { ...signed(body), body: `${body} ` }],
  ])("answers 400 to %s", async (_, init) => {
    const h = harness(answer, start);
    expect((await h.request("/callback", init as RequestInit)).status).toBe(400);
    expect(h.waiting).toEqual([]);
    expect(h.sent).toEqual([]);
  });
  it("answers 413 to a body over 1 MiB and accepts exactly 1 MiB", async () => {
    const sized = (size: number) => {
      const short = JSON.stringify({ events: [], pad: "" });
      return JSON.stringify({ events: [], pad: "a".repeat(size - short.length) });
    };
    const h = harness(answer, start);
    expect((await h.request("/callback", signed(sized(1 << 20)))).status).toBe(200);
    expect((await h.request("/callback", signed(sized((1 << 20) + 1)))).status).toBe(413);
  });
  it("answers 500 to a signed body that is not JSON and does not log it", async () => {
    const h = harness(answer, start);
    expect((await h.request("/callback", signed('{"private-text'))).status).toBe(500);
    expect(logs.join("\n")).not.toContain("private-text");
  });
  it("answers 200 to the webhook check without events", async () => {
    const h = harness(answer, start);
    expect((await h.request("/callback", signed(eventsBody()))).status).toBe(200);
    await h.settle();
    expect(h.sent).toEqual([]);
  });
  it("answers before the reply is sent", async () => {
    let release = () => {};
    const gate = new Promise<void>((resolve) => {
      release = resolve;
    });
    const h = harness(async (sent) => {
      await gate;
      return answer(sent);
    }, start);
    expect((await h.request("/callback", signed(body))).status).toBe(200);
    expect(replies(h.sent)).toEqual([]);
    release();
    await h.settle();
    expect(replies(h.sent)).toHaveLength(1);
  });
  it("handles events in order and continues after a broken one", async () => {
    const h = harness(answer, start);
    const broken = [
      { type: "postback", replyToken: "a" },
      null,
      { type: "message", replyToken: "b" },
      { type: "new" },
    ];
    await h.request(
      "/callback",
      signed(eventsBody(...broken, textEvent("東京", "c"), textEvent("大阪", "d"))),
    );
    await h.settle();
    expect(replies(h.sent).map((r) => r.replyToken)).toEqual(["c", "d"]);
  });
  it("sets a time limit on every outgoing request", async () => {
    const timeout = vi.spyOn(AbortSignal, "timeout");
    const h = harness(answer, start);
    await h.request("/callback", signed(body));
    await h.settle();
    expect(h.sent).toHaveLength(3);
    for (const sent of h.sent) expect(sent.signal).toBeInstanceOf(AbortSignal);
    expect(timeout.mock.calls.map(([ms]) => ms)).toEqual([5000, 5000, 10000]);
  });
  it("does not send a card again after a transport failure", async () => {
    const h = harness((sent) => {
      if (sent.url === REPLY_URL) throw new TypeError("network down");
      return answer(sent);
    }, start);
    await h.request("/callback", signed(body));
    await h.settle();
    expect(replies(h.sent)).toHaveLength(1);
    expect(logs.join("\n")).toContain("LINE reply: kind=now ok=false redelivery=false");
  });
});

describe("logs", () => {
  it("records the kind of reply", async () => {
    const h = harness(answer, start);
    const event = { ...textEvent("明日の東京と大阪"), deliveryContext: { isRedelivery: true } };
    await h.request("/callback", signed(eventsBody(event)));
    await h.settle();
    expect(logs.join("\n")).toContain("LINE reply: kind=pair-tomorrow ok=true redelivery=true");
  });
  it("never contains keys, text, places, or response bodies", async () => {
    const h = harness((sent) => {
      if (sent.url === REPLY_URL)
        return new Response('{"message":"bad","x":"line-private"}', { status: 400 });
      if (sent.url.includes("/forecast")) throw new TypeError(`failed ${sent.url}`);
      return new Response('{"weather":"private-weather', { status: 200 });
    }, start);
    const secrets = {
      APPID: "KEY-1",
      WEATHER_URL: env.WEATHER_URL,
      CHANNEL_SECRET: "KEY-2",
      CHANNEL_TOKEN: "KEY-3",
    };
    await h.request(
      "/callback",
      signed(eventsBody(textEvent("東京 ひみつ"), textEvent("明日の大阪")), "KEY-2"),
      secrets,
    );
    await h.settle();
    const all = logs.join("\n");
    expect(all).not.toBe("");
    for (const word of ["KEY-", "ひみつ", "東京", "大阪", "35.69", "private"])
      expect(all).not.toContain(word);
  });
});

describe("weather cache", () => {
  const ask = async (h: ReturnType<typeof harness>, text: string) => {
    await h.request("/callback", signed(eventsBody(textEvent(text))));
    await h.settle();
  };
  it("shares one forecast across days for five minutes", async () => {
    const h = harness(answer, start);
    await ask(h, "東京");
    await ask(h, "明日の東京");
    await ask(h, "東京 週間天気");
    expect(weatherCalls(h.sent)).toBe(2);
    h.clock.now = new Date(start.getTime() + 5 * 60_000 - 1);
    await ask(h, "東京");
    expect(weatherCalls(h.sent)).toBe(2);
    h.clock.now = new Date(start.getTime() + 5 * 60_000);
    await ask(h, "東京");
    expect(weatherCalls(h.sent)).toBe(4);
  });
  it("shares places that round to the same two decimals", async () => {
    const h = harness(answer, start);
    const at = (latitude: number) => ({
      ...textEvent(""),
      message: { type: "location", id: "1", latitude, longitude: 139.691 },
    });
    await h.request("/callback", signed(eventsBody(at(35.691), at(35.694), at(35.71))));
    await h.settle();
    expect(weatherCalls(h.sent)).toBe(4);
  });
  it("does not keep failures or empty answers", async () => {
    const h = harness((sent) => {
      if (sent.url === REPLY_URL) return answer(sent);
      return sent.url.includes("/forecast")
        ? Response.json({ list: [] })
        : new Response("{}", { status: 500 });
    }, start);
    await ask(h, "明日の東京");
    await ask(h, "明日の東京");
    await ask(h, "東京");
    await ask(h, "東京");
    expect(weatherCalls(h.sent)).toBe(4);
  });
  it("keeps at most 200 answers and drops the oldest", async () => {
    const h = harness(answer, start);
    const at = (i: number) => ({
      ...textEvent(""),
      message: { type: "location", id: "1", latitude: i / 10, longitude: 100 },
    });
    for (let i = 0; i <= 100; i++) {
      h.clock.now = new Date(start.getTime() + i);
      await h.request("/callback", signed(eventsBody(at(i / 2))));
      await h.settle();
    }
    expect(weatherCalls(h.sent)).toBe(202);
    await h.request("/callback", signed(eventsBody(at(50))));
    await h.settle();
    expect(weatherCalls(h.sent)).toBe(202);
    await h.request("/callback", signed(eventsBody(at(0))));
    await h.settle();
    expect(weatherCalls(h.sent)).toBe(204);
  });
});
