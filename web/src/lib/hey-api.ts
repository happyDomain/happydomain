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

import { base } from "$app/paths";
import type { CreateClientConfig } from "./api-base/client.gen";
import type { HappydnsKeystoreLock } from "./api-base/types.gen";

/** A request the server answered with an error: its status tells a refusal (4xx) from a bug (5xx). */
export class ApiError extends Error {
    constructor(
        message: string,
        readonly status: number,
    ) {
        super(message);
        this.name = "ApiError";
    }
}

export class NotAuthorizedError extends Error {
    constructor(message: string) {
        super(message);
        this.name = "NotAuthorizedError";
    }
}

export class CaptchaRequiredError extends NotAuthorizedError {
    constructor(message: string) {
        super(message);
        this.name = "CaptchaRequiredError";
    }
}

export class RateLimitedError extends Error {
    constructor(message: string) {
        super(message);
        this.name = "RateLimitedError";
    }
}

export class ProviderNoDomainListingSupport extends Error {
    constructor(message: string) {
        super(message);
        this.name = "ProviderNoDomainListingSupport";
    }
}

/** A keystore the user did not unlock when asked: the request failed. */
export class KeystoreLockedError extends Error {
    constructor(
        message: string,
        readonly locked: HappydnsKeystoreLock,
    ) {
        super(message);
        this.name = "KeystoreLockedError";
    }
}

// The request never reached the server: offline, or the server is down.
// Not a bug to report, unlike the other errors no one catches.
export class ServerUnreachableError extends Error {
    constructor(message: string) {
        super(message);
        this.name = "ServerUnreachableError";
    }
}

// Answers of a proxy that cannot reach the server. The server itself answers
// some of them too, but always with a JSON body explaining why.
const UNREACHABLE = [502, 503, 504];

// reach is baseFetch, a network failure (a TypeError, unlike an abort) or a
// proxy that cannot reach the server told apart.
async function reach(
    baseFetch: typeof fetch,
    input: RequestInfo | URL,
    init?: RequestInit,
): Promise<Response> {
    let response: Response;
    try {
        response = await baseFetch(input, init);
    } catch (err) {
        if (err instanceof TypeError) {
            throw new ServerUnreachableError(err.message);
        }
        throw err;
    }

    if (
        UNREACHABLE.includes(response.status) &&
        !response.headers.get("content-type")?.includes("application/json")
    ) {
        throw new ServerUnreachableError(response.statusText || `HTTP ${response.status}`);
    }
    return response;
}

let _isRefreshingSession = false;

export function setRefreshingSession(val: boolean) {
    _isRefreshingSession = val;
}

// A load function must use the fetch SvelteKit hands it, not window.fetch.
export function loadFetch(baseFetch: typeof fetch): typeof fetch {
    return (input, init) => customFetch(input, init, baseFetch);
}

export async function customFetch(
    input: RequestInfo | URL,
    init?: RequestInit,
    baseFetch: typeof fetch = fetch,
): Promise<Response> {
    // The body of a Request is read once: cloned before fetch, so a retry can send it.
    const replay = input instanceof Request ? input.clone() : input;
    const response = await reach(baseFetch, input, init);

    // Handle 423 Locked: a keystore to unlock. Ask the user, then try again.
    if (response.status === 423) {
        let locked: HappydnsKeystoreLock | undefined;
        let errmsg = "This keystore is locked.";
        try {
            const json = await response.clone().json();
            locked = json.locked;
            if (typeof json.errmsg === "string") errmsg = json.errmsg;
        } catch {
            // ignore JSON parsing errors
        }
        if (locked?.ref) {
            // Imported lazily: its imports lead back to client.gen, as those of
            // the session store below.
            const { requestUnlock } = await import("$lib/stores/unlock");
            if (!(await requestUnlock(locked))) {
                throw new KeystoreLockedError(errmsg, locked);
            }
            return customFetch(replay, init, baseFetch);
        }
    }

    // Handle 429 Too Many Requests — rate-limited without captcha provider
    if (response.status === 429) {
        if (response.headers.get("content-type")?.includes("application/json")) {
            const clone = response.clone();
            try {
                const json = await clone.json();
                if (json.rate_limited) {
                    throw new RateLimitedError(
                        typeof json.errmsg === "string"
                            ? json.errmsg
                            : "Too many failed login attempts. Please wait before trying again.",
                    );
                }
            } catch (err) {
                if (err instanceof RateLimitedError) throw err;
                // ignore JSON parsing errors
            }
        }
    }

    // Handle 401 Unauthorized - check for captcha requirement first, then attempt session refresh
    if (response.status === 401) {
        let errmsg: string | null = null;
        if (response.headers.get("content-type")?.includes("application/json")) {
            const clone = response.clone();
            try {
                const json = await clone.json();
                if (json.captcha_required) {
                    throw new CaptchaRequiredError(
                        typeof json.errmsg === "string"
                            ? json.errmsg
                            : "Captcha verification required.",
                    );
                }
                if (typeof json.errmsg === "string") {
                    errmsg = json.errmsg;
                }
            } catch (err) {
                if (err instanceof CaptchaRequiredError) throw err;
                // ignore JSON parsing errors
            }
        }

        // The /auth endpoint itself never warrants a session refresh: a 401 on GET /auth
        // means "not logged in" and on POST /auth means "wrong credentials". Return the
        // raw response so the SDK can surface the actual error message from the body.
        const reqUrl = input instanceof Request ? input.url : String(input);
        if (/\/auth\/?$/.test(reqUrl)) {
            return response;
        }

        // If the server returned an explicit error message, it's an application-level error
        // (e.g. wrong credentials), not a session expiry — throw it directly.
        if (errmsg !== null) {
            throw new ApiError(errmsg, response.status);
        }
        // Avoid infinite loop: if refreshUserSession is already in progress (either called
        // directly by the app or by a previous retry), just fail immediately.
        if (_isRefreshingSession) {
            throw new NotAuthorizedError("Not authenticated");
        }
        try {
            // Imported lazily: statically, this module sits on the client's
            // own initialization path (hey-api -> usersession -> sdk.gen ->
            // client.gen -> hey-api), and a static import here would race
            // createClientConfig's own definition depending on which module
            // of the cycle happens to load first.
            const { refreshUserSession } = await import("$lib/stores/usersession");
            await refreshUserSession();
            // Retry the original request after successful session refresh
            const retryResponse = await reach(baseFetch, input, init);
            return retryResponse;
        } catch (err) {
            // Only a server saying the session is gone logs the user out:
            // when it cannot be reached, the known session is kept.
            throw err instanceof Error ? err : new Error("Session refresh failed");
        }
    }

    // For error responses with JSON content, check for specific error cases
    // Clone BEFORE consuming to avoid "Body has already been consumed" error
    if (!response.ok && response.headers.get("content-type")?.includes("application/json")) {
        const clone = response.clone();
        try {
            const json = await clone.json();

            // Check for session validation errors (400 status)
            if (
                response.status === 400 &&
                json.error ===
                    "error in openapi3filter.SecurityRequirementsError: security requirements failed: invalid session"
            ) {
                throw new NotAuthorizedError(json.error.substring(80));
            }

            // Check for specific provider errors
            if (json.errmsg) {
                if (json.errmsg === "the provider doesn't support domain listing") {
                    throw new ProviderNoDomainListingSupport(json.errmsg);
                }
            }
        } catch (err) {
            // If it's one of our custom errors, re-throw it
            if (
                err instanceof NotAuthorizedError ||
                err instanceof ProviderNoDomainListingSupport
            ) {
                throw err;
            }
            // Otherwise, ignore JSON parsing errors and return the original response
        }
    }

    return response;
}

export const createClientConfig: CreateClientConfig = (config) => {
    // In test environments (Node.js), we need a full URL with protocol and host
    // In browser environments, relative URLs work fine
    const baseUrl = typeof window !== "undefined" ? base + "/api/" : "http://localhost/api/";

    return {
        ...config,
        baseUrl,
        fetch: customFetch,
    };
};
