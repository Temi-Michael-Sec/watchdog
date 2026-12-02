# web

The Watchdog dashboard. Next.js App Router, Tailwind v4, TypeScript.

There is no bundled sample data, so this needs the Go API running to show
anything. From the repository root:

```bash
make dev
```

That starts the API on :8080 and this on :3000, and writes `.env.local` if it is
missing. See the [root README](../README.md).
