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

import type { HappydnsStatus } from "$lib/api-base/types.gen";
import type { DashboardSection } from "$lib/dashboard/themes";
import type { DashboardCheck, DashboardDomain } from "$lib/model/dashboard";
import type { ServiceWithValue } from "$lib/model/service.svelte";
import { StatusUnknown, StatusWarn } from "$lib/utils/checkers";

/** A line of a dashboard table: a service of a (sub)domain, or its absence. */
export interface DashboardRow {
    domain: DashboardDomain;
    /** Relative to the domain, "" for the apex. */
    subdomain: string;
    fqdn: string;
    /** Absent on a "missing" row. */
    service?: ServiceWithValue;
    checks: DashboardCheck[];
    /** Worst result of the checks, undefined when none ran. */
    status?: HappydnsStatus;
}

export function fqdn(subdomain: string, domain: string): string {
    return subdomain ? `${subdomain}.${domain}` : domain;
}

/** Worst status among checks, results of unknown status left aside. */
export function worstCheckStatus(checks: DashboardCheck[]): HappydnsStatus | undefined {
    let worst: HappydnsStatus | undefined;
    for (const check of checks) {
        if (check.status === StatusUnknown) continue;
        if (worst === undefined || check.status > worst) worst = check.status;
    }
    return worst;
}

/**
 * The rows of a section, sorted by name. With showMissing, a published domain
 * without any service of the section gets a row of its own.
 */
export function sectionRows(domains: DashboardDomain[], section: DashboardSection): DashboardRow[] {
    const rows: DashboardRow[] = [];
    for (const domain of domains) {
        const services = domain.services.filter((s) => section.types.includes(s.service._svctype));
        for (const s of services) {
            const checks = s.checks ?? [];
            rows.push({
                domain,
                subdomain: s.subdomain,
                fqdn: fqdn(s.subdomain, domain.domain),
                service: s.service,
                checks,
                status: worstCheckStatus(checks),
            });
        }
        if (!services.length && section.showMissing && domain.published_zone_id) {
            rows.push({ domain, subdomain: "", fqdn: domain.domain, checks: [] });
        }
    }
    return rows.sort((a, b) => a.fqdn.localeCompare(b.fqdn));
}

export interface SectionSummary {
    /** Published domains having at least one service of the section. */
    covered: number;
    /** Published domains. */
    published: number;
    /** Services whose worst check is a warning or worse. */
    issues: number;
}

export function sectionSummary(
    domains: DashboardDomain[],
    section: DashboardSection,
): SectionSummary {
    const published = domains.filter((d) => d.published_zone_id);
    const rows = sectionRows(published, { ...section, showMissing: false });
    return {
        covered: new Set(rows.map((r) => r.domain.domain_id)).size,
        published: published.length,
        issues: rows.filter((r) => r.status !== undefined && r.status >= StatusWarn).length,
    };
}
