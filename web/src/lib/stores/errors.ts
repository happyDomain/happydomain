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

import { get } from "svelte/store";

import { errorMessage, isReportable } from "$lib/api/errors";
import { NotAuthorizedError } from "$lib/hey-api";
import { toasts } from "$lib/stores/toasts";
import { t } from "$lib/translations";

export interface ShowErrorOptions {
    title?: string;
    // Puts the message of the error in a sentence telling what failed.
    message?: (error: string) => string;
}

/**
 * Shows an error in a toast, offering to report it when nobody planned for
 * it. A lost session is not the toast's to show: it is thrown again, for the
 * whole app to send the user to the login page.
 */
export function showError(e: unknown, { title, message }: ShowErrorOptions = {}): void {
    if (e instanceof NotAuthorizedError) throw e;
    const reportable = isReportable(e);
    const text = errorMessage(e, get(t) as (key: string) => string);
    toasts.addErrorToast({
        title,
        message: message ? message(text) : text,
        timeout: reportable ? 30000 : 10000,
        reportable,
    });
}

/**
 * Turns what a request threw into the error a page shows in place of what it
 * could not load. An error nobody planned for is also offered to report, as
 * the page has no way to. A lost session is thrown again, as by showError.
 */
export function localError(e: unknown): Error {
    if (e instanceof NotAuthorizedError) throw e;
    if (isReportable(e)) showError(e);
    return e instanceof Error ? e : new Error(String(e));
}
