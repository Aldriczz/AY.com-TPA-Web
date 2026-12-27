import { expect, test as base, type Browser, type Page } from "@playwright/test";

const API = "http://localhost:8080/api/v1";
// Demo accounts from the user service's seed.
const alice = { email: "alice@example.com", password: "123456", username: "alice" };
const admin = { email: "admin@example.com", password: "admin", username: "admin" };

// Replaces Google's script in the browser under test only. The login page is unchanged, and still
// refuses to submit until the widget reports a token.
const captchaWidget = `
  window.grecaptcha = {
    render(id, { callback }) {
      const box = document.createElement("button");
      box.type = "button";
      box.textContent = "I'm not a robot";
      box.onclick = () => callback("e2e-token");
      document.getElementById(id).append(box);
      return 0;
    },
    reset() {},
  };
  window.onRecaptchaLoaded();
`;

async function prepare(page: Page) {
  // Nothing leaves the machine: Google sign-in is blocked.
  await page.route(url => url.hostname !== "localhost", route => route.abort());
  await page.route("https://www.google.com/recaptcha/api.js*", route =>
    route.fulfill({ contentType: "text/javascript", body: captchaWidget }));
}

const test = base.extend({
  page: async ({ page }, use) => {
    await prepare(page);
    await use(page);
  },
});

async function fillLogin(page: Page, user: { email: string; password: string }) {
  await page.goto("/login");
  await page.getByLabel("Email address").fill(user.email);
  await page.getByLabel("Password").fill(user.password);
}

async function signIn(page: Page, user: typeof alice) {
  await fillLogin(page, user);
  await page.getByRole("button", { name: "I'm not a robot" }).click();
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page.locator(".user-handle")).toHaveText(`@${user.username}`);
}

test("signing in needs the captcha and the right password", async ({ page }) => {
  await fillLogin(page, { ...alice, password: "wrong" });
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page.getByText("Please complete the reCAPTCHA verification")).toBeVisible();

  await page.getByRole("button", { name: "I'm not a robot" }).click();
  const refused = page.waitForResponse(`${API}/auth/login`);
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  expect((await refused).status()).toBe(401);
  await expect(page.getByText("Wrong email or password.")).toBeVisible();
  await expect(page).toHaveURL("/login");

  await signIn(page, alice);
  await expect(page).toHaveTitle("AY.com");
});

test("repeated guesses are refused with a message the user can read", async ({ page, request }) => {
  const victim = { email: `guess-${Date.now()}@example.com`, password: "wrong" };
  for (let i = 0; i < 10; i++) {
    expect((await request.post(`${API}/auth/login`, { data: victim })).status()).toBe(401);
  }

  await fillLogin(page, victim);
  await page.getByRole("button", { name: "I'm not a robot" }).click();
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page.getByText(/Too many attempts\. Try again in \d+ minutes\./)).toBeVisible();
});

test("a posted thread is in the feed and survives a reload", async ({ page }) => {
  const text = `End-to-end thread ${Date.now()}`;
  await signIn(page, alice);
  await page.getByPlaceholder("What would you like to post?").fill(text);
  await page.locator(".composer-container").getByRole("button", { name: "Post", exact: true }).click();
  await expect(page.getByText(text)).toBeVisible();

  await page.reload();
  await expect(page.getByText(text)).toBeVisible();
});

test("an ordinary user is kept out of the admin area", async ({ page, request }) => {
  await signIn(page, alice);
  await page.goto("/admin");
  await expect(page).toHaveURL("/");
  await expect(page.getByPlaceholder("What would you like to post?")).toBeVisible();

  // The page guard is only a convenience, so check the API refuses the same user too.
  const token = await page.evaluate(() => localStorage.getItem("token"));
  const response = await request.get(`${API}/user/reported`, { headers: { Authorization: `Bearer ${token}` } });
  expect(response.status()).toBe(403);
});

test("an admin sees who asked to create a community", async ({ page }) => {
  // Creating a real one uploads images to Supabase, so only the pending list is invented. The name comes from the API.
  await page.route(`${API}/community/pendingCommunity`, route => route.fulfill({
    headers: { "Access-Control-Allow-Origin": "http://localhost:5173" },
    json: { success: true, data: { communities: [
      { community_id: "c1", name: "Film club", description: "Weekly picks", status: "pending", creator_id: "User1" },
      { community_id: "c2", name: "Lost club", description: "Its creator is gone", status: "pending", creator_id: "missing" },
    ] } },
  }));
  await signIn(page, admin);
  await page.goto("/admin");
  await page.getByRole("button", { name: "Community Requests" }).click();
  await expect(page.locator(".request-card", { hasText: "Film club" })).toContainText("Alice Demo (@alice)");
  await expect(page.locator(".request-card", { hasText: "Lost club" })).toContainText("Unknown user");
});

test("an admin rejects a community request, and an ordinary user cannot", async ({ page, browser, request }) => {
  const authorized = async (user: Page) => ({ headers: { Authorization: `Bearer ${await user.evaluate(() => localStorage.getItem("token"))}` } });
  await signIn(page, admin);
  const asAdmin = await authorized(page);
  const { data } = await (await request.get(`${API}/community?page=1&limit=1`, asAdmin)).json();
  const target = data.communities[0];

  const other = await openSecondBrowser(browser);
  await signIn(other, alice);
  const refused = await request.post(`${API}/community/communityRequests/${target.community_id}/reject`, await authorized(other));
  expect(refused.status()).toBe(403);

  // The demo data has no pending community, so an approved one is listed as pending. The rejection itself is real.
  await page.route(`${API}/community/pendingCommunity`, route => route.fulfill({
    headers: { "Access-Control-Allow-Origin": "http://localhost:5173" },
    json: { success: true, data: { communities: [{ ...target, status: "pending" }] } },
  }));
  page.on("dialog", dialog => dialog.accept());
  await page.goto("/admin");
  await page.getByRole("button", { name: "Community Requests" }).click();
  await page.getByRole("button", { name: "Reject" }).click();
  await expect(page.getByText(`Community "${target.name}" has been rejected.`)).toBeVisible();
  const after = await (await request.get(`${API}/community/${target.community_id}`, asAdmin)).json();
  expect(after.data.community.status).toBe("rejected");
});

test("chat messages arrive live in the other browser", async ({ page, browser }) => {
  await signIn(page, alice);
  const other = await openSecondBrowser(browser);
  await signIn(other, admin);

  await openMessages(page);
  await page.locator(".header-icons .compose-button").click();
  await page.getByPlaceholder("Search people").fill(admin.username);
  await page.locator(".search-result-item").click();
  // The app reloads the page once the conversation exists.
  await connected(page, () => page.locator(".next-button").click());
  await page.locator(".conversation-item").first().click();
  await expect(page.getByText("Live", { exact: true })).toBeVisible();

  // The other browser opens the conversation while its socket is still connecting.
  let connect = () => {};
  const held = new Promise<void>(resolve => connect = resolve);
  await other.routeWebSocket(/\/api\/v1\/ws/, async ws => {
    await held;
    ws.connectToServer();
  });
  await other.goto("/messages");
  await other.locator(".conversation-item").first().click();
  await expect(other.getByText("Offline", { exact: true })).toBeVisible();
  connect();
  await expect(other.getByText("Live", { exact: true })).toBeVisible();

  const greeting = `hello ${Date.now()}`;
  await page.getByPlaceholder("Start a new message").fill(greeting);
  await page.keyboard.press("Enter");
  await expect(other.locator(".message-item.incoming", { hasText: greeting })).toBeVisible();

  await other.getByPlaceholder("Start a new message").fill(`reply to ${greeting}`);
  await other.keyboard.press("Enter");
  await expect(page.locator(".message-item.incoming", { hasText: `reply to ${greeting}` })).toBeVisible();
});

test("the sender is told each time a message cannot be checked", async ({ page }) => {
  await signIn(page, alice);
  await openMessages(page);
  await page.locator(".conversation-item").first().click();
  const notSent = page.getByText("Your message was not sent: the spam check is unavailable.");
  for (const attempt of [1, 2]) {
    await page.getByPlaceholder("Start a new message").fill(`[filter down] ${attempt}`);
    await page.keyboard.press("Enter");
    await expect(notSent).toBeVisible();
    await expect(page.locator(".message-item", { hasText: "[filter down]" })).toHaveCount(0);
    await page.getByRole("button", { name: "Close" }).click();
    await expect(notSent).toBeHidden();
  }
});

async function openSecondBrowser(browser: Browser) {
  const page = await (await browser.newContext()).newPage();
  await prepare(page);
  return page;
}

const openMessages = (page: Page) => connected(page, () => page.goto("/messages"));

// Waits for the socket and its first event.
async function connected(page: Page, open: () => Promise<unknown>) {
  const socket = page.waitForEvent("websocket", ws => ws.url().includes("/api/v1/ws"));
  await open();
  await (await socket).waitForEvent("framereceived");
}
