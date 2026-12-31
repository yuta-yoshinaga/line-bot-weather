import { processEvents } from "./lineEvents";
import { createOpenWeatherMap } from "./openWeatherMap";
import { WeatherCache } from "./weatherCache";
import { getWeatherReport } from "./weatherInteractor";

export interface AppEnv {
  APPID: string;
  WEATHER_URL: string;
  CHANNEL_SECRET: string;
  CHANNEL_TOKEN: string;
}
export function createApp(options: { fetch: typeof fetch; now: () => Date }): {
  fetch(request: Request, env: AppEnv, ctx: ExecutionContext): Promise<Response>;
} {
  const cache = new WeatherCache(options.now);
  const fetcher = options.fetch;
  const weatherFetch: typeof fetch = (...args) => fetcher(...args);
  return {
    fetch: async (request, env, ctx) => {
      const method = request.method;
      const path = new URL(request.url).pathname;
      if (path === "/healthz") {
        if (method !== "GET" && method !== "HEAD")
          return new Response(null, { status: 405, headers: { Allow: "GET, HEAD" } });
        return new Response(method === "HEAD" ? null : "ok", {
          status: 200,
          headers: { "content-type": "text/plain; charset=utf-8" },
        });
      }
      if (path === "/") {
        if (method !== "GET" && method !== "HEAD")
          return new Response(null, { status: 405, headers: { Allow: "GET, HEAD" } });
        if (method === "HEAD") return new Response(null, { status: 200 });
        if (!env?.APPID || !env.WEATHER_URL) {
          console.log("WEATHER APPID or WEATHER_URL is not set");
          return new Response(null, { status: 500 });
        }
        const repository = cache.wrap(
          createOpenWeatherMap({ fetch: weatherFetch, appid: env.APPID, weatherURL: env.WEATHER_URL }),
        );
        const report = await getWeatherReport(
          {
            name: "東京都",
            lat: "35.69",
            lon: "139.69",
            day: 0,
            umbrella: false,
            localDate: false,
            week: false,
          },
          repository,
          options.now,
        );
        return new Response(report.text, {
          status: 200,
          headers: { "content-type": "text/plain; charset=utf-8" },
        });
      }
      if (path === "/callback") {
        if (method !== "POST") return new Response(null, { status: 405, headers: { Allow: "POST" } });
        if (!env?.CHANNEL_SECRET || !env.CHANNEL_TOKEN) {
          console.log("LINE channel secret or token is not set");
          return new Response(null, { status: 500 });
        }
        if (!env.APPID || !env.WEATHER_URL) {
          console.log("WEATHER APPID or WEATHER_URL is not set");
          return new Response(null, { status: 500 });
        }
        const bytes = await readBody(request);
        if (bytes === undefined) return new Response(null, { status: 413 });
        const signature = request.headers.get("x-line-signature");
        if (signature === null) return new Response(null, { status: 400 });
        let decoded: Uint8Array;
        try {
          const binary = atob(signature);
          decoded = Uint8Array.from(binary, (char) => char.charCodeAt(0));
        } catch {
          return new Response(null, { status: 400 });
        }
        if (decoded.length !== 32) return new Response(null, { status: 400 });
        const key = await crypto.subtle.importKey(
          "raw",
          new TextEncoder().encode(env.CHANNEL_SECRET),
          { name: "HMAC", hash: "SHA-256" },
          false,
          ["verify"],
        );
        if (!(await crypto.subtle.verify("HMAC", key, decoded, bytes)))
          return new Response(null, { status: 400 });
        let parsed: unknown;
        try {
          parsed = JSON.parse(new TextDecoder().decode(bytes)) as unknown;
        } catch {
          console.log("LINE callback JSON parse error");
          return new Response(null, { status: 500 });
        }
        const events =
          typeof parsed === "object" &&
          parsed !== null &&
          !Array.isArray(parsed) &&
          Array.isArray((parsed as Record<string, unknown>).events)
            ? (parsed as { events: unknown[] }).events
            : [];
        const repository = cache.wrap(
          createOpenWeatherMap({ fetch: weatherFetch, appid: env.APPID, weatherURL: env.WEATHER_URL }),
        );
        ctx.waitUntil(
          processEvents(
            { fetcher: options.fetch, token: env.CHANNEL_TOKEN, repository, now: options.now },
            events,
          ),
        );
        return new Response(null, { status: 200 });
      }
      return new Response(null, { status: 404 });
    },
  };
}
async function readBody(request: Request): Promise<Uint8Array | undefined> {
  if (request.body === null) return new Uint8Array();
  const reader = request.body.getReader();
  const chunks: Uint8Array[] = [];
  let size = 0;
  while (true) {
    const part = await reader.read();
    if (part.done) break;
    size += part.value.byteLength;
    if (size > 1 << 20) {
      await reader.cancel();
      return undefined;
    }
    chunks.push(part.value);
  }
  const result = new Uint8Array(size);
  let at = 0;
  for (const chunk of chunks) {
    result.set(chunk, at);
    at += chunk.byteLength;
  }
  return result;
}
