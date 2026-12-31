import { createHmac } from "node:crypto";
import { type AppEnv, createApp } from "../src/app";

export const env: AppEnv = {
  APPID: "appid",
  WEATHER_URL: "https://weather.invalid/data/2.5/weather",
  CHANNEL_SECRET: "secret",
  CHANNEL_TOKEN: "token",
};
export const REPLY_URL = "https://api.line.me/v2/bot/message/reply";

export interface Sent {
  url: string;
  method: string;
  headers: Headers;
  body: string;
  signal: AbortSignal | null | undefined;
}

/** 外へ出る通信をすべて受け、記録してから answer で答える。 */
export function harness(
  answer: (sent: Sent, all: Sent[]) => Response | Promise<Response>,
  start = new Date(),
) {
  const clock = { now: start };
  const sent: Sent[] = [];
  const fakeFetch = async (input: string | URL | Request, init?: RequestInit): Promise<Response> => {
    const request = new Request(input as string, init as RequestInit);
    const one: Sent = {
      url: request.url,
      method: request.method,
      headers: request.headers,
      body: await request.text(),
      signal: init?.signal,
    };
    sent.push(one);
    return answer(one, sent);
  };
  const app = createApp({ fetch: fakeFetch as typeof fetch, now: () => clock.now });
  const waiting: Promise<unknown>[] = [];
  const ctx = {
    waitUntil: (promise: Promise<unknown>) => void waiting.push(promise),
    passThroughOnException: () => {},
  } as unknown as ExecutionContext;
  return {
    sent,
    clock,
    waiting,
    request: (path: string, init?: RequestInit, bindings: AppEnv = env) =>
      app.fetch(new Request(`https://bot.invalid${path}`, init), bindings, ctx),
    settle: async () => {
      await Promise.all(waiting.splice(0));
    },
  };
}

export function signed(body: string, secret = "secret"): RequestInit {
  return {
    method: "POST",
    body,
    headers: { "x-line-signature": createHmac("sha256", secret).update(body).digest("base64") },
  };
}

export const eventsBody = (...events: unknown[]) => JSON.stringify({ destination: "U0", events });

export const textEvent = (text: string, replyToken = "rt") => ({
  type: "message",
  replyToken,
  source: { type: "user", userId: "u" },
  timestamp: 1,
  message: { type: "text", id: "1", text },
});
