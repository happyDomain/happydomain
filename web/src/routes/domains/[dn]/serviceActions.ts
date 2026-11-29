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

import { get } from "svelte/store";

import { deleteZoneService, updateZoneService } from "$lib/api/zone";
import type { HappydnsService } from "$lib/api-base/types.gen";
import type { Domain } from "$lib/model/domain";
import { domainLink } from "$lib/stores/domains";
import { thisZone } from "$lib/stores/thiszone";

/** Whether the service may be deleted: the origin of a zone may not. */
export function isDeletable(service: HappydnsService): boolean {
    return (
        !!service._id &&
        service._svctype !== "abstract.Origin" &&
        service._svctype !== "abstract.NSOnlyOrigin"
    );
}

/** The path of the editor of the service, without the base path. */
export function servicePath(origin: Domain, zoneId: string, service: HappydnsService): string {
    const subdomain = service._domain === "" || service._domain === "@" ? "@" : service._domain;
    return `/domains/${encodeURIComponent(domainLink(origin.id))}/${encodeURIComponent(zoneId)}/${encodeURIComponent(subdomain)}/${encodeURIComponent(service._id!)}`;
}

/** Deletes the service from the zone in thisZone. */
export async function deleteService(origin: Domain, service: HappydnsService): Promise<void> {
    const zone = get(thisZone);
    if (!zone) return;

    thisZone.set(await deleteZoneService(origin, zone.id, service));
}

/** Saves the service, as changed in place (its TTL), to the zone in thisZone. */
export async function saveService(origin: Domain, service: HappydnsService): Promise<void> {
    const zone = get(thisZone);
    if (!zone) return;

    thisZone.set(await updateZoneService(origin, zone.id, service));
}
