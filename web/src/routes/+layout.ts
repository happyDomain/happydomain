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

import { resolve } from "$app/paths";
import { redirect, type Load } from "@sveltejs/kit";
import { get } from "svelte/store";

import { NotAuthorizedError } from "$lib/hey-api";
import { toasts } from "$lib/stores/toasts";
import { refreshUserSession, userSession } from "$lib/stores/usersession";
import { config as tsConfig, locale, loadTranslations, t } from "$lib/translations";

export const ssr = false;
export const trailingSlash = "always";

const sw_state = { triedUpdate: false, hasUpdate: false };

// The new worker only takes over once the current one has handled every
// request under way, in any tab: until the page reloads, it tells the click
// was heard, and why it takes long.
const UPGRADE_SLOW_AFTER = 5000;

function startUpgrade(installingWorker: ServiceWorker) {
    const pending = toasts.addToast({
        title: get(t)("upgrade.title"),
        message: get(t)("upgrade.pending"),
        pending: true,
    });
    setTimeout(
        () => toasts.setMessage(pending.id, get(t)("upgrade.pending-long")),
        UPGRADE_SLOW_AFTER,
    );
    installingWorker.postMessage("SKIP_WAITING");
}

function onSWupdate(sw_state: { hasUpdate: boolean }, installingWorker: ServiceWorker) {
    if (!sw_state.hasUpdate) {
        const offer = toasts.addToast({
            title: get(t)("upgrade.title"),
            message: get(t)("upgrade.content"),
            onclick: () => {
                offer.dismiss();
                startUpgrade(installingWorker);
            },
        });
    }
    sw_state.hasUpdate = true;
}

export const load: Load = async ({ route, url, fetch }) => {
    const { MODE } = import.meta.env;

    const initLocale =
        url.searchParams.get("lang") ||
        locale.get() ||
        (window?.navigator.language ? window.navigator.language.substring(0, 2) : null) ||
        window?.navigator.languages[0] ||
        tsConfig?.fallbackLocale ||
        "en";

    await loadTranslations(initLocale, url.pathname);

    if (MODE == "production" && "serviceWorker" in navigator) {
        navigator.serviceWorker.ready.then((registration) => {
            registration.onupdatefound = () => {
                const installingWorker = registration.installing;

                if (installingWorker === null) return;

                installingWorker.onstatechange = () => {
                    if (installingWorker.state === "installed") {
                        if (navigator.serviceWorker.controller) {
                            onSWupdate(sw_state, installingWorker);
                        }
                    }
                };
            };

            if (!sw_state.triedUpdate) {
                sw_state.triedUpdate = true;
                // Fetching the script fails while the server is unreachable:
                // the running worker stays in place, so there is nothing to report.
                const update = (reg: ServiceWorkerRegistration) => reg.update().catch(() => {});
                update(registration);
                setInterval(update, 36000000, registration);
            }
        });

        let refreshing = false;
        navigator.serviceWorker.addEventListener("controllerchange", () => {
            if (!refreshing) {
                window.location.reload();
                refreshing = true;
            }
        });
    }

    // Load user session if any
    try {
        const user = await refreshUserSession(fetch);
        if (!url.searchParams.has("lang") && user.settings && user.settings.language && get(locale) != user.settings.language) {
            locale.set(user.settings.language);
        }
    } catch (err) {
        // Without the server, the session cannot be checked: let a known
        // user carry on with what the service worker has kept rather than
        // sending them to the login page. Nobody known: there is nothing to
        // show them.
        if ((err instanceof NotAuthorizedError || !get(userSession).id) && route.id != null && route.id != "/login" && route.id != "/forgotten-password" && route.id != "/register" && !route.id.startsWith("/resolver") && !route.id.startsWith("/generator") && route.id != "/providers/features" && !route.id.startsWith("/email-validation") && !route.id.startsWith("/checks/")) {
            toasts.addToast({
                type: 'error',
                title: get(t)("errors.session.title"),
                message: get(t)("errors.session.content"),
                timeout: 10000,
            });
            throw redirect(302, resolve("/login") + "?next=" + encodeURIComponent(url.pathname + url.search));
        }
    }

    // sw_state drives the service worker update flow above; nothing on the
    // page reads it.
    return {};
};
