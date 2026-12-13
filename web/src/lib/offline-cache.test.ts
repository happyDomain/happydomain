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

import { describe, expect, it } from "vitest";

import {
    API_CACHE_PREFIX,
    isApiCache,
    isOwnShell,
    apiCachePolicy,
    freshness,
    isPublicApi,
    minimalUser,
    mayStore,
    ownerMark,
    ownerOf,
    purgeApiCaches,
    stamped,
} from "./offline-cache";

describe("apiCachePolicy", () => {
    it("asks the server first for the user data, kept for when it is out of reach", () => {
        for (const path of [
            "/api/domains",
            "/api/domains/example.com",
            "/api/domains/example.com/zone/z1",
            "/api/domains/example.com/zone/z1/@",
            "/api/domains/example.com/zone/z1/export",
            "/api/domains/example.com/zone/z1/www/services/s1",
            "/api/providers",
        ]) {
            expect(apiCachePolicy(path), path).toBe("network");
        }
    });

    it("trusts the specifications, which only change with a deployment", () => {
        for (const path of [
            "/api/providers/_specs",
            "/api/providers/_specs/OVHAPI",
            "/api/service_specs",
            "/api/service_specs/abstract.Origin",
            "/api/service_specs/abstract.Origin/icon.png",
        ]) {
            expect(apiCachePolicy(path), path).toBe("immutable");
        }
    });

    it("leaves the icons fetched from elsewhere to their lifetime", () => {
        for (const path of ["/api/providers/_specs/OVHAPI/icon", "/api/favicon/example.com"]) {
            expect(apiCachePolicy(path), path).toBe("lifetime");
        }
    });

    it("keeps nothing else", () => {
        for (const path of [
            "/api/auth",
            "/api/session",
            "/api/sessions",
            "/api/keystores",
            "/api/providers/p1",
            "/api/users/u1",
            "/api/users/u1/export.json",
            "/api/domains/example.com/logs",
            "/api/domains/example.com/checkers",
            "/api/domains/example.com/zone/z1/www/services/s1/extra",
            "/api/domainsX",
            "/api/providers/_specsX",
            "/api/providers/_specs/OVHAPI/icon/extra",
            "/api/service_specs/abstract.Origin/init",
            "/api/favicon",
            "/api/favicon/example.com/extra",
        ]) {
            expect(apiCachePolicy(path), path).toBeNull();
        }
    });
});

describe("freshness", () => {
    const now = Date.parse("2026-12-05T12:00:00Z");
    const kept = (received: number | null, cacheControl: string, date?: string) =>
        stamped(
            new Response(null, {
                headers: { "Cache-Control": cacheControl, ...(date ? { Date: date } : {}) },
            }),
            received ?? undefined,
        );

    it("serves an answer within its max-age", () => {
        expect(freshness(kept(now - 3600_000, "public, max-age=86400"), now)).toBe("fresh");
    });

    it("tells when max-age is over", () => {
        expect(freshness(kept(now - 90000_000, "public, max-age=86400"), now)).toBe("stale");
    });

    it("counts from the reception, whatever the clock of the server", () => {
        // A client clock a week ahead of the server: the answer is still new.
        expect(
            freshness(kept(now - 3600_000, "public, max-age=86400", "Sat, 28 Nov 2026 11:00:00 GMT"), now),
        ).toBe("fresh");
    });

    it("gives no lifetime to an answer without max-age or reception time", () => {
        expect(freshness(kept(now, "no-store"), now)).toBeNull();
        expect(
            freshness(new Response(null, {
                headers: { "Cache-Control": "public, max-age=86400", Date: "Sat, 05 Dec 2026 11:00:00 GMT" },
            }), now),
        ).toBeNull();
    });
});

describe("stamped", () => {
    it("keeps the answer as is", async () => {
        const response = stamped(
            new Response("icon", { status: 200, headers: { "Content-Type": "image/png" } }),
            0,
        );
        expect(response.status).toBe(200);
        expect(response.headers.get("Content-Type")).toBe("image/png");
        expect(await response.text()).toBe("icon");
    });
});

describe("mayStore", () => {
    const response = (status: number, cacheControl?: string) =>
        new Response(null, {
            status,
            headers: cacheControl ? { "Cache-Control": cacheControl } : {},
        });

    it("stores a successful answer, whatever its Cache-Control", () => {
        // The whole API is no-store, for the HTTP cache of the browser: the
        // allowlist alone decides what the service worker keeps.
        expect(mayStore(response(200, "no-store"))).toBe(true);
        expect(mayStore(response(200, "public, max-age=86400"))).toBe(true);
        expect(mayStore(response(200))).toBe(true);
    });

    it("refuses anything but a 200", () => {
        expect(mayStore(response(500, "no-store"))).toBe(false);
        expect(mayStore(response(206, "no-store"))).toBe(false);
    });
});

describe("isOwnShell", () => {
    const build = [
        "/_app/immutable/entry/start.abc.js",
        "/_app/immutable/chunks/def.js",
        "/_app/version.json",
    ];

    it("recognizes the shell of its own build", () => {
        const html = `<link href="/_app/immutable/entry/start.abc.js" rel="modulepreload">
            <script>import("./_app/immutable/chunks/def.js")</script>`;
        expect(isOwnShell(html, build)).toBe(true);
    });

    it("recognizes it behind a base path", () => {
        const html = `<link href="/sub/_app/immutable/entry/start.abc.js" rel="modulepreload">`;
        expect(isOwnShell(html, build)).toBe(true);
    });

    it("refuses the shell of another deployment", () => {
        const html = `<link href="/_app/immutable/entry/start.abc.js" rel="modulepreload">
            <link href="/_app/immutable/chunks/new.js" rel="modulepreload">`;
        expect(isOwnShell(html, build)).toBe(false);
    });

    it("refuses a page that is not the interface", () => {
        expect(isOwnShell("<html><body>Checker report</body></html>", build)).toBe(false);
    });
});

describe("minimalUser", () => {
    it("keeps only what the interface needs to start", () => {
        expect(
            minimalUser({
                id: "u1",
                email: "me@example.com",
                settings: { language: "fr" },
                created_at: "2020-01-01",
                last_seen: "2026-01-01",
                quota: { max_domains: 3 },
            }),
        ).toEqual({ id: "u1", email: "me@example.com", settings: { language: "fr" } });
    });

    it("refuses something that is not a user", () => {
        expect(minimalUser(null)).toBeNull();
        expect(minimalUser({ email: "me@example.com" })).toBeNull();
        expect(minimalUser({ id: 1, email: "me@example.com" })).toBeNull();
    });
});

describe("purgeApiCaches", () => {
    it("drops the API caches and only them", async () => {
        const names = new Set([API_CACHE_PREFIX + "v1", API_CACHE_PREFIX + "v2", "cache-v2"]);
        const storage = {
            keys: async () => [...names],
            delete: async (name: string) => names.delete(name),
        };

        await purgeApiCaches(storage);

        expect([...names]).toEqual(["cache-v2"]);
    });

    it("tells an API cache apart", () => {
        expect(isApiCache(API_CACHE_PREFIX + "v1")).toBe(true);
        expect(isApiCache("cache-v1")).toBe(false);
    });
});

describe("isPublicApi", () => {
    it("shares the specifications and their icons, the same for everyone", () => {
        for (const path of [
            "/api/providers/_specs",
            "/api/providers/_specs/OVHAPI",
            "/api/providers/_specs/OVHAPI/icon",
            "/api/service_specs",
            "/api/service_specs/abstract.Origin",
            "/api/service_specs/abstract.Origin/icon.png",
        ]) {
            expect(isPublicApi(path), path).toBe(true);
        }
    });

    it("keeps the user data with its owner, the favicons of their domains included", () => {
        for (const path of [
            "/api/domains",
            "/api/domains/example.com",
            "/api/providers",
            "/api/favicon/example.com",
            "/api/auth",
        ]) {
            expect(isPublicApi(path), path).toBe(false);
        }
    });
});

describe("ownerMark", () => {
    it("names the user it was made for", () => {
        expect(ownerOf(ownerMark("u1", "n1"))).toBe("u1");
    });

    it("differs from one claim to the next, for the same user", () => {
        expect(ownerMark("u1", "n1")).not.toBe(ownerMark("u1", "n2"));
    });

    it("tells apart users whose ids could be mistaken in the mark", () => {
        expect(ownerMark("u1 n1", "n2")).not.toBe(ownerMark("u1", "n1 n2"));
        expect(ownerOf(ownerMark("u1 n1", "n2"))).toBe("u1 n1");
    });

    it("names no one without a valid mark", () => {
        expect(ownerOf(null)).toBeNull();
        expect(ownerOf("")).toBeNull();
        expect(ownerOf("garbage")).toBeNull();
        expect(ownerOf('{"id":1,"nonce":"n1"}')).toBeNull();
        expect(ownerOf('{"id":"u1"}')).toBeNull();
    });
});
