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

import { get } from "svelte/store";
import { beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("$lib/api-base/sdk.gen", () => ({ getAuth: vi.fn() }));

import { getAuth } from "$lib/api-base/sdk.gen";
import { NotAuthorizedError, ServerUnreachableError } from "$lib/hey-api";
import type { User } from "$lib/model/user";
import { refreshUserSession, userSession } from "./usersession";

const me = { id: "u1", email: "me@example.com" } as User;

// What the SDK hands back: a response when the server answered, none when the
// request did not reach it.
function answer(result: { data?: unknown; error?: unknown; status?: number }) {
    vi.mocked(getAuth).mockResolvedValue({
        data: result.data,
        error: result.error,
        response: result.status ? new Response(null, { status: result.status }) : undefined,
    } as Awaited<ReturnType<typeof getAuth>>);
}

describe("refreshUserSession", () => {
    beforeEach(() => {
        userSession.set(me);
    });

    it("keeps the user the server knows", async () => {
        answer({ data: me, status: 200 });

        await expect(refreshUserSession()).resolves.toEqual(me);
        expect(get(userSession)).toEqual(me);
    });

    it("logs out when the server says the session is gone", async () => {
        answer({ error: { errmsg: "not logged in" }, status: 401 });

        await expect(refreshUserSession()).rejects.toBeInstanceOf(NotAuthorizedError);
        expect(get(userSession)).toEqual({});
    });

    it("logs out on a session the server refuses", async () => {
        answer({ error: new NotAuthorizedError("invalid session") });

        await expect(refreshUserSession()).rejects.toBeInstanceOf(NotAuthorizedError);
        expect(get(userSession)).toEqual({});
    });

    it("keeps the session when the server cannot be reached", async () => {
        answer({ error: new TypeError("Failed to fetch") });

        const err = await refreshUserSession().catch((e) => e);
        expect(err).toBeInstanceOf(Error);
        expect(err).not.toBeInstanceOf(NotAuthorizedError);
        expect(get(userSession)).toEqual(me);
    });

    it("keeps the session when a proxy cannot reach the server", async () => {
        answer({ error: { errmsg: "Bad Gateway" }, status: 502 });

        const err = await refreshUserSession().catch((e) => e);
        expect(err).not.toBeInstanceOf(NotAuthorizedError);
        expect(get(userSession)).toEqual(me);
    });

    it("hands the fetch of a load function through the checks of the API client", async () => {
        answer({ data: me, status: 200 });
        const fetch = vi.fn(async () => {
            throw new TypeError("Failed to fetch");
        });

        await refreshUserSession(fetch);

        const given = vi.mocked(getAuth).mock.lastCall?.[0]?.fetch;
        expect(given).toBeDefined();
        await expect(given!("http://x/api/auth")).rejects.toBeInstanceOf(ServerUnreachableError);
        expect(fetch).toHaveBeenCalled();
    });
});
