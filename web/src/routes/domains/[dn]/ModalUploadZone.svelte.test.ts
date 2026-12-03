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

import { cleanup, render, screen, waitFor } from "@testing-library/svelte";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeAll, describe, expect, it, vi } from "vitest";

const api = vi.hoisted(() => ({ applyZoneTemplate: vi.fn(), listZoneTemplates: vi.fn() }));
vi.mock("$lib/api/zone_template", () => api);

const zoneApi = vi.hoisted(() => ({
    applyOtherZone: vi.fn(),
    importZoneFile: vi.fn(),
}));
vi.mock("$lib/api/zone", async (importOriginal) => ({
    ...(await importOriginal<typeof import("$lib/api/zone")>()),
    ...zoneApi,
}));

const toasts = vi.hoisted(() => ({ addErrorToast: vi.fn(), addToast: vi.fn() }));
vi.mock("$lib/stores/toasts", () => ({ toasts }));

import type { HappydnsDomainWithCheckStatus } from "$lib/api-base/types.gen";
import type { Domain } from "$lib/model/domain";
import type { ZoneTemplate } from "$lib/model/zone_template";
import { domains } from "$lib/stores/domains";
import { zoneTemplates } from "$lib/stores/zone_templates";
import { makeZone } from "$lib/test-utils/fixtures";
import { stubWebAnimations } from "$lib/test-utils/animations";
import { loadTranslations } from "$lib/translations";
import ModalUploadZone, { controls, type ImportSource } from "./ModalUploadZone.svelte";
import { controls as ctrlDiffZone } from "./ModalDiffZone.svelte";

const domain = {
    id: "d1",
    domain: "example.com.",
    id_provider: "p1",
    zone_history: ["wip", "published"],
} as unknown as Domain;

function tpl(id: string, name: string, userId?: string): ZoneTemplate {
    return {
        id,
        name,
        userId,
        origin: "example.org.",
        default_ttl: 3600,
        services: {},
    } as unknown as ZoneTemplate;
}

function other(id: string, name: string, history: string[] = ["z"], group = "") {
    return {
        id,
        domain: name,
        group,
        zone_history: history,
    } as unknown as HappydnsDomainWithCheckStatus;
}

beforeAll(async () => {
    await loadTranslations("en", "/");
    stubWebAnimations();
});

afterEach(() => {
    cleanup();
    vi.resetAllMocks();
    zoneTemplates.set(undefined);
    domains.set(undefined);
});

function open(source?: ImportSource, dn: Domain = domain) {
    const onimported = vi.fn();
    render(ModalUploadZone, { domain: dn, onimported });
    controls.Open(source);
    return onimported;
}

describe("ModalUploadZone", () => {
    it("merges a zone file given as text into the zone of the domain", async () => {
        const user = userEvent.setup();
        const revision = makeZone({ id: "revision" });
        zoneApi.importZoneFile.mockResolvedValue(revision);
        const onimported = open();

        await user.type(await screen.findByLabelText("From text"), "www 3600 IN A 192.0.2.1");
        expect(screen.getByText("Import into the zone of example.com.")).toBeVisible();
        expect(screen.getByText(/stays in the history/)).toBeVisible();
        await user.click(screen.getByRole("button", { name: "Merge into the zone" }));

        await waitFor(() => expect(onimported).toHaveBeenCalledWith(revision));
        const [dn, file, mode] = zoneApi.importZoneFile.mock.calls[0];
        expect([dn, file, mode]).toEqual([domain, "www 3600 IN A 192.0.2.1", "merge"]);
        expect(toasts.addToast).toHaveBeenCalledWith(
            expect.objectContaining({ title: "Zone imported" }),
        );
    });

    it("imports the first zone of a domain without one, with no mode to choose", async () => {
        const user = userEvent.setup();
        const first = makeZone({ id: "first" });
        zoneApi.importZoneFile.mockResolvedValue(first);
        const empty = { ...domain, zone_history: [] } as Domain;
        const onimported = open("text", empty);

        await user.type(await screen.findByLabelText("From text"), "www 3600 IN A 192.0.2.1");
        expect(screen.queryByLabelText(/Replace/)).toBeNull();
        expect(screen.queryByText(/stays in the history/)).toBeNull();
        await user.click(screen.getByRole("button", { name: "Import" }));

        await waitFor(() => expect(onimported).toHaveBeenCalledWith(first));
        // Into no zone, merging and replacing are the same.
        expect(zoneApi.importZoneFile.mock.calls[0][2]).toBe("merge");
        expect(toasts.addToast).not.toHaveBeenCalled();
    });

    it("replaces the services by those of another domain", async () => {
        const user = userEvent.setup();
        domains.set([
            other("d1", "example.com.", ["z"], "Work"),
            other("d3", "zzz.org."),
            other("d5", "zzz.net.", ["z"], "Work"),
            other("d2", "another.net.", ["z"], "Work"),
            other("d4", "empty.org.", [], "Empty"),
        ]);
        zoneApi.applyOtherZone.mockResolvedValue(makeZone({ id: "revision" }));
        const onimported = open("domain");

        const choice = (await screen.findByLabelText("Domain")) as HTMLSelectElement;
        // Grouped as everywhere else, without the groups left empty.
        expect(
            Array.from(choice.querySelectorAll("optgroup"), (g) => [
                g.label,
                Array.from(g.querySelectorAll("option"), (o) => o.text),
            ]),
        ).toEqual([
            ["Work", ["another.net.", "zzz.net."]],
            ["Miscellaneous", ["zzz.org."]],
        ]);
        expect(choice.value).toBe("d2");
        await user.selectOptions(choice, "zzz.org.");
        await user.click(screen.getByLabelText(/Replace/));
        await user.click(screen.getByRole("button", { name: "Replace the zone" }));

        await waitFor(() => expect(onimported).toHaveBeenCalled());
        expect(zoneApi.applyOtherZone).toHaveBeenCalledWith(domain, {
            domain_id: "d3",
            mode: "overwrite",
        });
        expect(toasts.addToast).toHaveBeenCalledWith(
            expect.objectContaining({ title: "Zone of zzz.org. imported" }),
        );
    });

    it("chooses another domain when the one chosen is gone", async () => {
        const user = userEvent.setup();
        domains.set([other("d2", "another.net."), other("d3", "zzz.org.")]);
        zoneApi.applyOtherZone.mockResolvedValue(makeZone({ id: "revision" }));
        const onimported = open("domain");

        const choice = (await screen.findByLabelText("Domain")) as HTMLSelectElement;
        await user.selectOptions(choice, "zzz.org.");
        domains.set([other("d2", "another.net."), other("d3", "zzz.org.", [])]);

        await waitFor(() =>
            expect((screen.getByLabelText("Domain") as HTMLSelectElement).value).toBe("d2"),
        );
        await user.click(screen.getByRole("button", { name: "Merge into the zone" }));

        await waitFor(() => expect(onimported).toHaveBeenCalled());
        expect(zoneApi.applyOtherZone).toHaveBeenCalledWith(domain, {
            domain_id: "d2",
            mode: "merge",
        });
    });

    it("merges the template chosen into the zone being edited", async () => {
        const user = userEvent.setup();
        api.listZoneTemplates.mockResolvedValue([tpl("t1", "Mail", "u1"), tpl("t2", "Workspace")]);
        const applied = makeZone({ id: "revision" });
        api.applyZoneTemplate.mockResolvedValue(applied);
        const onimported = open("template");

        const choice = await screen.findByLabelText("Template");
        await user.selectOptions(choice, "Workspace");
        await user.click(screen.getByRole("button", { name: "Merge into the zone" }));

        await waitFor(() => expect(onimported).toHaveBeenCalledWith(applied));
        expect(api.applyZoneTemplate).toHaveBeenCalledWith(domain, {
            template_id: "t2",
            mode: "merge",
        });
        expect(toasts.addToast).toHaveBeenCalledWith(
            expect.objectContaining({ title: "Template “Workspace” applied" }),
        );
    });

    it("replaces the zone by the template chosen", async () => {
        const user = userEvent.setup();
        api.listZoneTemplates.mockResolvedValue([tpl("t1", "Mail", "u1")]);
        api.applyZoneTemplate.mockResolvedValue(makeZone({ id: "revision" }));
        const onimported = open("template");

        await screen.findByLabelText("Template");
        await user.click(screen.getByLabelText(/Replace/));
        await user.click(screen.getByRole("button", { name: "Replace the zone" }));

        await waitFor(() => expect(onimported).toHaveBeenCalled());
        expect(api.applyZoneTemplate).toHaveBeenCalledWith(domain, {
            template_id: "t1",
            mode: "overwrite",
        });
    });

    it("points to the templates page when there is none", async () => {
        api.listZoneTemplates.mockResolvedValue([]);
        open("template");

        expect(await screen.findByText(/You have no template yet/)).toBeVisible();
        expect(screen.getByRole("link", { name: "Manage my templates" })).toHaveAttribute(
            "href",
            "/templates",
        );
        expect(screen.getByRole("button", { name: "Merge into the zone" })).toBeDisabled();
    });

    it("tells why the import failed", async () => {
        const user = userEvent.setup();
        api.listZoneTemplates.mockResolvedValue([tpl("t1", "Mail", "u1")]);
        api.applyZoneTemplate.mockRejectedValue(
            new Error("The service svcs.MXs of the apex is invalid"),
        );
        const onimported = open("template");

        await screen.findByLabelText("Template");
        await user.click(screen.getByRole("button", { name: "Merge into the zone" }));

        expect(
            await screen.findByText("The service svcs.MXs of the apex is invalid"),
        ).toBeVisible();
        expect(onimported).not.toHaveBeenCalled();
    });

    it("opens the changes from the toast", async () => {
        const user = userEvent.setup();
        api.listZoneTemplates.mockResolvedValue([tpl("t1", "Mail", "u1")]);
        const revision = makeZone({ id: "revision" });
        api.applyZoneTemplate.mockResolvedValue(revision);
        const openDiff = vi.spyOn(ctrlDiffZone, "Open").mockImplementation(() => {});
        const onimported = open("template");

        await screen.findByLabelText("Template");
        await user.click(screen.getByRole("button", { name: "Merge into the zone" }));

        await waitFor(() => expect(onimported).toHaveBeenCalledWith(revision));
        toasts.addToast.mock.calls[0][0].onclick();
        expect(openDiff).toHaveBeenCalled();
    });

    it("offers no template nor domain to a domain without zone", async () => {
        domains.set([other("d2", "another.net.")]);
        open("template", { ...domain, zone_history: [] } as Domain);

        expect(await screen.findAllByText(/This domain has no zone yet: fetch it/)).toHaveLength(2);
        expect(screen.getByRole("button", { name: "Import" })).toBeDisabled();
        expect(api.listZoneTemplates).not.toHaveBeenCalled();
    });

    it("tells in the template tab why the templates could not be loaded, and retries", async () => {
        const user = userEvent.setup();
        api.listZoneTemplates.mockRejectedValueOnce(new Error("unreachable"));
        open("template");

        expect(await screen.findByText("unreachable")).toBeVisible();
        expect(screen.getByText("Unable to load the templates")).toBeVisible();
        expect(screen.getByRole("button", { name: "Merge into the zone" })).toBeDisabled();

        // The other tabs still work, without the error of the template tab.
        await user.click(screen.getByText("From text"));
        expect(screen.getByText("unreachable").closest(".tab-pane")).not.toHaveClass("active");

        await user.click(screen.getByText("From a template"));
        api.listZoneTemplates.mockResolvedValue([tpl("t1", "Mail", "u1")]);
        await user.click(screen.getByRole("button", { name: "Try again" }));

        expect(await screen.findByLabelText("Template")).toHaveValue("t1");
        expect(screen.queryByText("unreachable")).toBeNull();
    });
});
