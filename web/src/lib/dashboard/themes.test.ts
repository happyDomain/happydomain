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

import {
    caaIssuers,
    dashboardThemes,
    dashboardTypes,
    spfAll,
    type DashboardColumn,
} from "./themes";
import { makeService } from "$lib/test-utils/fixtures";

const txt = (Txt: string) => ({ txt: { Hdr: {}, Txt } });

function column(section: string, key: string): DashboardColumn {
    const s = dashboardThemes.flatMap((t) => t.sections).find((s) => s.id === section)!;
    return s.columns.find((c) => c.key === key)!;
}

describe("dashboard columns", () => {
    it("reads the DMARC tags", () => {
        const svc = makeService(
            "svcs.DMARC",
            txt("v=DMARC1; p=reject; rua=mailto:a@x.org,mailto:b@x.org"),
        );
        expect(column("dmarc", "p").value(svc)).toBe("reject");
        expect(column("dmarc", "sp").value(svc)).toBeUndefined();
        expect(column("dmarc", "pct").value(svc)).toBe("100");
        expect(column("dmarc", "rua").value(svc)).toBe("mailto:a@x.org, mailto:b@x.org");
    });

    it("reads the SPF policy, includes and lookups", () => {
        const svc = makeService("svcs.SPF", txt("v=spf1 mx include:_spf.a.org include:b.org ~all"));
        expect(spfAll(svc)).toBe("~all");
        expect(column("spf", "include").value(svc)).toBe("_spf.a.org, b.org");
        expect(column("spf", "lookups").value(svc)).toBe("3");
        expect(spfAll(makeService("svcs.SPF", txt("v=spf1 redirect=_spf.a.org")))).toBe(
            "redirect=_spf.a.org",
        );
        expect(spfAll(makeService("svcs.SPF", txt("v=spf1 all")))).toBe("+all");
    });

    it("sorts MX by preference", () => {
        const svc = makeService("svcs.MXs", {
            mx: [
                { Hdr: {}, Preference: 20, Mx: "mx2.a.org." },
                { Hdr: {}, Preference: 10, Mx: "mx1.a.org." },
            ],
        });
        expect(column("mx", "mx").value(svc)).toBe("10 mx1.a.org., 20 mx2.a.org.");
    });

    it("tells CAA modes apart", () => {
        const svc = makeService("svcs.CAAPolicy", {
            caa: [
                {
                    Hdr: {},
                    Flag: 0,
                    Tag: "issue",
                    Value: "letsencrypt.org; validationmethods=dns-01",
                },
                { Hdr: {}, Flag: 0, Tag: "issuewild", Value: ";" },
            ],
        });
        expect(caaIssuers(svc, "issue")).toBe("letsencrypt.org");
        expect(caaIssuers(svc, "issuewild")).toBe("none");
        expect(caaIssuers(svc, "issuemail")).toBe("any");
    });

    it("reads TLS-RPT reporting addresses", () => {
        const svc = makeService("svcs.TLS_RPT", txt("v=TLSRPTv1; rua=mailto:tls@a.org"));
        expect(column("tls-rpt", "rua").value(svc)).toBe("mailto:tls@a.org");
    });

    it("reads a DKIM key and a DKIM delegation", () => {
        const key = makeService("svcs.DKIMRecord", txt("v=DKIM1; k=ed25519; t=y; p=abc"));
        expect(column("dkim", "k").value(key)).toBe("ed25519");
        expect(column("dkim", "testing").value(key)).toBe("y");
        const cname = makeService("svcs.DKIMRedirection", {
            cname: { Hdr: {}, Target: "s1.dkim.x.net." },
        });
        expect(column("dkim", "target").value(cname)).toBe("s1.dkim.x.net.");
        expect(column("dkim", "k").value(cname)).toBeUndefined();
    });

    it("lists every type of every theme", () => {
        expect(dashboardTypes()).toContain("svcs.DMARC");
        expect(dashboardTypes()).toContain("abstract.MTASTS");
    });
});
