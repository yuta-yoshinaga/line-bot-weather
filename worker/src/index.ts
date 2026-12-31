import { type AppEnv, createApp } from "./app";
import { warmUp } from "./warmUp";

const app = createApp({ fetch: (...args) => fetch(...args), now: () => new Date() });
warmUp();
export default {
  fetch: (request, env, ctx) => app.fetch(request, env, ctx),
} satisfies ExportedHandler<AppEnv>;
