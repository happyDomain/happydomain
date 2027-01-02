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

import { get, writable } from "svelte/store";
import { t } from "$lib/translations";
import { Toast, type NewToast } from "$lib/model/toast";
import { diagnostics } from "$lib/stores/diagnostics";

function createToastsStore() {
    const { subscribe, update } = writable<Toast[]>([]);

    const addToast = (o: NewToast) => {
        const toast = new Toast(o, dismiss);

        update((all: Toast[]) => {
            all.unshift(toast);
            return all;
        });

        return toast;
    };

    // setMessage changes what an already displayed toast says.
    const setMessage = (id: string, message: string) => {
        update((all: Toast[]) => {
            const toast = all.find((t: Toast) => t.id === id);
            if (toast) toast.message = message;
            return all;
        });
    };

    const addErrorToast = (o: NewToast) => {
        if (!o.title) o.title = get(t)("interface.generic-error-title");
        if (!o.type) o.type = "error";

        // Only errors we didn't anticipate are worth remembering: expected
        // errors (e.g. "could not resolve example.com") tend to carry a
        // domain name, which diagnostics must never contain.
        if (o.reportable) diagnostics.record(String(o.message ?? ""), o.title);

        return addToast(o);
    };

    const dismiss = (id: string) => {
        update((all: Toast[]) => all.filter((t: Toast) => t.id !== id));
    };

    return {
        subscribe,

        addToast,
        addErrorToast,
        setMessage,

        dismiss,
    };
}

export const toasts = createToastsStore();
