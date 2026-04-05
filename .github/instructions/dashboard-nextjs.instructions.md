---
description: "Use when writing Next.js code for the admin dashboard. Covers shadcn/ui patterns, server vs client components, and API integration."
applyTo: "web/admin/**"
---

# Admin Dashboard Conventions (Next.js)

- Server components by default — only add `'use client'` when interactivity is needed
- shadcn/ui for all UI primitives (tables, forms, dialogs, cards, buttons)
- API calls: use server actions or route handlers — never call Go API from client-side
- Money display: always format paisa → NPR (`(amount / 100).toLocaleString('en-NP')`)
- Data tables: shadcn DataTable pattern with server-side pagination
- Destructive actions (blacklist, suspend, approve): require confirmation dialog
- Environment variables for API URLs — never hard-code
- TypeScript strict mode — no `any` types
