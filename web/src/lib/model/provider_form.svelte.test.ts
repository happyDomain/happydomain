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

import { beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("$lib/api/provider_settings", () => ({ getProviderSettings: vi.fn() }));

import { getProviderSettings } from "$lib/api/provider_settings";
import { KeystoreLockedError, NotAuthorizedError } from "$lib/hey-api";
import type { CustomForm } from "$lib/model/custom_form.svelte";
import { ProviderForm } from "./provider_form.svelte";

const step0 = { nextButtonState: 1 } as CustomForm;
const step1 = { previousButtonState: 0 } as CustomForm;
const offline = new TypeError("NetworkError when attempting to fetch resource.");

describe("ProviderForm", () => {
    let form: ProviderForm;

    beforeEach(() => {
        sessionStorage.clear();
        vi.mocked(getProviderSettings).mockReset();
        form = new ProviderForm("OVHAPI", vi.fn());
    });

    it("keeps why the first step could not be loaded", async () => {
        vi.mocked(getProviderSettings).mockRejectedValue(offline);

        await expect(form.changeState(0)).resolves.toBeUndefined();

        expect(form.error).toBe(offline);
        expect(form.form).toBeUndefined();
    });

    it("stays on the current step when the next one fails", async () => {
        vi.mocked(getProviderSettings).mockResolvedValueOnce({ form: step0 });
        await form.changeState(0);

        vi.mocked(getProviderSettings).mockRejectedValue(offline);
        await form.nextState();

        expect(form.error).toBe(offline);
        expect(form.form).toEqual(step0);
        expect(form.state).toBe(0);
        expect(form.nextInProgress).toBe(false);
    });

    it("stays on the current step when the previous one fails", async () => {
        vi.mocked(getProviderSettings).mockResolvedValueOnce({ form: step1 });
        await form.changeState(1);

        vi.mocked(getProviderSettings).mockRejectedValue(offline);
        await form.previousState();

        expect(form.error).toBe(offline);
        expect(form.form).toEqual(step1);
        expect(form.previousInProgress).toBe(false);
    });

    it("leaves the last step once the provider is created", async () => {
        const done = vi.fn();
        form = new ProviderForm("OVHAPI", done);
        vi.mocked(getProviderSettings).mockResolvedValueOnce({ form: step0 });
        await form.changeState(0);

        const created = { _id: "p1", _srctype: "OVHAPI", Provider: {} };
        vi.mocked(getProviderSettings).mockRejectedValue(created);
        await form.nextState();

        expect(done).toHaveBeenCalledWith(created);
        expect(form.form).toBeUndefined();
    });

    it("leaves the form when going back before the first step", async () => {
        vi.mocked(getProviderSettings).mockResolvedValueOnce({ form: step0 });
        await form.changeState(0);

        await form.changeState(-1);

        expect(form.form).toBeUndefined();
    });

    it("forgets the error once a step loads", async () => {
        vi.mocked(getProviderSettings).mockRejectedValueOnce(offline);
        await form.changeState(0);

        vi.mocked(getProviderSettings).mockResolvedValueOnce({ form: step0 });
        await form.changeState(0);

        expect(form.error).toBeNull();
        expect(form.form).toEqual(step0);
    });

    it("keeps a keystore left locked, for the user to try again", async () => {
        const locked = new KeystoreLockedError("This keystore is locked.", { ref: "ks" } as any);
        vi.mocked(getProviderSettings).mockRejectedValue(locked);

        await expect(form.changeState(0)).resolves.toBeUndefined();

        expect(form.error).toBe(locked);
    });

    it("leaves a lost session to the whole app", async () => {
        vi.mocked(getProviderSettings).mockRejectedValue(new NotAuthorizedError("gone"));

        await expect(form.changeState(0)).rejects.toBeInstanceOf(NotAuthorizedError);
        expect(form.error).toBeNull();
    });
});
