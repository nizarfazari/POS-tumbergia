# Admin POS

A modern Point of Sale (POS) admin dashboard built with Vue 3. It provides an intuitive interface for managing restaurant/retail operations including menu management, cashier operations, order tracking, table management, accounting, and reporting.

## Tech Stack

- **Framework:** [Vue 3](https://vuejs.org/) (Composition API + `<script setup>`)
- **Build Tool:** [Vite](https://vitejs.dev/)
- **Language:** [TypeScript](https://www.typescriptlang.org/)
- **State Management:** [Pinia](https://pinia.vuejs.org/)
- **Routing:** [Vue Router](https://router.vuejs.org/)
- **Styling:** [Tailwind CSS](https://tailwindcss.com/)
- **Linting:** ESLint + Oxlint
- **Formatting:** Prettier

## Features

- **Dashboard** — Overview of business metrics and key insights
- **Menu** — Manage products, categories, and pricing
- **Cashier** — Process sales and transactions
- **Orders** — View and manage customer orders
- **Reports** — Sales and performance analytics
- **Tables** — Manage floor tables and seating
- **Accounting** — Track financial records
- **Settings** — System configuration and preferences
- **Authentication** — Login and register pages with route guards

## Project Structure

```
frontend/
├── src/
│   ├── components/     # Reusable Vue components (e.g., PageNavbar)
│   ├── views/          # Page-level views (Dashboard, Cashier, Orders, etc.)
│   ├── router/         # Vue Router configuration with auth guards
│   ├── stores/         # Pinia stores (auth, pos, counter)
│   ├── assets/         # Global styles and static assets
│   ├── App.vue         # Root layout with sidebar navigation
│   └── main.ts         # Application entry point
├── public/             # Static public assets
├── index.html          # HTML entry point
├── vite.config.ts      # Vite configuration with path aliases
├── tailwindcss.config  # Tailwind CSS v4 (via @tailwindcss/vite)
└── package.json
```

## Prerequisites

- **Node.js:** `^20.19.0 || >=22.12.0`
- **Package Manager:** [Bun](https://bun.sh/) (recommended), or npm/yarn/pnpm

## Setup

```sh
bun install
```

## Development

```sh
# Start dev server with hot reload
bun dev

# Type-check and build for production
bun run build

# Preview production build locally
bun preview

# Run type checking
bun run type-check

# Run all linters (oxlint + eslint)
bun run lint

# Format code with Prettier
bun run format
```

## IDE Setup

We recommend [VS Code](https://code.visualstudio.com/) with the official [Vue extension](https://marketplace.visualstudio.com/items?itemName=Vue.volar) (Volar) for the best TypeScript support in `.vue` files.

### Browser DevTools

- **Chromium-based** (Chrome, Edge, Brave): [Vue.js devtools](https://chromewebstore.google.com/detail/vuejs-devtools/nhdogjmejiglipccpnnnanhbledajbpd)
- **Firefox:** [Vue.js devtools](https://addons.mozilla.org/en-US/firefox/addon/vue-js-devtools/)

## Routing & Auth

- Public routes: `/login`, `/register`
- Protected routes: `/dashboard`, `/menu`, `/cashier`, `/orders`, `/reports`, `/tables`, `/accounting`, `/settings`
- Unauthenticated users are redirected to `/login`; authenticated users hitting public pages are redirected to `/dashboard`.

## License

[Specify your license here]
