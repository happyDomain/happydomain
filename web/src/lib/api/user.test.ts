// This file is part of the happyDomain (R) project.
// Copyright (c) 2022-2026 happyDomain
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

import { ApiError } from "$lib/hey-api";
import type { User } from "$lib/model/user";
import { exportUserData } from "./user";

afterEach(() => {
    vi.unstubAllGlobals();
});

describe("exportUserData", () => {
    it("keeps the status of a refusal, as nothing to report", async () => {
        vi.stubGlobal(
            "fetch",
            vi.fn(
                async () =>
                    new Response(JSON.stringify({ errmsg: "not yours" }), {
                        status: 403,
                        headers: { "content-type": "application/json" },
                    }),
            ),
        );

        const err = await exportUserData({ id: "u1" } as User).catch((e) => e);
        expect(err).toBeInstanceOf(ApiError);
        expect(err).toMatchObject({ message: "not yours", status: 403 });
    });
});
