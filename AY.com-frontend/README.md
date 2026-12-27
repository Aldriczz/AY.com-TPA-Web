# AY.com web client

The Svelte 5 and TypeScript client of AY.com, built with Vite. It expects the API gateway on
`http://localhost:8080`, and is served on `http://localhost:5173`.

```sh
npm ci
npm run dev        # development server
npm run check      # type check
npm run build      # production build
npm run test:e2e   # Playwright, see the main README first
```

The [main README](../README.md) explains how to run the whole system, the tests and the known limits.
The images in `public/demo` are generated placeholders for the demo accounts and communities.
