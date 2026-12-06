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

import { derived, get, writable, type Writable } from "svelte/store";
import { domainCompare } from "$lib/dns";
import { retrieveZone as APIRetrieveZone, getZone as APIGetZone } from "$lib/api/zone";
import { localError } from "$lib/stores/errors";
import type { Domain } from "$lib/model/domain";
import type { Zone } from "$lib/model/zone";
import { refreshDomains } from "$lib/stores/domains";

// Main store for the current zone
export const thisZone: Writable<Zone | null> = writable(null);

// Derived store to retrieve all domain aliases
export const thisAliases = derived(thisZone, ($thisZone) => {
    const aliases: Record<string, string[]> = {};
    if (!$thisZone?.services) return aliases;

    Object.entries($thisZone.services).forEach(([dn, services]) => {
        services?.forEach((svc) => {
            if (svc._svctype === "svcs.Alias" && svc.Service && typeof svc.Service === "object") {
                const record = (svc.Service as Record<string, unknown>).record as
                    | Record<string, any>
                    | undefined;
                // Only a CNAME really is an alias of the whole subdomain: the
                // other kinds point at a target the provider resolves.
                if (!record || record.Hdr?.Rrtype !== 5) return;

                const target = record.Target as string;
                aliases[target] = [...(aliases[target] || []), dn];
            }
        });
    });

    if (aliases["@"]) {
        aliases[""] = aliases["@"];
    }

    return aliases;
});

// Derived store to retrieve all subdomains, sorted
export const sortedDomains = derived(thisZone, ($thisZone) => {
    if (!$thisZone?.services) return null;

    return Object.keys($thisZone.services).sort(domainCompare);
});

// Derived store to retrieve all subdomains, sorted, and with all intermediates, empty, subdomains
export const sortedDomainsWithIntermediate = derived(sortedDomains, ($sortedDomains) =>
    $sortedDomains ? withIntermediates($sortedDomains) : $sortedDomains,
);

// withIntermediates adds to subdomains, sorted, the empty ones between them.
export function withIntermediates(sorted: Array<string>): Array<string> {
    if (sorted.length <= 1) return sorted;

    const domains = [sorted[0]];
    let previous = domains[0].split(".");

    for (let i = 1; i < sorted.length; i++) {
        const current = sorted[i].split(".");
        if (previous.length < current.length && previous[0] !== current[current.length - previous.length]) {
            domains.push(current.slice(current.length - previous.length).join("."));
        }
        while (previous.length + 1 < current.length) {
            previous = current.slice(current.length - previous.length - 1);
            domains.push(previous.join("."));
        }
        domains.push(current.join("."));
        previous = current;
    }

    return domains;
}

// Why the zone last asked for could not be loaded, for the page to show in
// place of it.
export const thisZoneError: Writable<{ zoneId: string; error: Error } | null> = writable(null);

// Counts the zones asked for: the answer for any but the last one is dropped,
// for the stores to only ever tell about the zone the page shows.
let lastZoneRequest = 0;

// showZone loads a zone in thisZone, unless it is already there. The pages
// wait for thisZone to hold it, or thisZoneError to tell why it does not.
export async function showZone(
    domain: Domain,
    zoneId: string,
    loadFetch?: typeof fetch,
): Promise<void> {
    if (get(thisZone)?.id === zoneId) return;

    await getZone(domain, zoneId, loadFetch);
}

// getZone loads a given zone in thisZone, or in thisZoneError why it could
// not. It returns the zone, or nothing when it failed or a later call took
// over.
export async function getZone(
    domain: Domain,
    zoneId: string,
    loadFetch?: typeof fetch,
): Promise<Zone | undefined> {
    const request = ++lastZoneRequest;
    thisZone.set(null);
    thisZoneError.set(null);

    try {
        const zone = await APIGetZone(domain, zoneId, loadFetch);
        if (request !== lastZoneRequest) return undefined;

        thisZone.set(zone);
        return zone;
    } catch (err) {
        const error = localError(err);
        if (request === lastZoneRequest) thisZoneError.set({ zoneId, error });
        return undefined;
    }
}

export async function retrieveZone(domain: Domain) {
    const meta = await APIRetrieveZone(domain);
    await refreshDomains();
    return meta;
}
