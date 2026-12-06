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

// Re-export error classes from hey-api.ts
export {
    ApiError,
    NotAuthorizedError,
    ProviderNoDomainListingSupport,
} from "$lib/hey-api";
import {
    ApiError,
    KeystoreLockedError,
    NotAuthorizedError,
    ProviderNoDomainListingSupport,
    RateLimitedError,
    ServerUnreachableError,
} from "$lib/hey-api";

/**
 * Tells an error worth reporting to us, one nobody planned for (a server
 * error, a bug in our own code), from one the user can act on or wait out.
 */
export function isReportable(e: unknown): boolean {
    if (e instanceof ApiError) return e.status >= 500;
    return !(
        e instanceof NotAuthorizedError ||
        e instanceof ServerUnreachableError ||
        e instanceof KeystoreLockedError ||
        e instanceof RateLimitedError ||
        e instanceof ProviderNoDomainListingSupport ||
        (e instanceof DOMException && e.name === "AbortError")
    );
}

/** The message to show the user for an error, translated when we know what it means. */
export function errorMessage(e: unknown, translate: (key: string) => string): string {
    if (e instanceof ServerUnreachableError) return translate("errors.unreachable");
    if (e instanceof KeystoreLockedError) return translate("keystores.still-locked");
    return e instanceof Error ? e.message : String(e);
}

/**
 * The error an SDK result carries, as an ApiError when its response tells
 * the status.
 */
function sdkError(result: SdkResponse<unknown>): Error {
    if (result.error instanceof Error) return result.error;
    const message =
        typeof result.error === "object" && result.error !== null && "errmsg" in result.error
            ? (result.error as { errmsg: string }).errmsg
            : String(result.error);
    const status = result.response?.status;
    return status ? new ApiError(message, status) : new Error(message);
}

/**
 * SDK Response type (simplified)
 */
interface SdkResponse<T> {
    data?: T;
    error?: unknown;
    response?: Response;
    request?: Request;
}

/**
 * Unwraps an SDK response, extracting the data or throwing an error.
 * Handles 204 No Content responses by returning true for boolean types.
 *
 * @param result The SDK response object
 * @returns The unwrapped data
 * @throws Error if the response contains an error or no data
 */
export function unwrapSdkResponse<T>(result: SdkResponse<T>): T {
    // Check for errors first
    if (result.error !== undefined) {
        throw sdkError(result);
    }

    // Handle 204 No Content - return the data (which might be an empty object)
    if (result.response?.status === 204) {
        return result.data as T;
    }

    // Return data if it exists
    if (result.data !== undefined) {
        return result.data;
    }

    // No data and no error - this shouldn't happen
    throw new Error("SDK response contains neither data nor error");
}

/**
 * Unwraps an SDK response for operations that return empty/boolean responses.
 * Specifically handles 204 No Content responses by returning true.
 *
 * @param result The SDK response object
 * @returns true if successful, otherwise throws
 * @throws Error if the response contains an error
 */
export function unwrapEmptyResponse(result: SdkResponse<unknown>): boolean {
    // Check for errors first
    if (result.error !== undefined) {
        throw sdkError(result);
    }

    // Handle 204 No Content or any successful response
    if (result.response?.ok) {
        return true;
    }

    // Data exists and response was ok
    if (result.data !== undefined) {
        return true;
    }

    // No data and no error - this shouldn't happen
    throw new Error("SDK response contains neither data nor error");
}
