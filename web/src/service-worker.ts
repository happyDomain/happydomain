/// <reference types="@sveltejs/kit" />
/// <reference no-default-lib="true"/>
/// <reference lib="esnext" />
/// <reference lib="webworker" />

import { build, files, version } from '$service-worker';

// The global scope of a service worker, that TypeScript only knows as a
// worker: checked on its own, see tsconfig.sw.json.
const sw = self as unknown as ServiceWorkerGlobalScope;

// Create a unique cache name for this deployment
const CACHE = `cache-${version}`;

// Derive base path from SW scope (e.g. "https://example.com/subpath/" → "/subpath")
const BASE = new URL(sw.registration.scope).pathname.replace(/\/$/, '');

const ASSETS = [
    ...build, // the app itself
    ...files  // everything in `static`
];

sw.addEventListener('install', (event) => {
    // Create a new cache and add all files to it
    async function addFilesToCache() {
        const cache = await caches.open(CACHE);
        await cache.addAll(ASSETS);
    }

    event.waitUntil(addFilesToCache());
});

sw.addEventListener('message', (event) => {
    if (event.data === 'SKIP_WAITING') {
        console.log("SKIP_WAITING");
        sw.skipWaiting();
    }
});

sw.addEventListener('activate', (event) => {
    console.log(`%c SW ${version} `, 'background: #ddd; color: #0000ff')

    // Remove previous cached data from disk
    async function deleteOldCaches() {
        for (const key of await caches.keys()) {
            if (key !== CACHE) {
                await caches.delete(key);
                console.log(`%c Cleared ${key}`, 'background: #333; color: #ff0000')
            }
        }
    }

    if (caches) {
        event.waitUntil(deleteOldCaches());
    }
});

sw.addEventListener('fetch', (event) => {
    // ignore POST requests etc
    if (event.request.method !== 'GET') return;

    async function respond() {
        const url = new URL(event.request.url);
        const cache = await caches.open(CACHE);
        const pathname = BASE && url.pathname.startsWith(BASE)
            ? url.pathname.slice(BASE.length)
            : url.pathname;

        // `build`/`files` can always be served from the cache
        if (ASSETS.includes(pathname)) {
            // Strip query string for asset cache lookup (assets are keyed by pathname only)
            const cacheKey = url.search.length
                ? new Request(url.origin + url.pathname)
                : event.request;
            const responseFromCache = await cache.match(cacheKey);
            if (responseFromCache) {
                return responseFromCache;
            }
            // Fall back to network if not yet in cache (e.g. install race condition)
            return fetch(event.request);
        }

        if (
            pathname.startsWith("/api/providers/_specs") ||
                pathname.startsWith("/api/service_specs/")
        ) {
            // cache first
            const responseFromCache = await caches.match(event.request);
            if (responseFromCache) {
                return responseFromCache;
            }

            const response = await fetch(event.request);
            if (response.status === 200) {
                await cache.put(event.request, response.clone());
            }

            return response;
        }

        // for everything else, try the network first, but
        // fall back to the cache if we're offline
        try {
            const response = await fetch(event.request);

            if (response.status === 200 && !pathname.startsWith("/api/auth")) {
                await cache.put(event.request, response.clone());
            }

            return response;
        } catch {
            return (await cache.match(event.request)) ?? Response.error();
        }
    }

    event.respondWith(respond());
});
