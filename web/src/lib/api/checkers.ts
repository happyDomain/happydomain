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
    getCheckers,
    getCheckersByCheckerId,
    getCheckersByCheckerIdOptions,
    putCheckersByCheckerIdOptions,
    getDomainsByDomainCheckers,
    getDomainsByDomainCheckersByCheckerIdExecutions,
    postDomainsByDomainCheckersByCheckerIdExecutions,
    deleteDomainsByDomainCheckersByCheckerIdExecutions,
    deleteDomainsByDomainCheckersByCheckerIdExecutionsByExecutionId,
    getDomainsByDomainCheckersByCheckerIdExecutionsByExecutionId,
    getDomainsByDomainCheckersByCheckerIdExecutionsByExecutionIdObservations,
    getDomainsByDomainCheckersByCheckerIdExecutionsByExecutionIdMetrics,
    getDomainsByDomainCheckersByCheckerIdExecutionsByExecutionIdObservationsByObsKeyReport,
    getDomainsByDomainCheckersByCheckerIdExecutionsByExecutionIdResults,
    getDomainsByDomainCheckersByCheckerIdMetrics,
    getDomainsByDomainCheckersByCheckerIdOptions,
    putDomainsByDomainCheckersByCheckerIdOptions,
    getDomainsByDomainCheckersByCheckerIdPlans,
    postDomainsByDomainCheckersByCheckerIdPlans,
    putDomainsByDomainCheckersByCheckerIdPlansByPlanId,
    getDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckers,
    getDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdExecutions,
    postDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdExecutions,
    deleteDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdExecutions,
    deleteDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdExecutionsByExecutionId,
    getDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdExecutionsByExecutionId,
    getDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdExecutionsByExecutionIdObservations,
    getDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdExecutionsByExecutionIdMetrics,
    getDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdExecutionsByExecutionIdObservationsByObsKeyReport,
    getDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdExecutionsByExecutionIdResults,
    getDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdMetrics,
    getDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdOptions,
    putDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdOptions,
    getDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdPlans,
    postDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdPlans,
    putDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdPlansByPlanId,
    postDomainsByDomainCheckersByCheckerIdExecutionsByExecutionIdShare,
    postDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdExecutionsByExecutionIdShare,
    getSharedChecksByShareId,
    getSharedChecksByShareIdMetrics,
    getSharedChecksByShareIdObservations,
    getSharedChecksByShareIdObservationsByObsKeyReport,
    getSharedChecksByShareIdResults,
} from "$lib/api-base/sdk.gen";
import type {
    CheckerCheckerDefinition,
    CheckerCheckerOptions,
    CheckerCheckMetric,
    HappydnsCheckEvaluation,
    HappydnsCheckPlan,
    HappydnsCheckPlanWritable,
    HappydnsCheckShareLink,
    HappydnsCheckerOptions,
    HappydnsCheckerOptionsPositional,
    HappydnsCheckerRunRequest,
    HappydnsCheckerStatus,
    HappydnsExecution,
    HappydnsObservationSnapshot,
    HappydnsSharedCheck,
} from "$lib/api-base/types.gen";

// Workaround: hey-api/openapi-ts drops the `data` field from HappydnsObservationSnapshot
// because swagger generates `additionalProperties: {type: object}` which the codegen cannot handle.
// The API does return a `data` field of type Record<string, unknown>.
export type ObservationSnapshotWithData = HappydnsObservationSnapshot & {
    readonly data: Record<string, unknown>;
};
import { unwrapSdkResponse, unwrapEmptyResponse } from "./errors";
import { loadFetch } from "$lib/hey-api";

// Global (non-scoped) checker functions

export async function listCheckers(
    loadFetchFn?: typeof fetch,
): Promise<Record<string, CheckerCheckerDefinition>> {
    return unwrapSdkResponse(await getCheckers(loadFetchFn ? { fetch: loadFetch(loadFetchFn) } : undefined)) as Record<string, CheckerCheckerDefinition>;
}

export async function getCheckStatus(checkerId: string): Promise<CheckerCheckerDefinition> {
    return unwrapSdkResponse(
        await getCheckersByCheckerId({ path: { checkerId } }),
    ) as CheckerCheckerDefinition;
}

export async function getCheckOptions(checkerId: string): Promise<HappydnsCheckerOptionsPositional[]> {
    return (unwrapSdkResponse(
        await getCheckersByCheckerIdOptions({ path: { checkerId } }),
    ) as HappydnsCheckerOptionsPositional[]) ?? [];
}

export async function updateCheckOptions(
    checkerId: string,
    options: HappydnsCheckerOptions,
    keystore: string = "",
): Promise<HappydnsCheckerOptions> {
    return unwrapSdkResponse(
        await putCheckersByCheckerIdOptions({
            path: { checkerId },
            query: keystore ? { keystore } : undefined,
            body: options as CheckerCheckerOptions,
        }),
    ) as HappydnsCheckerOptions;
}

// Scope-aware helpers

export interface CheckerScope {
    /** Omit to target the admin (global) scope. */
    domainId?: string;
    zoneId?: string;
    subdomain?: string;
    serviceId?: string;
    /**
     * Read a report through a public share link instead: the execution
     * functions below then ignore the checker and execution identifiers.
     */
    shareId?: string;
}

function isServiceScope(scope: CheckerScope): scope is CheckerScope & { domainId: string; zoneId: string; subdomain: string; serviceId: string } {
    return !!(scope.domainId && scope.zoneId && scope.subdomain !== undefined && scope.serviceId);
}

function isAdminScope(scope: CheckerScope): boolean {
    return !scope.domainId;
}

// getScopedCheckStatus returns the checker status for a single checker at
// the given target scope, or undefined if the checker is not available there.
// For admin scope (no domainId), returns CheckerCheckerDefinition from the
// global /checkers/{id} route; for domain/service scopes, returns
// HappydnsCheckerStatus (which also carries plan, enabledRules and
// precheckFailures populated against effective options).
export async function getScopedCheckStatus(
    scope: CheckerScope,
    checkerId: string,
): Promise<HappydnsCheckerStatus | CheckerCheckerDefinition | undefined> {
    if (isAdminScope(scope)) {
        try { return await getCheckStatus(checkerId); } catch { return undefined; }
    }
    const list = await listScopedCheckers(scope, { withAvailables: true });
    return list.find((s) => s.id === checkerId);
}

export async function listScopedCheckers(
    scope: CheckerScope,
    options?: { withAvailables?: boolean },
    loadFetchFn?: typeof fetch,
): Promise<HappydnsCheckerStatus[]> {
    const fetchOpt = loadFetchFn ? { fetch: loadFetch(loadFetchFn) } : {};
    const query = options?.withAvailables ? { with_availables: true } : undefined;
    let list: HappydnsCheckerStatus[];
    if (isServiceScope(scope)) {
        list = (unwrapSdkResponse(
            await getDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckers({
                path: { domain: scope.domainId, zoneid: scope.zoneId, subdomain: scope.subdomain, serviceid: scope.serviceId },
                query,
                ...fetchOpt,
            }),
        ) as HappydnsCheckerStatus[]) ?? [];
    } else {
        list = (unwrapSdkResponse(
            await getDomainsByDomainCheckers({ path: { domain: scope.domainId! }, query, ...fetchOpt }),
        ) as HappydnsCheckerStatus[]) ?? [];
    }
    return list.sort((a, b) =>
        (a.name || a.id || "").localeCompare(b.name || b.id || ""),
    );
}

export async function listScopedExecutions(
    scope: CheckerScope,
    checkerId: string,
    options?: { includePlanned?: boolean; limit?: number },
): Promise<HappydnsExecution[]> {
    const query = {
        ...(options?.includePlanned ? { include_planned: true } : {}),
        ...(options?.limit ? { limit: options.limit } : {}),
    };
    if (isServiceScope(scope)) {
        return (unwrapSdkResponse(
            await getDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdExecutions({
                path: { domain: scope.domainId, zoneid: scope.zoneId, subdomain: scope.subdomain, serviceid: scope.serviceId, checkerId },
                query,
            }),
        ) as HappydnsExecution[]) ?? [];
    }
    return (unwrapSdkResponse(
        await getDomainsByDomainCheckersByCheckerIdExecutions({
            path: { domain: scope.domainId!, checkerId },
            query,
        }),
    ) as HappydnsExecution[]) ?? [];
}

export async function triggerScopedCheck(
    scope: CheckerScope,
    checkerId: string,
    request?: HappydnsCheckerRunRequest,
): Promise<HappydnsExecution> {
    if (isServiceScope(scope)) {
        return unwrapSdkResponse(
            await postDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdExecutions({
                path: { domain: scope.domainId, zoneid: scope.zoneId, subdomain: scope.subdomain, serviceid: scope.serviceId, checkerId },
                body: request,
            }),
        ) as HappydnsExecution;
    }
    return unwrapSdkResponse(
        await postDomainsByDomainCheckersByCheckerIdExecutions({
            path: { domain: scope.domainId!, checkerId },
            body: request,
        }),
    ) as HappydnsExecution;
}

export async function getScopedExecution(
    scope: CheckerScope,
    checkerId: string,
    executionId: string,
): Promise<HappydnsExecution> {
    if (isServiceScope(scope)) {
        return unwrapSdkResponse(
            await getDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdExecutionsByExecutionId({
                path: { domain: scope.domainId, zoneid: scope.zoneId, subdomain: scope.subdomain, serviceid: scope.serviceId, checkerId, executionId },
            }),
        ) as HappydnsExecution;
    }
    return unwrapSdkResponse(
        await getDomainsByDomainCheckersByCheckerIdExecutionsByExecutionId({
            path: { domain: scope.domainId!, checkerId, executionId },
        }),
    ) as HappydnsExecution;
}

export async function deleteScopedExecution(
    scope: CheckerScope,
    checkerId: string,
    executionId: string,
): Promise<boolean> {
    if (isServiceScope(scope)) {
        return unwrapEmptyResponse(
            await deleteDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdExecutionsByExecutionId({
                path: { domain: scope.domainId, zoneid: scope.zoneId, subdomain: scope.subdomain, serviceid: scope.serviceId, checkerId, executionId },
            }),
        );
    }
    return unwrapEmptyResponse(
        await deleteDomainsByDomainCheckersByCheckerIdExecutionsByExecutionId({
            path: { domain: scope.domainId!, checkerId, executionId },
        }),
    );
}

export async function deleteAllScopedExecutions(
    scope: CheckerScope,
    checkerId: string,
): Promise<boolean> {
    if (isServiceScope(scope)) {
        return unwrapEmptyResponse(
            await deleteDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdExecutions({
                path: { domain: scope.domainId, zoneid: scope.zoneId, subdomain: scope.subdomain, serviceid: scope.serviceId, checkerId },
            }),
        );
    }
    return unwrapEmptyResponse(
        await deleteDomainsByDomainCheckersByCheckerIdExecutions({
            path: { domain: scope.domainId!, checkerId },
        }),
    );
}

export async function getScopedExecutionResults(
    scope: CheckerScope,
    checkerId: string,
    executionId: string,
): Promise<HappydnsCheckEvaluation> {
    if (scope.shareId) {
        return unwrapSdkResponse(
            await getSharedChecksByShareIdResults({ path: { shareId: scope.shareId } }),
        ) as HappydnsCheckEvaluation;
    }
    if (isServiceScope(scope)) {
        return unwrapSdkResponse(
            await getDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdExecutionsByExecutionIdResults({
                path: { domain: scope.domainId, zoneid: scope.zoneId, subdomain: scope.subdomain, serviceid: scope.serviceId, checkerId, executionId },
            }),
        ) as HappydnsCheckEvaluation;
    }
    return unwrapSdkResponse(
        await getDomainsByDomainCheckersByCheckerIdExecutionsByExecutionIdResults({
            path: { domain: scope.domainId!, checkerId, executionId },
        }),
    ) as HappydnsCheckEvaluation;
}

export async function getScopedExecutionObservations(
    scope: CheckerScope,
    checkerId: string,
    executionId: string,
): Promise<ObservationSnapshotWithData> {
    if (scope.shareId) {
        return unwrapSdkResponse(
            await getSharedChecksByShareIdObservations({ path: { shareId: scope.shareId } }),
        ) as ObservationSnapshotWithData;
    }
    if (isServiceScope(scope)) {
        return unwrapSdkResponse(
            await getDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdExecutionsByExecutionIdObservations({
                path: { domain: scope.domainId, zoneid: scope.zoneId, subdomain: scope.subdomain, serviceid: scope.serviceId, checkerId, executionId },
            }),
        ) as ObservationSnapshotWithData;
    }
    return unwrapSdkResponse(
        await getDomainsByDomainCheckersByCheckerIdExecutionsByExecutionIdObservations({
            path: { domain: scope.domainId!, checkerId, executionId },
        }),
    ) as ObservationSnapshotWithData;
}

export async function getScopedCheckOptions(
    scope: CheckerScope,
    checkerId: string,
): Promise<HappydnsCheckerOptionsPositional[]> {
    if (isAdminScope(scope)) {
        return getCheckOptions(checkerId);
    }
    if (isServiceScope(scope)) {
        return (unwrapSdkResponse(
            await getDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdOptions({
                path: { domain: scope.domainId, zoneid: scope.zoneId, subdomain: scope.subdomain, serviceid: scope.serviceId, checkerId },
            }),
        ) as HappydnsCheckerOptionsPositional[]) ?? [];
    }
    return (unwrapSdkResponse(
        await getDomainsByDomainCheckersByCheckerIdOptions({
            path: { domain: scope.domainId!, checkerId },
        }),
    ) as HappydnsCheckerOptionsPositional[]) ?? [];
}

export async function updateScopedCheckOptions(
    scope: CheckerScope,
    checkerId: string,
    options: HappydnsCheckerOptions,
    keystore: string = "",
): Promise<HappydnsCheckerOptions> {
    const query = keystore ? { keystore } : undefined;
    if (isAdminScope(scope)) {
        return updateCheckOptions(checkerId, options, keystore);
    }
    if (isServiceScope(scope)) {
        return unwrapSdkResponse(
            await putDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdOptions({
                path: { domain: scope.domainId, zoneid: scope.zoneId, subdomain: scope.subdomain, serviceid: scope.serviceId, checkerId },
                query,
                body: options,
            }),
        ) as HappydnsCheckerOptions;
    }
    return unwrapSdkResponse(
        await putDomainsByDomainCheckersByCheckerIdOptions({
            path: { domain: scope.domainId!, checkerId },
            query,
            body: options,
        }),
    ) as HappydnsCheckerOptions;
}

/**
 * Identifier of the options of one scope among the objects holding secrets,
 * as the server names them, to find the keystore they are sealed in.
 */
export function checkerOptionsObjectId(
    checkerId: string,
    userId: string | undefined,
    scope: CheckerScope,
): string {
    return [checkerId, userId ?? "", scope.domainId ?? "", scope.serviceId ?? ""].join("|");
}

export async function getScopedCheckPlans(
    scope: CheckerScope,
    checkerId: string,
): Promise<HappydnsCheckPlan[]> {
    if (isServiceScope(scope)) {
        return (unwrapSdkResponse(
            await getDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdPlans({
                path: { domain: scope.domainId, zoneid: scope.zoneId, subdomain: scope.subdomain, serviceid: scope.serviceId, checkerId },
            }),
        ) as HappydnsCheckPlan[]) ?? [];
    }
    return (unwrapSdkResponse(
        await getDomainsByDomainCheckersByCheckerIdPlans({
            path: { domain: scope.domainId!, checkerId },
        }),
    ) as HappydnsCheckPlan[]) ?? [];
}

export async function createScopedCheckPlan(
    scope: CheckerScope,
    checkerId: string,
    plan: HappydnsCheckPlan | HappydnsCheckPlanWritable,
): Promise<HappydnsCheckPlan> {
    if (isServiceScope(scope)) {
        return unwrapSdkResponse(
            await postDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdPlans({
                path: { domain: scope.domainId, zoneid: scope.zoneId, subdomain: scope.subdomain, serviceid: scope.serviceId, checkerId },
                body: plan as HappydnsCheckPlanWritable,
            }),
        ) as HappydnsCheckPlan;
    }
    return unwrapSdkResponse(
        await postDomainsByDomainCheckersByCheckerIdPlans({
            path: { domain: scope.domainId!, checkerId },
            body: plan as HappydnsCheckPlanWritable,
        }),
    ) as HappydnsCheckPlan;
}

export async function updateScopedCheckPlan(
    scope: CheckerScope,
    checkerId: string,
    planId: string,
    plan: HappydnsCheckPlan | HappydnsCheckPlanWritable,
): Promise<HappydnsCheckPlan> {
    if (isServiceScope(scope)) {
        return unwrapSdkResponse(
            await putDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdPlansByPlanId({
                path: { domain: scope.domainId, zoneid: scope.zoneId, subdomain: scope.subdomain, serviceid: scope.serviceId, checkerId, planId },
                body: plan as HappydnsCheckPlanWritable,
            }),
        ) as HappydnsCheckPlan;
    }
    return unwrapSdkResponse(
        await putDomainsByDomainCheckersByCheckerIdPlansByPlanId({
            path: { domain: scope.domainId!, checkerId, planId },
            body: plan as HappydnsCheckPlanWritable,
        }),
    ) as HappydnsCheckPlan;
}

// --- Metrics types and API functions ---

export type CheckMetric = CheckerCheckMetric;

export async function getScopedCheckerMetrics(
    scope: CheckerScope,
    checkerId: string,
    limit: number = 100,
): Promise<CheckMetric[]> {
    if (isServiceScope(scope)) {
        return unwrapSdkResponse(
            await getDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdMetrics({
                path: { domain: scope.domainId, zoneid: scope.zoneId, subdomain: scope.subdomain, serviceid: scope.serviceId, checkerId },
                query: { limit },
            }),
        ) as CheckMetric[];
    }
    return unwrapSdkResponse(
        await getDomainsByDomainCheckersByCheckerIdMetrics({
            path: { domain: scope.domainId!, checkerId },
            query: { limit },
        }),
    ) as CheckMetric[];
}

export async function getScopedExecutionMetrics(
    scope: CheckerScope,
    checkerId: string,
    executionId: string,
): Promise<CheckMetric[]> {
    if (scope.shareId) {
        return unwrapSdkResponse(
            await getSharedChecksByShareIdMetrics({ path: { shareId: scope.shareId } }),
        ) as CheckMetric[];
    }
    if (isServiceScope(scope)) {
        return unwrapSdkResponse(
            await getDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdExecutionsByExecutionIdMetrics({
                path: { domain: scope.domainId, zoneid: scope.zoneId, subdomain: scope.subdomain, serviceid: scope.serviceId, checkerId, executionId },
            }),
        ) as CheckMetric[];
    }
    return unwrapSdkResponse(
        await getDomainsByDomainCheckersByCheckerIdExecutionsByExecutionIdMetrics({
            path: { domain: scope.domainId!, checkerId, executionId },
        }),
    ) as CheckMetric[];
}

// HTML report functions

export async function getScopedExecutionHTMLReport(
    scope: CheckerScope,
    checkerId: string,
    executionId: string,
    obsKey: string,
): Promise<string> {
    if (scope.shareId) {
        return unwrapSdkResponse(
            await getSharedChecksByShareIdObservationsByObsKeyReport({
                path: { shareId: scope.shareId, obsKey },
            }),
        ) as string;
    }
    if (isServiceScope(scope)) {
        return unwrapSdkResponse(
            await getDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdExecutionsByExecutionIdObservationsByObsKeyReport({
                path: { domain: scope.domainId, zoneid: scope.zoneId, subdomain: scope.subdomain, serviceid: scope.serviceId, checkerId, executionId, obsKey },
            }),
        ) as string;
    }
    return unwrapSdkResponse(
        await getDomainsByDomainCheckersByCheckerIdExecutionsByExecutionIdObservationsByObsKeyReport({
            path: { domain: scope.domainId!, checkerId, executionId, obsKey },
        }),
    ) as string;
}

// Share links

// createExecutionShare returns the public, read-only link to an execution
// report. Sharing the same execution again returns the same link until it
// expires.
export async function createExecutionShare(
    scope: CheckerScope,
    checkerId: string,
    executionId: string,
): Promise<HappydnsCheckShareLink> {
    if (isServiceScope(scope)) {
        return unwrapSdkResponse(
            await postDomainsByDomainZoneByZoneidBySubdomainServicesByServiceidCheckersByCheckerIdExecutionsByExecutionIdShare({
                path: { domain: scope.domainId, zoneid: scope.zoneId, subdomain: scope.subdomain, serviceid: scope.serviceId, checkerId, executionId },
            }),
        ) as HappydnsCheckShareLink;
    }
    return unwrapSdkResponse(
        await postDomainsByDomainCheckersByCheckerIdExecutionsByExecutionIdShare({
            path: { domain: scope.domainId!, checkerId, executionId },
        }),
    ) as HappydnsCheckShareLink;
}

// getSharedCheck returns the execution and checker behind a share link.
export async function getSharedCheck(shareId: string): Promise<HappydnsSharedCheck> {
    return unwrapSdkResponse(
        await getSharedChecksByShareId({ path: { shareId } }),
    ) as HappydnsSharedCheck;
}

// shareLinkURL returns the address of the page showing a shared report.
export function shareLinkURL(shareId: string): string {
    return `${window.location.origin}/checks/${encodeURIComponent(shareId)}/`;
}
