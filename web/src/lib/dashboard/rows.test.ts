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

import { describe, expect, it } from "vitest";

import { sectionRows, sectionSummary, worstCheckStatus } from "./rows";
import { dashboardThemes } from "./themes";
import type { DashboardDomain } from "$lib/model/dashboard";
import { makeService } from "$lib/test-utils/fixtures";
import { StatusCrit, StatusOK, StatusUnknown, StatusWarn } from "$lib/utils/checkers";

const dmarc = dashboardThemes[0].sections.find((s) => s.id === "dmarc")!;
const dkim = dashboardThemes[0].sections.find((s) => s.id === "dkim")!;

function domain(
    name: string,
    published: boolean,
    services: DashboardDomain["services"] = [],
): DashboardDomain {
    return {
        domain_id: name,
        domain: name,
        published_zone_id: published ? `${name}-zone` : undefined,
        has_unpublished_changes: false,
        services,
    };
}

const domains: DashboardDomain[] = [
    domain("b.org.", true, [
        {
            subdomain: "",
            service: makeService("svcs.DMARC", {}, { _id: "d1" }),
            checks: [
                { checker_id: "x", execution_id: "e1", status: StatusOK },
                { checker_id: "y", execution_id: "e2", status: StatusWarn },
            ],
        },
        { subdomain: "shop", service: makeService("svcs.DMARC", {}, { _id: "d2" }) },
    ]),
    domain("a.org.", true),
    domain("c.org.", false),
];

describe("dashboard rows", () => {
    it("lists services and the published domains lacking them", () => {
        const rows = sectionRows(domains, dmarc);
        expect(rows.map((r) => [r.fqdn, r.service?._id])).toEqual([
            ["a.org.", undefined],
            ["b.org.", "d1"],
            ["shop.b.org.", "d2"],
        ]);
        expect(rows[1].status).toBe(StatusWarn);
        expect(rows[2].status).toBeUndefined();
    });

    it("leaves out missing rows when the section does not ask for them", () => {
        expect(sectionRows(domains, dkim)).toEqual([]);
    });

    it("summarises a section over the published domains", () => {
        expect(sectionSummary(domains, dmarc)).toEqual({ covered: 1, published: 2, issues: 1 });
    });

    it("ignores unknown results when finding the worst status", () => {
        expect(
            worstCheckStatus([
                { checker_id: "x", execution_id: "e1", status: StatusUnknown },
                { checker_id: "y", execution_id: "e2", status: StatusCrit },
            ]),
        ).toBe(StatusCrit);
        expect(
            worstCheckStatus([{ checker_id: "x", execution_id: "e1", status: StatusUnknown }]),
        ).toBeUndefined();
    });
});
