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

import { getProviderSettings } from "$lib/api/provider_settings";
import { localError } from "$lib/stores/errors";
import type { CustomForm } from "$lib/model/custom_form.svelte";
import { isProvider, type Provider } from "$lib/model/provider";
import type { ProviderSettingsState } from "$lib/model/provider_settings";
import { randomUUID } from "$lib/utils/uuid";

export class ProviderForm {
    ptype: string = $state("");
    state: number = $state(0);
    providerId: string = $state("");
    form: CustomForm | undefined = $state(undefined);
    value: ProviderSettingsState = $state({ state: 0 });
    nextInProgress: boolean = $state(false);
    previousInProgress: boolean = $state(false);
    // Why the last step asked for could not be reached, shown in the form.
    error: Error | null = $state(null);
    // The keystore chosen for the credentials, empty for none.
    keystore: string = $state("");
    on_previous: null | (() => void);
    on_done: (prv: Provider) => void;

    constructor(
        ptype: string,
        on_done: (prv: Provider) => void,
        providerId: string | null = null,
        value: ProviderSettingsState | null = null,
        on_previous: null | (() => void) = null,
    ) {
        this.ptype = ptype;
        this.state = -1;
        this.providerId = providerId ? providerId : randomUUID();
        this.form = undefined;
        this.value = value ? value : { recall: this.providerId, state: this.state };
        this.on_done = on_done;
        this.on_previous = on_previous;

        if (!this.value.Provider || !Object.keys(this.value.Provider).length) {
            const sstore = sessionStorage.getItem("newprovider-" + this.providerId);
            if (sstore) {
                const data = JSON.parse(sstore);
                if (data) {
                    if (data._id) this.value._id = data._id;
                    this.value._comment = data._comment;
                    this.value.Provider = data.Provider;
                }
            }
        }
        if (!this.value.recall) {
            this.value.recall = this.providerId;
        }

        this.nextInProgress = false;
        this.previousInProgress = false;
    }

    async changeState(toState: number): Promise<CustomForm | undefined> {
        if (toState == -1) {
            this.state = toState;
            this.form = undefined;
            if (this.on_previous) this.on_previous();
            return undefined;
        } else {
            this.error = null;
            try {
                const res = await getProviderSettings(
                    this.ptype,
                    toState,
                    this.value,
                    undefined,
                    this.keystore,
                );
                this.state = toState;
                if (res.values) {
                    this.value.Provider = { ...this.value.Provider, ...res.values };
                }
                this.form = res.form;
                return res.form;
            } catch (e) {
                if (isProvider(e)) {
                    sessionStorage.removeItem("newprovider-" + this.providerId);
                    // No step is left to show, nor to submit a second time.
                    this.form = undefined;
                    this.on_done(e);
                    return undefined;
                } else {
                    this.nextInProgress = false;
                    this.previousInProgress = false;
                    // The form stays on the step it was, telling why.
                    this.error = localError(e);
                    return undefined;
                }
            }
        }
    }

    saveState() {
        sessionStorage.setItem("newprovider-" + this.providerId, JSON.stringify(this.value));
    }

    async nextState() {
        this.nextInProgress = true;
        this.saveState();
        if (this.form && this.form.nextButtonLink) {
            window.location.href = this.form.nextButtonLink;
        } else {
            await this.changeState(
                this.form && this.form.nextButtonState ? this.form.nextButtonState : 0,
            );
        }
        this.nextInProgress = false;
    }

    async previousState() {
        this.previousInProgress = true;
        this.saveState();
        if (this.form && this.form.previousButtonLink) {
            window.location.href = this.form.previousButtonLink;
        } else {
            await this.changeState(
                this.form && this.form.previousButtonState ? this.form.previousButtonState : 0,
            );
        }
        this.previousInProgress = false;
    }
}
