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

import { render, screen } from "@testing-library/svelte";
import { afterEach, beforeAll, describe, expect, it, vi } from "vitest";

const api = vi.hoisted(() => ({ listDashboardServices: vi.fn() }));
vi.mock("$lib/api/dashboard", () => api);

const toasts = vi.hoisted(() => ({ addErrorToast: vi.fn(), addToast: vi.fn() }));
vi.mock("$lib/stores/toasts", () => ({ toasts }));

import type { DashboardDomain } from "$lib/model/dashboard";
import { dashboard } from "$lib/stores/dashboard";
import { makeService } from "$lib/test-utils/fixtures";
import { loadTranslations } from "$lib/translations";
import { StatusWarn } from "$lib/utils/checkers";
import Page from "./+page.svelte";

const domains: DashboardDomain[] = [
    {
        domain_id: "d1",
        domain: "a.example.",
        published_zone_id: "z1",
        has_unpublished_changes: false,
        services: [
            {
                subdomain: "",
                service: makeService("svcs.DMARC", {}, { _id: "s1" }),
                checks: [{ checker_id: "dmarc", execution_id: "e1", status: StatusWarn }],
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
];

beforeAll(async () => {
    await loadTranslations("en", "/");
});

afterEach(() => {
    vi.resetAllMocks();
    dashboard.set(undefined);
});

describe("dashboard overview", () => {
    it("shows one tile per theme, with coverage and issues", async () => {
        api.listDashboardServices.mockResolvedValue(domains);
        render(Page);

        expect(await screen.findByRole("link", { name: "Email" })).toHaveAttribute(
            "href",
            "/dashboard/email",
        );
        expect(screen.getByRole("link", { name: "Security" })).toBeInTheDocument();

        const dmarc = screen.getByText("DMARC").closest("li")!;
        expect(dmarc).toHaveTextContent("1 of 2 domains");
        expect(dmarc).toHaveTextContent("1 issue");
    });
});
