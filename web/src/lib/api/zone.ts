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

import {
    getDomainsByDomainIdZoneByZoneId,
    getDomainsByDomainIdZoneByZoneIdExport,
    getDomainsByDomainIdRetrieveZone,
    postDomainsByDomainIdRetrieveZone,
    postDomainsByDomainIdZoneByZoneIdApplyChanges,
    postDomainsByDomainIdApplyZone,
    postDomainsByDomainIdZoneByZoneIdPrepareChanges,
    postDomainsByDomainIdZone,
    postDomainsByDomainIdZoneByZoneIdDiffByOldZoneId,
    postDomainsByDomainIdZoneByZoneIdDiffByOldZoneIdSummary,
    postDomainsByDomainIdZoneByZoneIdBySubdomainServices,
    patchDomainsByDomainIdZoneByZoneId,
    deleteDomainsByDomainIdZoneByZoneIdBySubdomainServicesByServiceId,
    postDomainsByDomainIdZoneByZoneIdRecords,
    postDomainsByDomainIdZoneByZoneIdRecordsDelete,
    patchDomainsByDomainIdZoneByZoneIdRecords,
} from "$lib/api-base/sdk.gen";
import type {
    HappydnsApplyOtherZoneForm,
    HappydnsImportMode,
    HappydnsImportProgressSnapshot,
    HappydnsService,
} from "$lib/api-base/types.gen";
import { printRR } from "$lib/dns";
import type { dnsRR } from "$lib/dns_rr";
import type { Correction, FullCorrection, SettingsChange } from "$lib/model/correction";
import type { Domain } from "$lib/model/domain";
import type { Zone, ZoneMeta } from "$lib/model/zone";
import { loadFetch } from "$lib/hey-api";
import { unwrapSdkResponse } from "./errors";

export async function getZone(
    domain: Domain,
    id: string,
    loadFetchFn?: typeof fetch,
): Promise<Zone> {
    return unwrapSdkResponse(
        await getDomainsByDomainIdZoneByZoneId({
            path: { domainId: domain.id, zoneId: id },
            ...(loadFetchFn ? { fetch: loadFetch(loadFetchFn) } : {}),
        }),
    ) as Zone;
}

// The text forms of a zone the server renders.
export type ZoneExportFormat = "absolute" | "relative" | "bind";

export async function exportZone(
    domain: Domain,
    id: string,
    format: ZoneExportFormat = "absolute",
): Promise<string> {
    return unwrapSdkResponse(
        await getDomainsByDomainIdZoneByZoneIdExport({
            path: { domainId: domain.id, zoneId: id },
            query: { format },
            parseAs: "text",
        }),
    ) as string;
}

export async function retrieveZone(domain: Domain): Promise<ZoneMeta> {
    return unwrapSdkResponse(
        await postDomainsByDomainIdRetrieveZone({
            path: { domainId: domain.id },
        }),
    );
}

export type RetrieveZoneProgress = HappydnsImportProgressSnapshot;

// getRetrieveZoneProgress tells how far the retrieval of the zone in flight
// is, null when none is.
export async function getRetrieveZoneProgress(
    domain: Domain,
): Promise<RetrieveZoneProgress | null> {
    const res = await getDomainsByDomainIdRetrieveZone({
        path: { domainId: domain.id },
    });
    if (res.response?.status === 204) {
        return null;
    }
    return unwrapSdkResponse(res) as RetrieveZoneProgress;
}

export async function applyZone(
    domain: Domain,
    id: string,
    wantedCorrections: Array<string>,
    commitMessage: string,
): Promise<ZoneMeta> {
    return unwrapSdkResponse(
        await postDomainsByDomainIdZoneByZoneIdApplyChanges({
            path: { domainId: domain.id, zoneId: id },
            body: { wantedCorrections, commitMessage },
        }),
    );
}

export interface PreparedZone {
    corrections: Array<FullCorrection>;
    nbDiffs: number;
    settingsChanges?: Array<SettingsChange>;
}

export async function prepareZone(
    domain: Domain,
    id: string,
    wantedCorrections: Array<string>,
): Promise<PreparedZone> {
    return unwrapSdkResponse(
        await postDomainsByDomainIdZoneByZoneIdPrepareChanges({
            path: { domainId: domain.id, zoneId: id },
            body: { wantedCorrections },
        }),
    ) as PreparedZone;
}

/**
 * Import a zone file, or a zone text, into the zone of a domain, as a new
 * revision of it: the zone being edited stays in the history, a draft being
 * committed first. The name of a File is told in the history; a text is told
 * as a zone file.
 */
export async function importZoneFile(
    domain: Domain,
    zone: File | string,
    mode: HappydnsImportMode,
): Promise<Zone> {
    return unwrapSdkResponse(
        await postDomainsByDomainIdZone({
            path: { domainId: domain.id },
            body: typeof zone === "string" ? { text: zone, mode } : { zone, mode },
        }),
    ) as Zone;
}

/**
 * Apply the zone of another domain, but its SOA and NS records, to the zone
 * of a domain, as a new revision of it, as importZoneFile does.
 */
export async function applyOtherZone(
    domain: Domain,
    form: HappydnsApplyOtherZoneForm,
): Promise<Zone> {
    return unwrapSdkResponse(
        await postDomainsByDomainIdApplyZone({
            path: { domainId: domain.id },
            body: form,
        }),
    ) as Zone;
}

export async function diffZone(
    domain: Domain,
    id1: string,
    id2: string,
): Promise<Array<Correction>> {
    return unwrapSdkResponse(
        await postDomainsByDomainIdZoneByZoneIdDiffByOldZoneId({
            path: { domainId: domain.id, zoneId: id2, oldZoneId: id1 },
        }),
    ) as Array<Correction>;
}

export async function diffZoneSummary(
    domain: Domain,
    id1: string,
    id2: string,
): Promise<{ nbDiffs: number }> {
    return unwrapSdkResponse(
        await postDomainsByDomainIdZoneByZoneIdDiffByOldZoneIdSummary({
            path: { domainId: domain.id, zoneId: id2, oldZoneId: id1 },
        }),
    ) as { nbDiffs: number };
}

export async function addZoneService(
    domain: Domain,
    id: string,
    service: HappydnsService,
): Promise<Zone> {
    let subdomain = service._domain;
    if (subdomain === "") subdomain = "@";

    return unwrapSdkResponse(
        await postDomainsByDomainIdZoneByZoneIdBySubdomainServices({
            path: { domainId: domain.id, zoneId: id, subdomain },
            body: service,
        }),
    ) as Zone;
}

export async function updateZoneService(
    domain: Domain,
    id: string,
    service: HappydnsService,
): Promise<Zone> {
    return unwrapSdkResponse(
        await patchDomainsByDomainIdZoneByZoneId({
            path: { domainId: domain.id, zoneId: id },
            body: service,
        }),
    ) as Zone;
}

export async function deleteZoneService(
    domain: Domain,
    id: string,
    service: HappydnsService,
): Promise<Zone> {
    let subdomain = service._domain;
    if (subdomain === "") subdomain = "@";

    const svcid = service._id || "";

    return unwrapSdkResponse(
        await deleteDomainsByDomainIdZoneByZoneIdBySubdomainServicesByServiceId({
            path: { domainId: domain.id, zoneId: id, subdomain, serviceId: svcid },
        }),
    ) as Zone;
}

export async function addZoneRecord(
    domain: Domain,
    id: string,
    subdomain: string,
    record: dnsRR,
): Promise<Zone> {
    return unwrapSdkResponse(
        await postDomainsByDomainIdZoneByZoneIdRecords({
            path: { domainId: domain.id, zoneId: id },
            body: [printRR(record, subdomain)],
        }),
    ) as Zone;
}

export async function deleteZoneRecord(
    domain: Domain,
    id: string,
    subdomain: string,
    record: dnsRR,
): Promise<Zone> {
    return unwrapSdkResponse(
        await postDomainsByDomainIdZoneByZoneIdRecordsDelete({
            path: { domainId: domain.id, zoneId: id },
            body: [printRR(record, subdomain)],
        }),
    ) as Zone;
}

export async function updateZoneRecord(
    domain: Domain,
    id: string,
    subdomain: string,
    newrr: dnsRR,
    oldrr: dnsRR,
): Promise<Zone> {
    return unwrapSdkResponse(
        await patchDomainsByDomainIdZoneByZoneIdRecords({
            path: { domainId: domain.id, zoneId: id },
            body: { oldrr: printRR(oldrr, subdomain), newrr: printRR(newrr, subdomain) },
        }),
    ) as Zone;
}
