# L2 Academy Frontend

The web client for L2 Academy, a learning platform for English, TOEFL ITP and UTBK tryouts. It is built with Next.js 16 (App Router), React 19 and Tailwind CSS 4, and it talks to the Go API in `../backend`.

Designed and built by [adyuta447](https://github.com/adyuta447).

## Requirements

* Node.js 20 or newer
* npm
* The Go API running locally (see `../backend`) for any page that needs data

## Getting started

```bash
npm install
npm run dev
```

The app runs at http://localhost:3000. The landing pages and the auth screens render without the API. Every other page needs the API to be up.

To start the full stack from the repository root:

```bash
docker compose up -d                 # PostgreSQL
cd backend && go run ./cmd/api       # API on :8080
cd frontend && npm run dev           # web on :3000
```

## Scripts

| Command | What it does |
| --- | --- |
| `npm run dev` | Development server with Turbopack |
| `npm run build` | Production build |
| `npm run start` | Serves the production build |
| `npm run lint` | ESLint |

## Environment

All variables are optional. Put them in `.env.local` when the defaults do not fit.

| Variable | Default | Used for |
| --- | --- | --- |
| `API_URL` | `http://localhost:8080` | Where the Go API listens. Used by the `/api` proxy and by server side data loading |
| `APP_URL` | `http://localhost:3000` | Public URL of the site, used for canonical links and Open Graph images |
| `DEMO_MODE` | off | Set to `true` to run without the Go API. Any email and password logs in, an email starting with `admin` logs in as admin, and the dashboard shows sample data. Restart the dev server after changing it |

## Project structure

```
src/
  app/            Routes (App Router)
    (landing)/    Public pages: home, about, blog
    (auth)/       Login, register, password reset, email verification
    (app)/        Signed in area: dashboard, profile, settings, tryouts, admin
  components/
    atoms/        Smallest landing pieces: buttons, pixel sprites, nav links
    molecules/    Landing pieces built from atoms: cards, scenes, FAQ items
    organisms/    Full landing sections: hero, programs, footer
    pages/        The screen for each route, rendered by app/**/page.tsx
    ui/           Shared UI primitives (Radix based)
  hooks/          Client hooks (forms, auth, motion, mobile menu)
  layouts/        App shell, auth, settings and landing layouts
  lib/
    api/          API endpoints and request helpers
    landing/      Landing copy, metadata and motion helpers
  routes/         Page URL helpers
  styles/         app.css (Tailwind and theme) and landing.css
  types/          Shared TypeScript types
public/           Fonts, images, favicons
```

The landing and dashboard UI follow atomic design. Put new landing work in the right level: a single element goes in `atoms`, a group of atoms in `molecules`, a whole section in `organisms`.

## How pages work

Each route in `src/app` is a thin server component. It loads data from the API, then renders a screen from `src/components/pages`:

```tsx
export default async function Page() {
    const props = await apiGet<ComponentProps<typeof Dashboard>>(api.dashboard);

    return (
        <AppLayout breadcrumbs={[{ title: 'Dashboard', href: dashboard() }]}>
            <Dashboard {...props} />
        </AppLayout>
    );
}
```

`apiGet` runs on the server and forwards the browser cookies, so the session travels with the request. It handles a few responses for you:

* a `redirect` field in the body sends the user to that URL
* `401` sends the user to `/login`
* `404` renders the not found page

The `(app)` layout checks the session first and sends guests to `/login`.

## Talking to the API

The browser calls the Go API directly at `API_URL` (`next.config.ts` copies it to `NEXT_PUBLIC_API_URL`), with cookies, so the API must allow the `APP_URL` origin (CORS). The frontend and API must share a hostname, such as `localhost:3000` and `localhost:8080`, so server-rendered pages receive the host-only session cookies. Separate subdomains do not share these cookies. Demo mode keeps `/api/*` on this origin; non-demo mode forwards only `/api/auth/email/verify` to preserve verification-email links.

All API paths live in `src/lib/api/endpoints.ts`, and all page URLs live in `src/routes/index.ts`. Import from these files instead of writing paths by hand.

For actions in the browser, use the helpers that already exist:

| Helper | Use it for |
| --- | --- |
| `useForm` (`hooks/use-form.ts`) | Controlled forms with `data`, `errors`, `processing` and `post`, `put`, `patch`, `delete` |
| `<Form>` (`components/form.tsx`) | Uncontrolled forms that read their fields on submit |
| `useVisit` (`hooks/use-visit.ts`) | One off actions such as logout or delete buttons |
| `apiRequest` (`lib/api/request.ts`) | Raw requests when none of the above fit |

These helpers expect the API to answer in JSON:

* a `message` field is shown as a toast
* a `redirect` field navigates to that URL, otherwise the current page refreshes
* `422` returns `{ message, errors: { field: "text" } }`, and the errors appear next to their fields

The current backend is a boilerplate that only serves `/api/health`. The rest of the contract in `endpoints.ts` still has to be built on the Go side.

## Auth

`src/lib/auth.ts` loads the signed in user from `/api/auth/me` on the server. The root layout passes the result to `AuthProvider`. In client components:

* `useAuth()` returns the auth state, where the user may be `null`
* `useUser()` returns the user and throws for guests, so use it only inside the signed in area

When the API cannot be reached, the app treats the visitor as a guest.

## Styling

* Tailwind CSS 4, configured in `src/styles/app.css`
* Landing pages also load `src/styles/landing.css`, which holds the pixel art look, design tokens and motion
* Pixel sprites in `components/atoms/pixel-art/*.svg` are imported as raw SVG strings (see the Turbopack rule in `next.config.ts`)
* Motion uses GSAP and Lenis, and respects `prefers-reduced-motion`
* The theme (light, dark, system) is applied before the first paint by an inline script in the root layout

## Conventions

* Add `'use client'` only to components that use state, effects, events or browser APIs
* Set page titles with the `metadata` export. Use a `<title>` element only when the title depends on data
* Landing pages build their metadata with `landingMetadata()` from `src/lib/landing`
* Keep the copyright header at the top of every landing file

## License

The landing design and its frontend code are the work of adyuta447. All rights are reserved. See `src/components/LICENSE` for exactly what is covered and which fonts and photos come under their own licenses.
