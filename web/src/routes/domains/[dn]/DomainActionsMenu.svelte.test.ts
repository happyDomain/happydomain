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

import { cleanup, render, screen } from "@testing-library/svelte";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Domain } from "$lib/model/domain";
import type { Provider } from "$lib/model/provider";
import { domains } from "$lib/stores/domains";
import { providers } from "$lib/stores/providers";
import { thisZone } from "$lib/stores/thiszone";
import { makeZone } from "$lib/test-utils/fixtures";
import { loadTranslations } from "$lib/translations";
import DomainActionsMenu from "./DomainActionsMenu.svelte";

beforeAll(async () => {
    await loadTranslations("en", "/");
});

afterEach(() => {
    cleanup();
    domains.set(undefined);
    providers.set(undefined);
    thisZone.set(null);
});

function setup(readonly: boolean) {
    const origin = {
        id: "d1",
        domain: "example.com.",
        id_provider: "p1",
        zone_history: ["z1"],
    } as unknown as Domain;
    domains.set([origin]);
    providers.set([
        { _id: "p1", _srctype: "DDNSServer", _readonly: readonly } as unknown as Provider,
    ]);
    thisZone.set(makeZone({ id: "z1" }));
    return { origin, selectedDomain: "d1", selectedHistory: "z1", onretrieveZoneDone: () => {} };
}

describe("DomainActionsMenu", () => {
    it("leads to the checks of the domain, whatever they found", async () => {
        render(DomainActionsMenu, setup(false));

        await userEvent.setup().click(screen.getByRole("button", { name: /More actions/ }));
        expect(await screen.findByText("Manage checks")).toHaveAttribute(
            "href",
            "/domains/example.com./checkers",
        );
    });

    it("offers to import a zone and to save it through a writable provider", async () => {
        render(DomainActionsMenu, setup(false));

        await userEvent.setup().click(screen.getByRole("button", { name: /More actions/ }));
        expect(await screen.findByText("Import into the zone…")).not.toHaveClass("disabled");
        expect(screen.getByText("Save as a template")).not.toHaveClass("disabled");
    });

    it("disables the changes to the zone, telling why, through a read-only provider", async () => {
        render(DomainActionsMenu, setup(true));

        await userEvent.setup().click(screen.getByRole("button", { name: /More actions/ }));
        expect(await screen.findByText("Import into the zone…")).toHaveClass("disabled");
        expect(screen.getByText("Import into the zone…")).toHaveAttribute(
            "title",
            expect.stringMatching(/read-only/),
        );
        // Saving the zone as a template does not change it.
        expect(screen.getByText("Save as a template")).not.toHaveClass("disabled");
    });
});
