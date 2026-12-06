import { goto } from "$app/navigation";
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

import type { Color } from "@sveltestrap/sveltestrap";
import { randomUUID } from "$lib/utils/uuid";

export interface NewToast {
    type?: "info" | "success" | "warning" | "error";
    title?: string;
    message?: string;
    href?: string;
    timeout?: number | undefined;
    onclick?: () => void;
    // Something under way, that the toast follows until it is done.
    pending?: boolean;
    // An error nobody anticipated, as opposed to the ones we raise ourselves
    // when a provider refuses a change or a form is incomplete: only those are
    // worth offering to report.
    reportable?: boolean;
}

export class Toast implements NewToast {
    id: string = randomUUID();
    type: "info" | "success" | "warning" | "error" = "info";
    title: string = "";
    message: string = "";
    timeout: number | undefined = undefined;
    timeoutInterval: ReturnType<typeof setTimeout> | undefined = undefined;
    remainingTime: number | undefined = undefined;
    startTime: number | undefined = undefined;
    dismissFunc: (id: string) => void;
    onclick: undefined | (() => void) = undefined;
    pending: boolean = false;
    reportable: boolean = false;

    constructor(obj: NewToast, dismiss: (id: string) => void) {
        if (obj.reportable !== undefined) this.reportable = obj.reportable;
        if (obj.type !== undefined) this.type = obj.type;
        if (obj.title !== undefined) this.title = obj.title;
        if (obj.message !== undefined) this.message = obj.message;
        if (obj.onclick !== undefined) this.onclick = obj.onclick;
        if (obj.pending !== undefined) this.pending = obj.pending;
        if (obj.href !== undefined && this.onclick === undefined) {
            const href = obj.href;
            this.onclick = () => {
                if (href.startsWith('/')) {
                    // A full path, as whoever raised the toast wrote it.
                    // eslint-disable-next-line svelte/no-navigation-without-resolve
                    goto(href);
                } else {
                    window.location.href = href;
                }
            };
        }
        this.timeout = obj.timeout;

        this.dismissFunc = dismiss;

        if (this.timeout && (typeof document === "undefined" || !document.hidden)) this.resume();
    }

    dismiss() {
        this.dismissFunc(this.id);
    }

    pause() {
        if (this.timeoutInterval === undefined) return;
        clearTimeout(this.timeoutInterval);
        this.timeoutInterval = undefined;
        this.remainingTime =
            (this.remainingTime ?? this.timeout ?? 0) -
            (Date.now() - (this.startTime ?? Date.now()));
    }

    resume() {
        if (this.timeoutInterval !== undefined) return;
        if (this.remainingTime === undefined) this.remainingTime = this.timeout;
        if (!this.remainingTime) return;
        this.startTime = Date.now();
        this.timeoutInterval = setTimeout(() => this.dismissFunc(this.id), this.remainingTime);
    }

    getColor(): Color {
        switch (this.type) {
            case "info":
                return "info";
            case "success":
                return "success";
            case "warning":
                return "warning";
            case "error":
                return "danger";
            default:
                return "secondary";
        }
    }
}
