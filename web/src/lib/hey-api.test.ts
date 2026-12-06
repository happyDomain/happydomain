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

import { afterEach, describe, expect, it, vi } from "vitest";

const unlock = vi.hoisted(() => ({ answer: true, asked: [] as string[] }));
vi.mock("$lib/stores/unlock", () => ({
    requestUnlock: async (locked: { ref: string }) => {
        unlock.asked.push(locked.ref);
        return unlock.answer;
    },
}));

const session = vi.hoisted(() => ({ refresh: async (): Promise<unknown> => ({}) }));
vi.mock("$lib/stores/usersession", () => ({
    refreshUserSession: () => session.refresh(),
}));

import {
    ApiError,
    customFetch,
    KeystoreLockedError,
    NotAuthorizedError,
    ServerUnreachableError,
} from "./hey-api";

function locked(): Response {
    return new Response(
        JSON.stringify({ errmsg: "keystore abc is locked", locked: { ref: "abc", form: [] } }),
        {
            status: 423,
            headers: { "content-type": "application/json" },
        },
    );
}

describe("customFetch on a locked keystore", () => {
    afterEach(() => {
        vi.unstubAllGlobals();
        unlock.asked = [];
    });

    it("asks to unlock it, then sends the request again, body included", async () => {
        unlock.answer = true;
        const bodies: string[] = [];
        const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
            bodies.push(await (input as Request).text());
            return bodies.length === 1 ? locked() : new Response("{}", { status: 200 });
        });
        vi.stubGlobal("fetch", fetchMock);

        const res = await customFetch(
            new Request("http://x/api/providers", { method: "POST", body: '{"a":1}' }),
        );

        expect(res.status).toBe(200);
        expect(unlock.asked).toEqual(["abc"]);
        expect(bodies).toEqual(['{"a":1}', '{"a":1}']);
    });

    it("fails with KeystoreLockedError when the user gives up", async () => {
        unlock.answer = false;
        vi.stubGlobal(
            "fetch",
            vi.fn(async () => locked()),
        );

        await expect(customFetch("http://x/api/providers")).rejects.toBeInstanceOf(
            KeystoreLockedError,
        );
    });

    it("returns a 423 naming no keystore as is, without asking", async () => {
        vi.stubGlobal(
            "fetch",
            vi.fn(async () => new Response("locked", { status: 423 })),
        );

        const res = await customFetch("http://x/api/providers");

        expect(res.status).toBe(423);
        expect(unlock.asked).toEqual([]);
    });

    it("asks again when the keystore is still locked after unlocking", async () => {
        unlock.answer = true;
        let calls = 0;
        vi.stubGlobal(
            "fetch",
            vi.fn(async () => (++calls < 3 ? locked() : new Response("{}", { status: 200 }))),
        );

        const res = await customFetch("http://x/api/providers");

        expect(res.status).toBe(200);
        expect(unlock.asked).toEqual(["abc", "abc"]);
    });
});

describe("customFetch on a 401", () => {
    afterEach(() => {
        vi.unstubAllGlobals();
    });

    it("logs the user out when the session is gone", async () => {
        session.refresh = async () => {
            throw new NotAuthorizedError("Not authenticated");
        };
        vi.stubGlobal(
            "fetch",
            vi.fn(async () => new Response(null, { status: 401 })),
        );

        await expect(customFetch("http://x/api/domains")).rejects.toBeInstanceOf(
            NotAuthorizedError,
        );
    });

    it("passes on a refresh that cannot reach the server, keeping the session", async () => {
        const unreachable = new TypeError("Failed to fetch");
        session.refresh = async () => {
            throw unreachable;
        };
        vi.stubGlobal(
            "fetch",
            vi.fn(async () => new Response(null, { status: 401 })),
        );

        await expect(customFetch("http://x/api/domains")).rejects.toBe(unreachable);
    });

    it("keeps the status of a refusal the server explains", async () => {
        vi.stubGlobal(
            "fetch",
            vi.fn(
                async () =>
                    new Response(JSON.stringify({ errmsg: "wrong password" }), {
                        status: 401,
                        headers: { "content-type": "application/json" },
                    }),
            ),
        );

        const err = await customFetch("http://x/api/users/me/password").catch((e) => e);
        expect(err).toBeInstanceOf(ApiError);
        expect(err).toMatchObject({ message: "wrong password", status: 401 });
    });
});

describe("customFetch without the server", () => {
    afterEach(() => {
        vi.unstubAllGlobals();
    });

    it("tells a network failure apart, as nothing to report", async () => {
        vi.stubGlobal(
            "fetch",
            vi.fn(async () => {
                throw new TypeError("Failed to fetch");
            }),
        );

        await expect(customFetch("http://x/api/domains")).rejects.toBeInstanceOf(
            ServerUnreachableError,
        );
    });

    it("tells apart a proxy that cannot reach the server", async () => {
        for (const status of [502, 503, 504]) {
            vi.stubGlobal(
                "fetch",
                vi.fn(async () => new Response("<html>Bad Gateway</html>", {
                    status,
                    headers: { "Content-Type": "text/html" },
                })),
            );

            await expect(customFetch("http://x/api/domains"), String(status)).rejects.toBeInstanceOf(
                ServerUnreachableError,
            );
        }
    });

    it("passes on a gateway error the server itself explains", async () => {
        vi.stubGlobal(
            "fetch",
            vi.fn(async () => new Response(JSON.stringify({ errmsg: "ACME server failed" }), {
                status: 502,
                headers: { "Content-Type": "application/json" },
            })),
        );

        await expect(customFetch("http://x/api/domains")).resolves.toHaveProperty("status", 502);
    });

    it("passes an abort on untouched", async () => {
        const aborted = new DOMException("The operation was aborted.", "AbortError");
        vi.stubGlobal(
            "fetch",
            vi.fn(async () => {
                throw aborted;
            }),
        );

        await expect(customFetch("http://x/api/domains")).rejects.toBe(aborted);
    });

    it("tells apart a retry after a session refresh that cannot reach the server", async () => {
        session.refresh = async () => ({});
        const fetch = vi.fn(async () => new Response(null, { status: 401 }));
        fetch.mockImplementationOnce(async () => new Response(null, { status: 401 }));
        fetch.mockImplementationOnce(async () => {
            throw new TypeError("Failed to fetch");
        });
        vi.stubGlobal("fetch", fetch);

        await expect(customFetch("http://x/api/domains")).rejects.toBeInstanceOf(
            ServerUnreachableError,
        );
    });
});
