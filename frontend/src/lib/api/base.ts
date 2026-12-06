// next.config.ts copies API_URL from .env into NEXT_PUBLIC_API_URL, so the browser and the server use the same value.
// Empty means same origin (demo mode).
export const apiUrl = process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080';

/** Media and avatar URLs come back from the API as "/api/…" paths; point them at the API host. */
export const apiSrc = (path: string | null | undefined): string | undefined => (path?.startsWith('/api/') ? apiUrl + path : (path ?? undefined));
