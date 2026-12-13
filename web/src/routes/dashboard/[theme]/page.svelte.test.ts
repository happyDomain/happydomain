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

import { render, screen, within } from "@testing-library/svelte";
import { afterEach, beforeAll, describe, expect, it, vi } from "vitest";

const api = vi.hoisted(() => ({ listDashboardServices: vi.fn() }));
vi.mock("$lib/api/dashboard", () => api);

const toasts = vi.hoisted(() => ({ addErrorToast: vi.fn(), addToast: vi.fn() }));
vi.mock("$lib/stores/toasts", () => ({ toasts }));

import { dashboardThemes } from "$lib/dashboard/themes";
import type { DashboardDomain } from "$lib/model/dashboard";
import { dashboard } from "$lib/stores/dashboard";
import { makeService } from "$lib/test-utils/fixtures";
import { loadTranslations } from "$lib/translations";
import { StatusCrit } from "$lib/utils/checkers";
import Page from "./+page.svelte";

const txt = (Txt: string) => ({ txt: { Hdr: {}, Txt } });

const domains: DashboardDomain[] = [
    {
        domain_id: "d1",
        domain: "a.example.",
        published_zone_id: "z1",
        has_unpublished_changes: true,
        services: [
            {
                subdomain: "",
                service: makeService("svcs.DMARC", txt("v=DMARC1; p=reject"), { _id: "s1" }),
                checks: [{ checker_id: "dmarc", execution_id: "e1", status: StatusCrit }],
            },
        ],
    },
    {
        domain_id: "d2",
        domain: "b.example.",
        published_zone_id: "z2",
        has_unpublished_changes: false,
        services: [],
    },
    { domain_id: "d3", domain: "c.example.", has_unpublished_changes: false, services: [] },
];

beforeAll(async () => {
    await loadTranslations("en", "/");
});

afterEach(() => {
    vi.resetAllMocks();
    dashboard.set(undefined);
});

const email = dashboardThemes.find((t) => t.id === "email")!;

function dmarcTable(): HTMLElement {
    const heading = screen.getByRole("heading", { name: "DMARC" });
    return heading.closest("section")!;
}

describe("dashboard theme page", () => {
    it("lists the published services, the missing ones and their checks", async () => {
        api.listDashboardServices.mockResolvedValue(domains);
        render(Page, { props: { data: { theme: email } } });

        const section = await screen.findByRole("heading", { name: "DMARC" }).then(dmarcTable);
        const rows = within(section).getAllByRole("row").slice(1);
        expect(rows).toHaveLength(2);

        expect(rows[0]).toHaveTextContent("a.example.");
        expect(rows[0]).toHaveTextContent("reject");
        expect(rows[0]).toHaveTextContent("Unpublished draft");
        expect(within(rows[0]).getByText("Critical")).toBeInTheDocument();

        expect(rows[1]).toHaveTextContent("b.example.");
        expect(rows[1]).toHaveTextContent("Not set up");

        expect(screen.getByText(/1 domain was never published/)).toBeInTheDocument();
    });

    it("tells when the services cannot be loaded", async () => {
        api.listDashboardServices.mockRejectedValue(new Error("boom"));
        render(Page, { props: { data: { theme: email } } });

        expect(
            await screen.findByText(/Unable to load the services of your domains/),
        ).toBeInTheDocument();
        expect(screen.getByRole("button", { name: "Retry" })).toBeInTheDocument();
    });
});
