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

// The service worker runs here in Node, against a Cache Storage and a server
// held in memory. The server answers each request with the session it was
// sent with, and its answers can be held back, so that the races between the
// requests, the logins and the logouts are played in a chosen order.

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { API_CACHE_PREFIX, purgeApiCaches } from "$lib/offline-cache";

const ORIGIN = "https://happydomain.test";
const VERSION = "v1";
const API_CACHE = `${API_CACHE_PREFIX}${VERSION}`;
const ENTRY = "/_app/immutable/entry/start.abc.js";
const SHELL_HTML = `<html><script type="module" src="${ENTRY}"></script></html>`;

vi.mock("$service-worker", () => ({
    build: ["/_app/immutable/entry/start.abc.js"],
    files: [],
    version: "v1",
}));

// Cache Storage, as browsers implement it for what the service worker uses. A
// deleted cache stays usable by whoever opened it, but can no longer be
// reached by its name.
class FakeCache {
    private entries = new Map<string, { body: ArrayBuffer; init: ResponseInit }>();

    private key(key: RequestInfo | URL): string {
        return key instanceof Request ? key.url : new URL(String(key), ORIGIN).href;
    }

    async match(key: RequestInfo | URL): Promise<Response | undefined> {
        const entry = this.entries.get(this.key(key));
        return entry && new Response(entry.body.slice(0), entry.init);
    }

    async put(key: RequestInfo | URL, response: Response): Promise<void> {
        const body = await response.arrayBuffer();
        this.entries.set(this.key(key), {
            body,
            init: {
                status: response.status,
                statusText: response.statusText,
                headers: new Headers(response.headers),
            },
        });
    }

    async addAll(keys: string[]): Promise<void> {
        for (const key of keys) await this.put(key, await fetch(key));
    }

    has(key: string): boolean {
        return this.entries.has(this.key(key));
    }
}

class FakeCacheStorage {
    named = new Map<string, FakeCache>();

    async open(name: string): Promise<FakeCache> {
        let cache = this.named.get(name);
        if (!cache) {
            cache = new FakeCache();
            this.named.set(name, cache);
        }
        return cache;
    }

    async has(name: string): Promise<boolean> {
        return this.named.has(name);
    }

    async delete(name: string): Promise<boolean> {
        return this.named.delete(name);
    }

    async keys(): Promise<string[]> {
        return [...this.named.keys()];
    }

    async match(key: RequestInfo | URL, options?: { cacheName?: string }): Promise<Response | undefined> {
        const names = options?.cacheName ? [options.cacheName] : [...this.named.keys()];
        for (const name of names) {
            const found = await this.named.get(name)?.match(key);
            if (found) return found;
        }
        return undefined;
    }
}

// The server: who the session belongs to, and what each user owns.
class FakeServer {
    user: string | null = null;
    offline = false;
    domains: Record<string, string[]> = { A: ["a.example"], B: ["b.example"] };
    // A status for every answer, as a proxy whose server is down.
    gateway: number | null = null;
    private holds = new Map<string, Promise<void>>();
    // The paths asked for, as they reach the server.
    seen: string[] = [];

    // hold keeps back the next answer to path, until released.
    hold(path: string): () => void {
        let release!: () => void;
        this.holds.set(path, new Promise((resolve) => (release = resolve)));
        return () => release();
    }

    async answer(request: Request): Promise<Response> {
        if (this.offline) throw new TypeError("Failed to fetch");

        const path = new URL(request.url).pathname;
        this.seen.push(path);
        // The session is the one the request was sent with.
        const user = this.user;
        const response = this.route(request.method, path, user);

        const hold = this.holds.get(path);
        if (hold) {
            this.holds.delete(path);
            await hold;
        }
        if (request.method === "POST" && path === "/api/auth/logout") this.user = null;
        return response;
    }

    private route(method: string, path: string, user: string | null): Response {
        if (this.gateway) {
            return basic(new Response("<html>Bad Gateway</html>", {
                status: this.gateway,
                headers: { "Content-Type": "text/html" },
            }));
        }
        if (method === "POST") return json({});
        if (path === "/" || path.startsWith("/domains")) {
            return basic(new Response(SHELL_HTML, { headers: { "Content-Type": "text/html" } }));
        }
        if (path === ENTRY) return new Response("console.log('app')");
        if (path === "/api/service_specs") return json({ "abstract.Origin": {} });
        if (path.startsWith("/api/favicon/")) {
            return new Response("png", {
                headers: { "Content-Type": "image/png", "Cache-Control": "public, max-age=86400" },
            });
        }
        if (!user) return json({ errmsg: "not logged in" }, 401);
        if (path === "/api/auth") return json({ id: user, email: `${user}@example.com`, quota: 3 });
        if (path === "/api/domains") return json(this.domains[user]);
        return json({ errmsg: "not found" }, 404);
    }
}

function json(body: unknown, status = 200): Response {
    return basic(new Response(JSON.stringify(body), {
        status,
        headers: { "Content-Type": "application/json" },
    }));
}

// What fetch hands back for the own origin, unlike a Response built by hand.
function basic(response: Response): Response {
    Object.defineProperty(response, "type", { value: "basic" });
    return response;
}

// Imported by a path TypeScript does not follow: the service worker is
// checked on its own, with the types of a worker, see tsconfig.sw.json.
const SERVICE_WORKER = "./service-worker";

let storage: FakeCacheStorage;
let server: FakeServer;
let listeners: Map<string, (event: unknown) => void>;
let pending: Promise<unknown>[];

// start loads the service worker, as the browser does after an install or
// once it stopped it for being idle: whatever it held in memory is gone.
async function start(): Promise<void> {
    listeners = new Map();
    vi.stubGlobal("self", {
        registration: { scope: `${ORIGIN}/` },
        location: { origin: ORIGIN },
        addEventListener: (type: string, listener: (event: unknown) => void) => {
            listeners.set(type, listener);
        },
        skipWaiting: () => {},
    });
    vi.resetModules();
    await import(/* @vite-ignore */ SERVICE_WORKER);
}

// send dispatches a request of the page to the service worker, and returns
// what it answers, or what the network does when it lets the request through.
function send(path: string, init?: RequestInit & { navigate?: boolean }): Promise<Response> {
    const request = new Request(ORIGIN + path, init);
    if (init?.navigate) Object.defineProperty(request, "mode", { value: "navigate" });

    let response: Promise<Response> | undefined;
    listeners.get("fetch")!({
        request,
        respondWith: (r: Promise<Response>) => (response = Promise.resolve(r)),
        waitUntil: (p: Promise<unknown>) => pending.push(p),
    });
    return response ?? fetch(request);
}

// settle waits for all the service worker kept doing once it answered.
async function settle(): Promise<void> {
    while (pending.length) {
        const all = pending;
        pending = [];
        await Promise.allSettled(all);
    }
}

// login opens the session of user, the way the page asks for it.
async function login(user: string): Promise<void> {
    await send("/api/auth", { method: "POST" });
    server.user = user;
    expect((await send("/api/auth")).status).toBe(200);
    await settle();
}

// reached waits for a request to path to reach the server.
async function reached(path: string): Promise<void> {
    await vi.waitFor(() => expect(server.seen).toContain(path));
}

async function domainsOffline(): Promise<unknown> {
    server.offline = true;
    try {
        return await (await send("/api/domains")).json();
    } catch (err) {
        return err;
    } finally {
        server.offline = false;
    }
}

beforeEach(async () => {
    storage = new FakeCacheStorage();
    server = new FakeServer();
    pending = [];
    vi.stubGlobal("caches", storage);
    vi.stubGlobal("fetch", vi.fn(async (input: RequestInfo | URL, init?: RequestInit) =>
        server.answer(input instanceof Request ? input : new Request(new URL(String(input), ORIGIN), init)),
    ));
    vi.spyOn(console, "log").mockImplementation(() => {});
    await start();
});

afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
});

describe("the user data", () => {
    it("is served offline to the user who kept it", async () => {
        await login("A");
        await send("/api/domains");
        await settle();

        expect(await domainsOffline()).toEqual(["a.example"]);
    });

    it("is not kept before the server names the user", async () => {
        server.user = "A";
        await send("/api/domains");
        await settle();

        expect(await domainsOffline()).toBeInstanceOf(TypeError);
    });

    it("stands in for a proxy that cannot reach the server", async () => {
        await login("A");
        await send("/api/domains");
        await settle();

        server.gateway = 502;
        expect(await (await send("/api/domains")).json()).toEqual(["a.example"]);
    });

    it("is dropped when the server says the session is gone", async () => {
        await login("A");
        await send("/api/domains");
        await settle();

        server.user = null;
        expect((await send("/api/auth")).status).toBe(401);

        expect(await domainsOffline()).toBeInstanceOf(TypeError);
    });
});

describe("a change of user", () => {
    it("drops an answer for the previous user that arrives once the next one is in", async () => {
        await login("A");
        const release = server.hold("/api/domains");
        const late = send("/api/domains");
        await reached("/api/domains");

        await send("/api/auth/logout", { method: "POST" });
        // Without a POST, as an OIDC login.
        server.user = "B";
        await send("/api/auth");
        await settle();
        release();
        await late;
        await settle();

        expect(await domainsOffline()).toBeInstanceOf(TypeError);
    });

    it("drops an answer asked for between the purge and the logout on the server", async () => {
        await login("A");
        const release = server.hold("/api/auth/logout");
        const logout = send("/api/auth/logout", { method: "POST" });
        await vi.waitFor(() => expect(storage.named.has(API_CACHE)).toBe(false));

        // Still with the cookie of A.
        await send("/api/domains");
        await settle();
        release();
        await logout;

        // Without a POST, as an OIDC login.
        server.user = "B";
        await send("/api/auth");
        await settle();

        expect(await domainsOffline()).toBeInstanceOf(TypeError);
    });

    it("purges what the previous user kept before the page hears of the next one", async () => {
        await login("A");
        await send("/api/domains");
        await settle();

        // Without a POST, as an OIDC login.
        server.user = "B";
        await send("/api/auth");

        expect(await storage.match("/api/domains", { cacheName: API_CACHE })).toBeUndefined();
    });

    it("keeps what the same user kept when they come back", async () => {
        await login("A");
        await send("/api/domains");
        await settle();

        await send("/api/auth");
        await settle();

        expect(await domainsOffline()).toEqual(["a.example"]);
    });
});

describe("a purge by the page", () => {
    it("is not undone by an answer that arrives after it", async () => {
        await login("A");
        const release = server.hold("/api/domains");
        const late = send("/api/domains");
        await reached("/api/domains");

        // As a logout from a tab the service worker does not control.
        await purgeApiCaches(caches);
        server.user = "B";
        await send("/api/auth");
        await settle();
        release();
        await late;
        await settle();

        expect(await domainsOffline()).toBeInstanceOf(TypeError);
    });

    it("lets the cache be kept again once the server names the user", async () => {
        await login("A");
        await purgeApiCaches(caches);

        await send("/api/auth");
        await settle();
        await send("/api/domains");
        await settle();

        expect(await domainsOffline()).toEqual(["a.example"]);
    });
});

describe("a restart of the service worker", () => {
    it("keeps the user and their data", async () => {
        await login("A");
        await send("/api/domains");
        await settle();

        await start();
        expect(await domainsOffline()).toEqual(["a.example"]);

        await send("/api/auth");
        await settle();
        expect(await domainsOffline()).toEqual(["a.example"]);
    });

    it("starts offline with the user kept, and only the fields it needs", async () => {
        await login("A");

        await start();
        server.offline = true;
        expect(await (await send("/api/auth")).json()).toEqual({ id: "A", email: "A@example.com" });
    });
});

describe("the answers the same for everyone", () => {
    it("outlive a logout, unlike the favicons of the domains", async () => {
        await login("A");
        await send("/api/service_specs");
        await send("/api/favicon/a.example");
        await settle();

        await send("/api/auth/logout", { method: "POST" });
        await settle();
        server.offline = true;

        expect(await (await send("/api/service_specs")).json()).toEqual({ "abstract.Origin": {} });
        await expect(send("/api/favicon/a.example")).rejects.toBeInstanceOf(TypeError);
    });

    it("serve a favicon within its lifetime without asking again", async () => {
        await login("A");
        await send("/api/favicon/a.example");
        await settle();
        vi.mocked(fetch).mockClear();

        expect(await (await send("/api/favicon/a.example")).text()).toBe("png");
        expect(fetch).not.toHaveBeenCalled();
    });
});

describe("the interface", () => {
    it("is served offline from the shell kept online", async () => {
        await send("/domains/a.example", { navigate: true });
        await settle();

        server.offline = true;
        const response = await send("/domains/b.example", { navigate: true });
        expect(await response.text()).toBe(SHELL_HTML);
    });
});
