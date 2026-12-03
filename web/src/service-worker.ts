/// <reference types="@sveltejs/kit" />
/// <reference no-default-lib="true"/>
/// <reference lib="esnext" />
/// <reference lib="webworker" />

import { build, files, version } from '$service-worker';

import {
    API_CACHE_PREFIX,
    apiCachePolicy,
    freshness,
    isOwnShell,
    isPublicApi,
    mayStore,
    minimalUser,
    ownerMark,
    ownerOf,
    purgeApiCaches,
    stamped,
    type ApiCachePolicy,
    type MinimalUser,
} from '$lib/offline-cache';

// The global scope of a service worker, that TypeScript only knows as a
// worker: checked on its own, see tsconfig.sw.json.
const sw = self as unknown as ServiceWorkerGlobalScope;

// The app itself: replaced as a whole by each deployment.
const CACHE = `cache-${version}`;

// What was kept of the API for the logged in user, see $lib/offline-cache.
// Purged on login and logout. The answers the same for everyone live in CACHE.
const API_CACHE = `${API_CACHE_PREFIX}${version}`;

// Derive base path from SW scope (e.g. "https://example.com/subpath/" → "/subpath")
const BASE = new URL(sw.registration.scope).pathname.replace(/\/$/, '');

const ASSETS = [
    ...build, // the app itself
    ...files  // everything in `static`
];

// Every page of the interface is the same index.html, in which the server
// injects its configuration: kept once, it stands for any page offline.
const SHELL = `${BASE}/`;

// Where the logged in user is asked for, and kept in its minimal form.
const AUTH = `${BASE}/api/auth`;

// Who the API cache belongs to, see ownerMark. Never asked for by the page,
// unlike AUTH: offline, the page is never handed this mark for a user.
const OWNER = `${BASE}/__sw/api-owner`;

// Answers of a proxy that cannot reach the server: a reason to fall back to
// what was kept, as when the network is down.
const UNREACHABLE = [502, 503, 504];

// isShell tells whether response is the interface itself, worth keeping.
function isShell(response: Response): boolean {
    return response.status === 200 && !response.redirected && response.type === 'basic'
        && !!response.headers.get('Content-Type')?.startsWith('text/html');
}

sw.addEventListener('install', (event) => {
    async function addFilesToCache() {
        const cache = await caches.open(CACHE);
        await cache.addAll(ASSETS);

        // The interface works without it, until the next visit stores it.
        try {
            const shell = await fetch(SHELL);
            if (isShell(shell)) {
                await keepShell(cache, shell);
            }
        } catch {
            // offline during install
        }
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
            if (key !== CACHE && key !== API_CACHE) {
                await caches.delete(key);
                console.log(`%c Cleared ${key}`, 'background: #333; color: #ff0000')
            }
        }
    }

    if (caches) {
        event.waitUntil(deleteOldCaches());
    }
});

// markIn reads the mark of the API cache, see ownerMark, or null without one.
async function markIn(cache: Cache): Promise<string | null> {
    const mark = await cache.match(OWNER);
    return mark ? mark.text().catch(() => null) : null;
}

// currentMark reads the mark of the API cache, without creating the cache.
async function currentMark(): Promise<string | null> {
    const mark = await caches.match(OWNER, { cacheName: API_CACHE });
    return mark ? mark.text().catch(() => null) : null;
}

// purgeApi drops all that was kept of the API, the mark of its owner
// included.
async function purgeApi(): Promise<void> {
    await purgeApiCaches(caches);
}

// keep stores response in cache. Keeping is a bonus: a failure (quota, Vary:
// *) must never fail the response the page is waiting for, nor delay it, so
// it runs in event.waitUntil once the response is handed over.
async function keep(cache: Cache, key: RequestInfo, response: Response): Promise<boolean> {
    try {
        await cache.put(key, response);
        return true;
    } catch (err) {
        console.warn('Unable to keep in cache:', err);
        return false;
    }
}

// keepFor stores response in the API cache only while it still bears mark.
// The mark is read from the very cache written to: if a purge deletes it in
// between, the answer goes to the deleted cache, out of reach, and a claim
// leaves its mark in a new cache only once the previous one is deleted.
async function keepFor(mark: string, key: RequestInfo, response: Response): Promise<boolean> {
    const cache = await caches.open(API_CACHE);
    if ((await markIn(cache)) !== mark) return false;
    return keep(cache, key, response);
}

// Where the answers of the API are kept.
interface Store {
    match(key: RequestInfo): Promise<Response | undefined>;
    put(key: RequestInfo, response: Response): Promise<boolean>;
}

// The answers the same for everyone live with the app, which no login or
// logout purges, and which each deployment replaces.
const publicStore: Store = {
    match: (key) => caches.match(key, { cacheName: CACHE }),
    put: async (key, response) => keep(await caches.open(CACHE), key, response),
};

// userStore opens the API cache for a request about to be sent: whatever it
// answers is only stored if the cache still belongs to the same claim, and
// nothing is stored while it belongs to no one.
async function userStore(): Promise<Store> {
    const mark = await currentMark();
    if (!mark) {
        return { match: async () => undefined, put: async () => false };
    }
    return {
        match: (key) => caches.match(key, { cacheName: API_CACHE }),
        put: (key, response) => keepFor(mark, key, response),
    };
}

// networkFirst asks the server, and falls back to what lookup finds when it
// cannot be reached. fromCache tells which one answered.
async function networkFirst(
    request: Request,
    lookup: () => Promise<Response | undefined>,
): Promise<{ response: Response; fromCache: boolean }> {
    let response: Response;
    try {
        response = await fetch(request);
    } catch (err) {
        const cached = await lookup();
        if (cached) return { response: cached, fromCache: true };
        throw err;
    }

    if (UNREACHABLE.includes(response.status)) {
        const cached = await lookup();
        if (cached) return { response: cached, fromCache: true };
    }

    return { response, fromCache: false };
}

// respondApi serves the API GET requests that may be answered offline,
// storing its successful answers.
async function respondApi(event: FetchEvent, policy: ApiCachePolicy, shared: boolean): Promise<Response> {
    const request = event.request;
    const store = shared ? publicStore : await userStore();

    // The user data is kept in the API cache, where the logout purges it, and
    // not in the HTTP cache of the browser, which would outlive the session.
    const fromNetwork =
        policy === 'network' ? new Request(request, { cache: 'no-store' }) : request;

    // The user data is always asked to the server first: the kept answer is
    // only looked up when the server cannot be reached.
    const cached = policy === 'network' ? undefined : await store.match(request);
    if (cached) {
        // No need to ask for what cannot have changed.
        if (policy === 'immutable') return cached;

        // An answer with a lifetime (the icons) is served as kept, even past
        // it: then it is refreshed in the background, for the next display.
        const fresh = freshness(cached);
        if (fresh === 'fresh') return cached;
        if (fresh === 'stale') {
            event.waitUntil(refresh(store, request, fromNetwork));
            return cached;
        }
    }

    const { response, fromCache } = await networkFirst(fromNetwork, () => store.match(request));
    if (!fromCache && mayStore(response)) {
        event.waitUntil(store.put(request, stamped(response.clone())));
    }

    return response;
}

// refresh asks the server again for an answer kept past its lifetime. Out of
// reach, the kept one simply stays.
async function refresh(store: Store, key: RequestInfo, request: Request): Promise<void> {
    try {
        const response = await fetch(request);
        if (mayStore(response)) await store.put(key, stamped(response));
    } catch {
        // offline: try again on the next display
    }
}

// claim makes the API cache belong to user, the one the server answered with.
// What another user, or no one, filled it with is purged and a new mark is
// left: the answers asked for under the previous one are no longer stored.
// The user is kept as well, so that the interface starts offline.
async function claim(user: MinimalUser): Promise<void> {
    const text = JSON.stringify(user);
    let cache = await caches.open(API_CACHE);
    if (ownerOf(await markIn(cache)) !== user.id) {
        await purgeApi();
        cache = await caches.open(API_CACHE);
        if (!(await keep(cache, OWNER, new Response(ownerMark(user.id, crypto.randomUUID()))))) {
            return;
        }
    } else if ((await (await cache.match(AUTH))?.text()) === text) {
        return;
    }

    await keep(cache, AUTH, new Response(text, {
        headers: { 'Content-Type': 'application/json' },
    }));
}

// respondAuth serves the logged in user. The server answer is never stored as
// is: only the fields the interface needs to start offline are kept. The
// cache changes hands before the answer reaches the page, so that none of the
// requests that follow is served what the previous user kept.
async function respondAuth(event: FetchEvent): Promise<Response> {
    const { response, fromCache } = await networkFirst(
        event.request,
        () => caches.match(AUTH, { cacheName: API_CACHE }),
    );
    if (fromCache) return response;

    try {
        if (response.status === 401) {
            // The session is gone: so is what it let the user see.
            await purgeApi();
        } else if (response.status === 200) {
            const user = minimalUser(await response.clone().json().catch(() => null));
            if (user) await claim(user);
        }
    } catch (err) {
        console.warn('Unable to keep the user:', err);
    }

    return response;
}

// keepShell stores the shell when it differs from the one already kept, so
// that the configuration injected by the server stays up to date. Only the
// shell of this very build is kept: see isOwnShell.
async function keepShell(cache: Cache, response: Response): Promise<void> {
    const etag = response.headers.get('ETag');
    if (etag && (await cache.match(SHELL))?.headers.get('ETag') === etag) return;
    if (!isOwnShell(await response.clone().text(), build)) return;
    await keep(cache, SHELL, response);
}

// respondNavigation serves the pages of the interface, falling back to the
// shell when the server cannot be reached.
async function respondNavigation(event: FetchEvent): Promise<Response> {
    const cache = await caches.open(CACHE);
    const { response, fromCache } = await networkFirst(event.request, () => cache.match(SHELL));

    // The server answers every page of the interface with the same shell, so
    // any of them keeps it up to date, deep links included. keepShell leaves
    // out the other HTML pages.
    if (!fromCache && isShell(response)) {
        event.waitUntil(keepShell(cache, response.clone()));
    }

    return response;
}

sw.addEventListener('fetch', (event) => {
    const request = event.request;
    const url = new URL(request.url);
    if (url.origin !== sw.location.origin) return;

    const pathname = BASE && url.pathname.startsWith(BASE)
        ? url.pathname.slice(BASE.length)
        : url.pathname;

    // Login and logout: whatever was kept belongs to the previous session.
    // Purged before the request leaves, so that it is done even offline.
    if (request.method === 'POST' && (pathname === '/api/auth' || pathname === '/api/auth/logout')) {
        // A failed purge must not lock the user out: the page purges as well.
        event.respondWith(
            purgeApi()
                .catch((err) => console.error('Unable to purge the API cache:', err))
                .then(() => fetch(request)),
        );
        return;
    }

    // ignore POST requests etc
    if (request.method !== 'GET') return;

    // `build`/`files` can always be served from the cache: their entries
    // carry the base path, so they are compared with the full pathname.
    if (ASSETS.includes(url.pathname)) {
        event.respondWith((async () => {
            const cache = await caches.open(CACHE);
            // Strip query string for asset cache lookup (assets are keyed by pathname only)
            const cacheKey = url.search.length
                ? new Request(url.origin + url.pathname)
                : request;
            const responseFromCache = await cache.match(cacheKey);
            if (responseFromCache) {
                return responseFromCache;
            }
            // Fall back to network if not yet in cache (e.g. install race condition)
            return fetch(request);
        })());
        return;
    }

    if (pathname === '/api/auth') {
        event.respondWith(respondAuth(event));
        return;
    }

    const policy = apiCachePolicy(pathname);
    if (policy) {
        event.respondWith(respondApi(event, policy, isPublicApi(pathname)));
        return;
    }

    if (request.mode === 'navigate') {
        event.respondWith(respondNavigation(event));
        return;
    }

    // Anything else goes to the network untouched, and is never kept.
});
