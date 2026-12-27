# AY.com

A social network with threads, communities, direct and group messaging, notifications and an admin
panel. The backend is eight Go services that talk over gRPC, behind an HTTP and WebSocket gateway.
The web client is Svelte 5, and a small Flask service classifies chat messages as spam.

## Architecture

```mermaid
flowchart LR
    web[Svelte client] -->|HTTP, WebSocket| gw[API gateway<br/>Gin]
    gw -->|HTTP| spam[Spam filter<br/>Flask, Naive Bayes]
    gw -->|gRPC| auth & user & thread & message & community & notification

    auth[auth] --> user[user]
    user --> userdb[(Postgres)]
    thread[thread] --> threaddb[(Postgres)]
    message[message] --> messagedb[(Postgres)]
    community[community] --> communitydb[(Postgres)]
    notification[notification] --> notificationdb[(Postgres)]

    user & thread & message & community -->|media| supabase[supabase] --> storage[(Supabase Storage)]
    auth & user & thread -->|events| mq{{RabbitMQ}}
    mq --> email[email] & notification
    auth & user & thread & community -.->|cache, codes| redis[(Redis)]
    prom[Prometheus] -->|scrape :9091| gw
    grafana[Grafana] --> prom
```

Each service that stores data owns its database. The `.proto` contracts are in
`AY.com-backend/common/proto`.

## Access control

- The gateway takes the acting user from the verified access token, never from the request body.
- Admin routes, "own resource only" routes and community moderator routes are guarded by middleware in
  `services/api-gateway/internal/middleware/authorization.go`. A failed role lookup refuses the request.
- Thread ownership and join-request moderation are enforced again in the service that owns the data.
- Joining a conversation over WebSocket requires being a participant, and browsers may only connect from
  the web client's origin.
- Resetting a password requires the security answer in the same request.

## Rate limits

The gateway counts attempts in Redis before it knows their outcome, so parallel guesses are counted too.
A refused attempt gets `429`, a `Retry-After` header and a message the client shows. The code is in
`services/api-gateway/internal/handlers/rate_limit.go`.

| What | Per account | Per client address | Window | If Redis is down |
| --- | --- | --- | --- | --- |
| Password login | 10 | 50 | 15 minutes | Allowed, and logged as an error |
| Security answer (validate and reset share one count) | 5 | 20 | 1 hour | Refused with `503` |
| Emailed verification code | 5 | 20 | 15 minutes | Refused with `503` |

- A correct password, answer or code clears the account's count, but never the address's.
- Login stays open without Redis so that an outage does not lock everyone out. Security answers are easy to
  guess and give the account away, so they are refused.
- The client address is the TCP peer. `X-Forwarded-For` is ignored because any client can set it. IPv6
  addresses are counted per /64 network.

## Run it

You need Docker, and Node 20 for the web client.

```sh
cp AY.com-backend/.env.example AY.com-backend/.env      # then fill it in
cp AY.com-frontend/.env.example AY.com-frontend/.env
docker compose up --build

cd AY.com-frontend
npm ci
npm run dev
```

| What | Where |
| --- | --- |
| Web client | http://localhost:5173 |
| API and Swagger | http://localhost:8080/swagger/index.html |
| Grafana dashboard | http://localhost:3000/d/ay-gateway |
| Prometheus | http://localhost:9090 |

A service creates its tables and demo data the first time it starts on an empty database. Media upload,
email and Google sign-in need real Supabase, SMTP and Google credentials; the rest works without them.

## Test

```sh
cd AY.com-backend
go vet ./...
go test ./...
```

The repository tests need Postgres, and one rate limit test needs Redis. They are skipped without them. Each
repository test runs in its own temporary schema.

```sh
docker run -d --rm --name ay-test-db -e POSTGRES_PASSWORD=postgres -p 127.0.0.1:55432:5432 postgres:15-alpine
docker run -d --rm --name ay-test-redis -p 127.0.0.1:56380:6379 redis:latest
TEST_REDIS_ADDR=localhost:56380 \
TEST_DATABASE_URL="postgres://postgres:postgres@localhost:55432/postgres?sslmode=disable" go test ./...
```

### End to end

Playwright starts the Go services and the web client as local processes, on their usual ports, so stop the
compose stack first. Only Postgres, Redis and RabbitMQ run in containers.

```sh
cd AY.com-frontend
npm run check
npx playwright install chromium
docker compose -f e2e/compose.yaml up -d --wait
npm run test:e2e
docker compose -f e2e/compose.yaml down -v      # also resets the rate limits between runs
```

The suite covers sign-in, posting a thread, an ordinary user refused the admin area, the login limit, the
admin's community requests, live chat between two browsers and what a sender sees when the spam filter is
down. It uses invented secrets and does not load the `.env` files. Two things are replaced: Google's captcha
script, inside the test browser only, and the spam classifier, by a stub. The login page has no test mode.

GitHub Actions builds, vets and tests the backend with the race detector, Postgres and Redis, type-checks and
builds the web client, runs the end-to-end suite, and builds every backend image.

## Kubernetes

**Never run.** The manifests in `k8s` have only been rendered with `kubectl kustomize`. No cluster has run them,
and neither has the workflow draft in `k8s/kind-workflow.yml`.

- `k8s/base` holds the gateway, the eight Go services and the spam filter. Settings that are the same for many
  services are in `k8s/base/patches`: a non-root user with a read-only file system, resource requests and limits,
  and probes.
- `k8s/kind` adds Postgres, Redis and RabbitMQ without storage, for a temporary [kind](https://kind.sigs.k8s.io)
  cluster. With `k8s/base` alone you provide them. Redis must be reachable as `redis-service`.
- Every secret value comes from a Secret called `ay-com`, which is not in the repository. The workflow draft shows
  how to create it, with all its keys.

```sh
kubectl kustomize k8s/kind      # prints the result, contacts no cluster
```

The draft builds the images, starts a kind cluster in GitHub Actions and signs in as a demo user through the
gateway. To turn it on, move it to `.github/workflows/kind.yml`.

What to know before using the manifests:

- Each service has one replica. The gateway keeps open chat connections in memory, and two copies of a service
  that start on an empty database would both create its tables.
- The gRPC services have no health endpoint, so their probes only check the port. The email service has no port
  and no probe.
- The resource amounts are estimates.
- There is no Ingress, and the web client is not included.

## Known limits

- The captcha is checked only in the browser, and uses Google's public test key. The rate limits are what stops
  scripted guessing.
- Anyone can use up the login attempts of an account they know the email of, and so block its sign-in for up to
  15 minutes.
- Behind a reverse proxy, all clients would share one address limit until the gateway is told to trust it.
- The client asks for the emailed code before it registers an account, but the register endpoint does not check
  that this happened. Sending codes has no rate limit.
- Services talk to each other over plaintext gRPC.
- The allowed browser origin is fixed to `http://localhost:5173`.
