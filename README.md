# Inertia.js v3 Kitchen Sink, on Laravel Go

A port of the official [Inertia.js v3 demo](https://github.com/inertiajs/demo-v3) to [Laravel Go](https://laravel.com/go). The Vue frontend is the original demo's. The backend, including authentication, the mini CRM, and every feature page's server side, is a Laravel Go application.

## Tech Stack

- **Laravel Go** (beta) with SQLite
- **Inertia.js v3** (`@inertiajs/vue3`)
- **Vue 3** with Composition API and TypeScript
- **Tailwind CSS 4** + shadcn-vue
- **Laravel Reverb**, built into Laravel Go, for live props
- **Vite+** for building, linting, and formatting (`npm run check`)

## What's Inside

### Mini CRM

Dashboard, contacts, organizations, and notes, behind a session login (`test@example.com` / `password`), in `handlers/{dashboard,contacts,organizations,sessions}`.

Logging in works as the original's Fortify setup does: email addresses are matched whatever their case, "remember me" keeps the user logged in, guests return to the page they asked for, and five failed attempts a minute for an email address and IP address lock the form.

### Feature Showcase

Every page links to its Vue component and the Go handler behind it.

| Category | Pages |
| --- | --- |
| **Forms** | useForm, Form Component, File Uploads, Validation, Precognition, Optimistic Updates, useFormContext, Dotted Keys, Wayfinder |
| **Navigation** | Links, Preserve State, Preserve Scroll, View Transitions, History Management, Async Requests, Instant Visits, URL Fragments, Manual Visits, Redirects, Scroll Management, QUERY Visits |
| **Data Loading** | Deferred Props, Partial Reloads, Infinite Scroll, When Visible, Polling, Prop Merging, Optional Props, Once Props, Big Integers, Live Props |
| **Prefetching** | Link Prefetch, Stale While Revalidate, Manual Prefetch, Cache Management |
| **State** | Remember, Flash Data, Shared Props |
| **Layouts** | Persistent Layouts, Nested Layouts, Head Component, Layout Props |
| **Events & Lifecycle** | Global Events, Visit Callbacks, Progress Bar, Inertia.once, Location Event |
| **Error Handling** | HTTP Exceptions, Network Errors |
| **HTTP** | useHttp |

Pages with server logic have a handler package under `handlers/features/`, named after the page, such as `handlers/features/forms/useform`. Pages without any are registered with `route.Inertia(..)` in `routes/web.go`.

## Where Laravel Go Differs

Most of the demo maps directly onto Laravel Go, including the pieces the Laravel Rust port had to build: `QUERY` routes work natively, since Laravel Go routes with Go's `net/http` patterns, which accept any method. A few pieces of Laravel PHP still have no Laravel Go counterpart, so this app builds them:

- **Precognition.** `support/precognitive` provides `precognitive.Validate[T]`, which validates like `r.Validate` and answers `Precognition: true` requests with a `204` or a `422` holding the errors of the fields in `Precognition-Validate-Only`.
- **Wayfinder.** `scripts/wayfinder.mjs` reads `laravel route:list --json` and writes typed route helpers to `resources/js/wayfinder`, one module per Go handler package, so `app/handlers/contacts.Show` becomes `show` in `@/wayfinder/contacts`. Vite regenerates them when the routes or handlers change. Model types live in `resources/js/types/models.ts`.
- **Faking a deploy.** Laravel Go checks the asset version before the handler runs, so the location event demo's handler answers with the `409` and `X-Inertia-Version` header a real version mismatch produces.
- **Server errors in debug mode.** Laravel Go shows its debug page for server failures while `APP_DEBUG` is on, so the HTTP exceptions demo's `500` is an error with its own `Respond` method, which renders the `ErrorPage` component.
- **Demo latency.** The pages that show off loading states pause on purpose. `support/latency` skips the pauses when `DEMO_LATENCY=false`, as the tests set it.

## Setup

You need Go 1.27 or later, Node.js, and the [Laravel CLI](https://laravel.com/go/docs/installation#installing-the-laravel-cli).

```shell
npm install
cp .env.example .env
laravel key:generate
laravel migrate:fresh --seed
npm run wayfinder
```

## Development

```shell
laravel dev
```

`laravel dev` runs the `dev` script in `package.json` (also runnable as `npm run dev`), which starts the application, a queue worker, the Reverb WebSocket server, and Vite. Unlike a new Laravel Go application's script, this one includes Reverb, which live props need. Visit `http://127.0.0.1:8000` and log in with the pre-filled credentials.

To replace the demo data without signing anyone out, run `laravel demo:reset`. The scheduler also runs it daily, and open pages notice through the `demoResetAt` live prop.

Some hosts reject the `QUERY` method, such as Laravel Cloud. Set `DEMO_QUERY_METHOD=false` to hide the demos that send it.

## Testing

```shell
go test ./...           # feature tests for every page and endpoint
go vet ./...
npm run types:check     # vue-tsc
npm run check           # lint and format
```
