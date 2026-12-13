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

import { get, writable, type Writable } from "svelte/store";

import { listDashboardServices } from "$lib/api/dashboard";
import { dashboardTypes } from "$lib/dashboard/themes";
import type { DashboardDomain } from "$lib/model/dashboard";

/** The services of every dashboard theme, across all the domains of the user. */
export const dashboard: Writable<DashboardDomain[] | undefined> = writable(undefined);

export async function refreshDashboard(): Promise<DashboardDomain[]> {
    const data = await listDashboardServices(dashboardTypes());
    dashboard.set(data);
    return data;
}

let loading: Promise<DashboardDomain[]> | undefined;

/**
 * Load the dashboard unless it is already loaded, or being loaded: the
 * overview and the theme pages share one request.
 */
export function ensureDashboard(): Promise<DashboardDomain[]> {
    const data = get(dashboard);
    if (data !== undefined) return Promise.resolve(data);
    loading ??= refreshDashboard().finally(() => (loading = undefined));
    return loading;
}
