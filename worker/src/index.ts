import { type AppEnv, createApp } from "./app";

const app = createApp({ fetch: (...args) => fetch(...args), now: () => new Date() });
export default {
  fetch: (request, env, ctx) => app.fetch(request, env, ctx),
} satisfies ExportedHandler<AppEnv>;
