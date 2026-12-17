# Stack and isolated local runbook

## Application and tooling

| Layer | Reference baseline | Rebuild direction |
|---|---|---|
| UI | React 18.2, React DOM 18.2, React Router 6.22, JavaScript/JSX | Retain React browser routes and shared components. Bundle a clean single-page app. |
| Build/test | Create React App / react-scripts 5.0.1, Jest, Node/npm | Choose and record the new bundler. A fresh Vite front end is an acceptable clean-room choice if routing, same-origin output and tests match. Use Node 22+ for Nexus. |
| Design | Tailwind 3.4.17, shadcn New York neutral with CSS variables, Radix Dialog/Slot, Lucide 0.344, qrcode.react 4.2, class-variance-authority/clsx/tailwind-merge | Write fresh components using the specification. Make buttons, dialogs, navigation, focus and status styles share one theme. |
| Server | Go 1.22 module, Gin 1.9.1, lib/pq 1.10.9, UUID 1.6, bcrypt | Keep transaction-oriented service boundaries, JSON API and private media handlers. |
| Data | PostgreSQL 15 Alpine with a durable Docker volume | Allocate a new project name, port and volume, with explicit checksummed migrations. Seed only the new demo. |
| Delivery | Same-origin Go serving the built React frontend and JSON API | Operate a complete stack at one URL. Serve static assets and non-API SPA deep links. Never send SPA HTML for unknown API routes. |
| Provider | Sarvam 105B Conversations / Saaras v4 / Bulbul v4 Flash selected in the predecessor | Configure provider IDs server-side. Add fixture adapters for predictable tests. Request only the data each provider needs. |
| Media | Private local filesystem, SQL metadata and guarded playback | Use an independent ignored root. Test scoped reads, interrupted writes and pending cleanup. |
| Browser checks | Chrome desktop and responsive widths, mocked and actual synthetic variants | Test Chromium at 320, 390, 768, 834 and 1440px, with physical Android Chrome/iOS Safari tracked separately. |

## New local defaults

Proposed Buildathon defaults are app **http://localhost:18080/demo**, health **http://localhost:18080/healthz**, PostgreSQL bound to **127.0.0.1:25432**, database **deskfirework_demo**, Compose project **deskfirework-local**, and a fresh **deskfirework_pgdata** volume. Record any port change in the new build log and generate QR URLs from the verified app origin. Keep staff and caller on the same origin by default. A real phone needs a reachable HTTPS origin or suitable browser secure context and a fresh QR for that origin.

Provision credentials through a local ignored file or secret store. Configuration should name the database URL, listen address, demo mode and synthetic site code, browser base URL, private media directory, extraction/STT/TTS providers and model names, rate/timeout settings and feature flags. Use distinct, local-only account credentials and require authentication even under the demo chooser. Keep browser assets free of API secrets.

## Startup acceptance

1. Check if the new stack is already healthy and matches the new source/build. Otherwise start the Docker engine, start the new PostgreSQL service, and wait for readiness. Verify effective port, container and volume.
2. Apply fresh explicit migrations against the new DB, seed only if requested for a fresh local environment, compile the browser bundle, and start the Go process. Record the new build identity.
3. Check HTTP 200 at /demo and /healthz with ready=true and database=connected. Confirm SPA deep links, scoped API paths and DB migration state. Preserve durable synthetic requests through restarts. A provider test is a separate bounded check.
4. Run Go unit and isolated PostgreSQL integration suites, browser component checks, and the milestone-specific end-to-end test. Capture honest results with dimensions, locale and audio method.

The reference app ran at port 8080 with its own PostgreSQL and volume. Historical notes about those services are evidence only. Starting the rebuild means bringing up the new database and new application together.
