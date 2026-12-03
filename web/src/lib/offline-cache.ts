// This file is part of the happyDomain (R) project.
// Copyright (c) 2022-2026 happyDomain
// Authors: Pierre-Olivier Mercier, et al.
//
// This program is offered under a commercial and under the AGPL license.
// For commercial licensing, contact us at <contact@happydomain.org>.
//
// For AGPL licensing:
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

// What the service worker keeps of the API so that the user can still browse
// their domains while the server is unreachable. Shared with the page, which
// drops it on login and logout.
//
// The list below alone decides what is kept, whatever the Cache-Control of the
// answer. The server answers the whole API with `no-store`, which the Cache
// Storage of the service worker ignores: the HTTP cache of the browser, which
// also stores what the service worker does not handle (hard reload, first
// visit), cannot be purged on logout, unlike the cache of the service worker.
// So the server never marks a route `private` to have it kept offline.

// Cache names are suffixed with the version of the app: a new release starts
// afresh, and the page can drop them all without knowing that version.
export const API_CACHE_PREFIX = "api-";

// How the service worker serves a kept answer:
// - network: the user data, asked to the server first, the kept answer only
//   standing in while the server is out of reach;
// - immutable: the specifications, which only change with a deployment, and
//   a deployment starts a new cache: served as kept, without asking;
// - lifetime: the icons, which may be fetched from the provider's website,
//   served as kept within the max-age the server gave them.
export type ApiCachePolicy = "network" | "immutable" | "lifetime";

// The last field tells the answers the same for everyone, kept with the app
// itself, which no login or logout purges. The favicons are not: their paths
// name the domains of the user.
const CACHEABLE_API: [RegExp, ApiCachePolicy, boolean][] = [
    [/^\/api\/domains$/, "network", false],
    // Only the list: it holds no credentials, unlike a provider alone.
    [/^\/api\/providers$/, "network", false],
    [/^\/api\/domains\/[^/]+$/, "network", false],
    [/^\/api\/domains\/[^/]+\/zone\/[^/]+(\/[^/]+(\/services\/[^/]+)?)?$/, "network", false],
    [/^\/api\/providers\/_specs(\/[^/]+)?$/, "immutable", true],
    [/^\/api\/service_specs(\/[^/]+(\/icon\.png)?)?$/, "immutable", true],
    [/^\/api\/providers\/_specs\/[^/]+\/icon$/, "lifetime", true],
    [/^\/api\/favicon\/[^/]+$/, "lifetime", false],
];

// apiCachePolicy tells how the service worker serves the API answer at
// pathname (without the base path), or null when it must not keep it.
export function apiCachePolicy(pathname: string): ApiCachePolicy | null {
    return CACHEABLE_API.find(([re]) => re.test(pathname))?.[1] ?? null;
}

// isPublicApi tells whether the API answer at pathname is the same for
// everyone, and may outlive the session that asked for it.
export function isPublicApi(pathname: string): boolean {
    return CACHEABLE_API.find(([re]) => re.test(pathname))?.[2] ?? false;
}

function cacheDirectives(response: Response): string[] {
    return (response.headers.get("Cache-Control") ?? "")
        .toLowerCase()
        .split(",")
        .map((d) => d.trim());
}

// When the service worker received a kept answer, in milliseconds since the
// epoch of its own clock: the Date of the server, from another clock, would
// shorten or stretch the lifetime by the gap between both.
const RECEIVED = "X-Sw-Received";

// stamped returns response with the time it was received, see freshness.
export function stamped(response: Response, now: number = Date.now()): Response {
    const headers = new Headers(response.headers);
    headers.set(RECEIVED, String(now));
    return new Response(response.body, {
        status: response.status,
        statusText: response.statusText,
        headers,
    });
}

// freshness tells whether a kept response is still within the max-age the
// server gave it, counted from its reception, or null when it has no such
// lifetime.
export function freshness(response: Response, now: number = Date.now()): "fresh" | "stale" | null {
    const maxAge = cacheDirectives(response)
        .map((d) => /^max-age=(\d+)$/.exec(d))
        .find((m) => m !== null);
    const received = Number(response.headers.get(RECEIVED) ?? NaN);
    if (!maxAge || Number.isNaN(received)) return null;

    return now < received + Number(maxAge[1]) * 1000 ? "fresh" : "stale";
}

// mayStore tells whether response, at a path listed above, is worth keeping.
export function mayStore(response: Response): boolean {
    return response.status === 200;
}

// The files of a build that a page asks for, by their path from the root of the
// app, whatever the base path in front.
const IMMUTABLE_PREFIX = "_app/immutable/";
const IMMUTABLE_REF = /_app\/immutable\/[^"'\s?#)]+/g;

// isOwnShell tells whether html is the interface of the build whose files are
// listed in build. The shell of another deployment asks for files this build
// never kept, and any other HTML page (a checker report, the swagger) asks for
// none of them: neither may stand for the interface offline.
export function isOwnShell(html: string, build: readonly string[]): boolean {
    const own = new Set(
        build
            .filter((p) => p.includes(IMMUTABLE_PREFIX))
            .map((p) => p.slice(p.indexOf(IMMUTABLE_PREFIX))),
    );
    const used = html.match(IMMUTABLE_REF) ?? [];
    return used.length > 0 && used.every((p) => own.has(p));
}

export interface MinimalUser {
    id: string;
    email: string;
    settings?: unknown;
}

// minimalUser keeps of the logged in user only what the interface needs to
// start offline, or null when user does not look like one.
export function minimalUser(user: unknown): MinimalUser | null {
    if (typeof user !== "object" || user === null) return null;

    const { id, email, settings } = user as Record<string, unknown>;
    if (typeof id !== "string" || typeof email !== "string") return null;

    return { id, email, settings };
}

// The API cache belongs to the user named by the mark the service worker
// leaves in it, made anew on each claim: an answer is only stored when the
// mark read before asking for it is still there, so that nothing asked for
// another session, or before a purge, lands in the cache of this one.

// ownerMark makes the mark of a claim of the API cache by userId; nonce tells
// apart two claims by the same user.
export function ownerMark(userId: string, nonce: string): string {
    return JSON.stringify({ id: userId, nonce });
}

// ownerOf returns the user named by mark, or null when it names no one.
export function ownerOf(mark: string | null): string | null {
    if (!mark) return null;
    try {
        const { id, nonce } = JSON.parse(mark);
        return typeof id === "string" && typeof nonce === "string" ? id : null;
    } catch {
        return null;
    }
}

export function isApiCache(name: string): boolean {
    return name.startsWith(API_CACHE_PREFIX);
}

// purgeApiCaches drops all that was kept of the API, whatever the version
// that kept it.
export async function purgeApiCaches(
    storage: Pick<CacheStorage, "keys" | "delete">,
): Promise<void> {
    for (const name of await storage.keys()) {
        if (isApiCache(name)) await storage.delete(name);
    }
}
