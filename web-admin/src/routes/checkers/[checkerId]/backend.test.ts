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

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("$lib/stores/adminsession", () => ({
    getAdminToken: () => "example-admin-session",
    clearAdminToken: vi.fn(),
}));

import { client } from "$lib/api-admin/client.gen";
import { getChecker, getCheckerOptions, replaceCheckerOptions } from "./backend";

const fetchMock = vi.fn();
beforeEach(() => {
    client.setConfig({ baseUrl: "https://admin.example.test/api/" });
    vi.stubGlobal("fetch", fetchMock);
});
afterEach(() => {
    vi.unstubAllGlobals();
    vi.clearAllMocks();
});

function reply(data: unknown) {
    fetchMock.mockResolvedValue(
        new Response(JSON.stringify(data), {
            headers: { "content-type": "application/json" },
        }),
    );
}

function request() {
    const [input, init] = fetchMock.mock.calls[0] as [Request, RequestInit];
    const headers = new Headers(init?.headers ?? input.headers);
    expect(headers.get("authorization")).toBe("Bearer example-admin-session");
    return input;
}

describe("admin checker API contract", () => {
    it("loads a definition through the authenticated admin client", async () => {
        reply({ name: "example", rules: [] });
        expect((await getChecker("example")).data?.name).toBe("example");
        expect(request().url).toBe("https://admin.example.test/api/checkers/example");
    });

    it("reads the flat admin option map without treating it as positional user options", async () => {
        reply({ timeout: 10, attempts: 2 });
        expect((await getCheckerOptions("example")).data).toEqual({ timeout: 10, attempts: 2 });
        expect(request().method).toBe("GET");
        expect(request().url).toBe("https://admin.example.test/api/checkers/example/options");
    });

    it("sends replacement options intact through the same admin client", async () => {
        const options = { timeout: 20, enabled: false };
        reply(options);
        expect((await replaceCheckerOptions("example", options)).data).toEqual(options);
        const sent = request();
        expect(sent.method).toBe("PUT");
        expect(await sent.json()).toEqual(options);
        expect(sent.url).toBe("https://admin.example.test/api/checkers/example/options");
    });
});
