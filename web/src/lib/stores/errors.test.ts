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

import { readable } from "svelte/store";
import { beforeEach, describe, expect, it, vi } from "vitest";

const toasted = vi.hoisted(() => [] as Array<Record<string, unknown>>);
vi.mock("$lib/stores/toasts", () => ({
    toasts: { addErrorToast: (o: Record<string, unknown>) => toasted.push(o) },
}));
vi.mock("$lib/translations", () => ({
    t: readable((key: string) => `[${key}]`),
}));

import {
    ApiError,
    KeystoreLockedError,
    NotAuthorizedError,
    ServerUnreachableError,
} from "$lib/hey-api";
import { localError, showError } from "./errors";

beforeEach(() => {
    toasted.length = 0;
});

describe("showError", () => {
    it("offers to report an error nobody planned for", () => {
        showError(new ApiError("storage is down", 500), { title: "Cannot delete" });
        expect(toasted).toEqual([
            expect.objectContaining({
                title: "Cannot delete",
                message: "storage is down",
                reportable: true,
            }),
        ]);
    });

    it("shows an expected error, translated, without offering to report it", () => {
        showError(new ServerUnreachableError("Failed to fetch"));
        expect(toasted).toEqual([
            expect.objectContaining({ message: "[errors.unreachable]", reportable: false }),
        ]);
    });

    it("puts the message of the error in the sentence given", () => {
        showError(new ServerUnreachableError("Failed to fetch"), {
            message: (error) => `Cannot delete: ${error}`,
        });
        expect(toasted).toEqual([
            expect.objectContaining({ message: "Cannot delete: [errors.unreachable]" }),
        ]);
    });

    it("throws a lost session again, for the whole app", () => {
        const err = new NotAuthorizedError("gone");
        expect(() => showError(err)).toThrow(err);
        expect(toasted).toEqual([]);
    });
});

describe("localError", () => {
    it("keeps an Error as it is", () => {
        const err = new TypeError("NetworkError when attempting to fetch resource.");
        expect(localError(err)).toBe(err);
    });

    it("turns anything else into an Error", () => {
        expect(localError("boom")).toEqual(new Error("boom"));
    });

    it("keeps a keystore left locked for the page to show", () => {
        const err = new KeystoreLockedError("This keystore is locked.", { ref: "ks" } as any);
        expect(localError(err)).toBe(err);
    });

    it("throws a lost session again, for the whole app", () => {
        const err = new NotAuthorizedError("gone");
        expect(() => localError(err)).toThrow(err);
    });

    it("also offers to report an error nobody planned for", () => {
        const err = new ApiError("storage is down", 500);
        expect(localError(err)).toBe(err);
        expect(toasted).toEqual([
            expect.objectContaining({ message: "storage is down", reportable: true }),
        ]);
    });

    it("leaves an expected error to the page alone", () => {
        localError(new ApiError("zone not found", 404));
        localError(new ServerUnreachableError("Failed to fetch"));
        expect(toasted).toEqual([]);
    });
});
