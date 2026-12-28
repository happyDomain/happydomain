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

import { get } from "svelte/store";
import { describe, it, expect } from "vitest";

import { config, loadTranslations, t, tOr } from "./translations";

async function load(locale: string, key = "") {
    const loader = config.loaders?.find((l) => l.locale === locale && l.key === key);
    expect(loader, `no loader for ${locale}/${key}`).toBeDefined();
    return (await loader!.loader()) as Record<string, any>;
}

describe("translations", () => {
    it("keeps the application translations", async () => {
        const en = await load("en");
        expect(en.compliance.title).toBeTruthy();
        expect(en.common).toBeTruthy();
    });

    it("merges the translations owned by the services", async () => {
        const en = await load("en");
        // Shipped by web/src/lib/services/svcs.ForSale/locales/en.json
        expect(en.resources.FORSALE).toBeTruthy();
        // A service subtree must not shadow its siblings.
        expect(en.compliance.forsale).toBeTruthy();
        expect(en.compliance.spf).toBeTruthy();
        expect(en.compliance.title).toBeTruthy();
    });

    it("merges services translations for every offered locale", async () => {
        const fr = await load("fr");
        expect(fr.compliance.forsale).toBeTruthy();
        expect(fr.resources.CAA).toBeTruthy();
    });

    it("gives the services their translations, and echoes back unknown keys", async () => {
        await loadTranslations("en", "/");
        // What $lib/services/infos.ts relies on to fall back on the name
        // registered by the backend.
        expect(t.get("svcinfo.svcs.NoSuchService.name")).toBe("svcinfo.svcs.NoSuchService.name");
        expect(t.get("svcinfo.svcs.ForSale.name")).toBe("Domain For Sale");
    });

    it("falls back when there is no translation", async () => {
        await loadTranslations("en", "/");
        expect(get(tOr)("domaininfo.status-descriptions.ok", "ok")).toBe(
            "The domain is active with no restrictions.",
        );
        expect(get(tOr)("domaininfo.status-descriptions.unknown", "unknown")).toBe("unknown");
        expect(get(tOr)("domaininfo.status-descriptions.unknown", undefined)).toBeUndefined();
    });

    it("does not mutate the application translations while merging", async () => {
        const first = await load("en");
        const second = await load("en");
        expect(first).not.toBe(second);
        expect(Object.keys(second.compliance).length).toBe(Object.keys(first.compliance).length);
    });
});

describe("Slovak localization", () => {
    function leaves(value: Record<string, unknown>, prefix = ""): Record<string, string> {
        return Object.fromEntries(Object.entries(value).flatMap(([key, item]) => {
            const full = prefix ? `${prefix}.${key}` : key;
            return typeof item === "string" ? [[full, item]] : Object.entries(leaves(item as Record<string, unknown>, full));
        }));
    }

    it("covers every English application and service message with the same parameters", async () => {
        const en = leaves(await load("en"));
        const sk = leaves(await load("sk"));
        expect(Object.keys(sk).sort()).toEqual(Object.keys(en).sort());
        const parameters = (message: string) => [...new Set([...message.matchAll(/\{\{\s*([^}:;\s]+)/g)].map((m) => m[1]))].sort();
        for (const [key, message] of Object.entries(en)) {
            expect(sk[key].trim(), key).not.toBe("");
            expect(parameters(sk[key]), key).toEqual(parameters(message));
        }
    });

    it("offers Slovenčina and keeps the English fallback", async () => {
        expect((await load("en", "locales")).sk).toBe("Slovenčina");
        expect(config.fallbackLocale).toBe("en");
    });

    it("loads Slovak application and service text and switches back to English", async () => {
        await loadTranslations("sk", "/domains");
        expect(t.get("svcinfo.svcs.ForSale.name")).toBe("Doména na predaj");
        expect(t.get("compliance.title")).toBe("Súlad záznamov s pravidlami");
        await loadTranslations("en", "/domains");
        expect(t.get("svcinfo.svcs.ForSale.name")).toBe("Domain For Sale");
    });
    it.each([[0, "0 záznamov"], [1, "1 záznam"], [2, "2 záznamy"], [4, "4 záznamy"], [5, "5 záznamov"]])("uses Slovak count forms for %s", async (count, expected) => {
        await loadTranslations("sk", "/domains");
        expect(t.get("domains.n-records", { count })).toBe(expected);
    });

});
