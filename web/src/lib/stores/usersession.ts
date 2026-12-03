// This file is part of the happyDomain (R) project.
// Copyright (c) 2022-2024 happyDomain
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

import { writable, type Writable } from "svelte/store";
import { getAuth } from "$lib/api-base/sdk.gen";
import { unwrapSdkResponse } from "$lib/api/errors";
import { loadFetch, NotAuthorizedError, setRefreshingSession } from "$lib/hey-api";
import type { User } from "$lib/model/user";

export const userSession: Writable<User> = writable({} as User);

// A load function passes SvelteKit's own fetch, to not trigger its warning
// about window.fetch: wrapped, so that it goes through the same checks.
//
// Only an answer of the server saying the session is gone logs the user out,
// with a NotAuthorizedError. When the server cannot be reached (offline, 5xx
// from a proxy), the error is passed on but the known session is kept.
export async function refreshUserSession(baseFetch?: typeof fetch) {
    setRefreshingSession(true);
    try {
        const result = await getAuth(baseFetch ? { fetch: loadFetch(baseFetch) } : undefined);
        if (result.response?.status === 401 || result.error instanceof NotAuthorizedError) {
            userSession.set({} as User);
            throw result.error instanceof NotAuthorizedError
                ? result.error
                : new NotAuthorizedError("Not authenticated");
        }

        const user = unwrapSdkResponse(result);
        userSession.set(user);
        return user;
    } finally {
        setRefreshingSession(false);
    }
}
