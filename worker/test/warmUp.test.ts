import { expect, it, vi } from "vitest";
import worker from "../src/index";
import { warmUp } from "../src/warmUp";
import { env } from "./helpers";

it("prepares the code without output, network or timers", () => {
  const outside = [
    vi.spyOn(console, "log"),
    vi.spyOn(globalThis, "fetch"),
    vi.spyOn(globalThis, "setTimeout"),
    vi.spyOn(AbortSignal, "timeout"),
  ];
  warmUp();
  for (const spy of outside) expect(spy).not.toHaveBeenCalled();
  vi.restoreAllMocks();
});

it("starts the Worker with the code prepared", async () => {
  const request = new Request("https://bot.invalid/healthz") as Parameters<typeof worker.fetch>[0];
  const response = await worker.fetch(request, env, {} as ExecutionContext);
  expect(await response.text()).toBe("ok");
});
