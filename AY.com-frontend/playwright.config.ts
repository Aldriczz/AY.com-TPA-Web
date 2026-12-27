import { defineConfig, devices } from "@playwright/test";

const env = {
  ENVIRONMENT: "development",
  // Invented values: the suite must never need, or load, the real .env files.
  ACCESS_SECRET_JWT: "e2e-access-secret",
  REFRESH_SECRET_KEY: "e2e-refresh-secret",
  RABBITMQ_URI: "amqp://guest:guest@127.0.0.1:55672/",
  REDIS_ADDR: "127.0.0.1:56379",
  SPAM_DETECTION_URL: "http://127.0.0.1:58000",
  USER_SERVICE_ADDR: "127.0.0.1:50051",
  AUTH_SERVICE_ADDR: "127.0.0.1:50052",
  THREAD_SERVICE_ADDR: "127.0.0.1:50053",
  SUPABASE_SERVICE_ADDR: "127.0.0.1:50054",
  NOTIFICATION_SERVICE_ADDR: "127.0.0.1:50055",
  MESSAGE_SERVICE_ADDR: "127.0.0.1:50056",
  COMMUNITY_SERVICE_ADDR: "127.0.0.1:50057",
  ...Object.fromEntries(["user", "thread", "message", "community", "notification"].map(name => [
    `${name.toUpperCase()}_DATABASE_DSN`,
    `host=127.0.0.1 port=55433 user=postgres password=postgres dbname=${name} sslmode=disable`,
  ])),
};

// Runs in e2e/, not in AY.com-backend, because each service loads a .env file from its working directory.
const goService = (name: string, port: number) => ({
  name,
  command: `go build -C ../../AY.com-backend -o ../AY.com-frontend/e2e/.bin/${name}.exe ./services/${name}/cmd && ".bin/${name}.exe"`,
  cwd: "e2e",
  port,
  env,
  timeout: 180_000,
});

export default defineConfig({
  testDir: "e2e",
  // The tests share one set of databases and rate limit counters.
  workers: 1,
  forbidOnly: true,
  reporter: "list",
  use: {
    ...devices["Desktop Chrome"],
    baseURL: "http://localhost:5173",
    trace: "retain-on-failure",
  },
  webServer: [
    { name: "spam-stub", command: "node e2e/spam-stub.mjs", port: 58000 },
    goService("user-service", 50051),
    goService("auth-service", 50052),
    goService("thread-service", 50053),
    goService("notification-service", 50055),
    goService("message-service", 50056),
    goService("community-service", 50057),
    goService("api-gateway", 8080),
    { name: "web", command: "npm run dev -- --strictPort", url: "http://localhost:5173", env: { VITE_GOOGLE_CLIENT_ID: "" } },
  ],
});
