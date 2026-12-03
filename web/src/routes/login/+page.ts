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

import { base, resolve } from "$app/paths";
import { redirect, type Load } from "@sveltejs/kit";
import { get } from "svelte/store";

import { safeNext } from "$lib/next";
import { appConfig } from "$lib/stores/config";
import { userSession } from "$lib/stores/usersession";

export const ssr = true;
export const prerender = true;

export const load: Load = async ({ parent, url }) => {
    const data = await parent();

    if (get(appConfig).disable_embedded_login && get(appConfig).oidc_configured) {
        // Carried through the OIDC round trip, as the login button does.
        const next = safeNext(url);
        redirect(302, `${base}/auth/oidc` + (next ? "?next=" + encodeURIComponent(next) : ""));
    } else if (get(userSession).email) {
        // Already logged in, typically after a session hiccup sent the user
        // here: carry on to where they were heading.
        redirect(302, safeNext(url) ?? resolve("/"));
    }

    return data;
};
