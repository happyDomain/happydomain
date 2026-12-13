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

import type {
    dnsTypeCAA,
    dnsTypeCNAME,
    dnsTypeMX,
    dnsTypeSSHFP,
    dnsTypeTLSA,
    dnsTypeTXT,
} from "$lib/dns_rr";
import type { ServiceWithValue } from "$lib/model/service.svelte";
import { parseBIMI } from "$lib/services/svcs.BIMI/model";
import { parseDKIM } from "$lib/services/svcs.DKIMRecord/model.svelte";
import { parseDMARC } from "$lib/services/svcs.DMARC/model";
import { parseMTASTS } from "$lib/services/svcs.MTA_STS/model";
import { countLocalLookups, parseSPF, parseTerm } from "$lib/services/svcs.SPF/model";

/** A column of a dashboard table: its i18n label and how to read its value. */
export interface DashboardColumn {
    key: string;
    label: string;
    value: (svc: ServiceWithValue) => string | undefined;
}

/** A table of a theme: the service types it gathers and how to show them. */
export interface DashboardSection {
    id: string;
    /** Service types listed; the first one names the section. */
    types: string[];
    columns: DashboardColumn[];
    /** List the published domains lacking the service, as "missing" rows. */
    showMissing: boolean;
}

export interface DashboardTheme {
    id: string;
    icon: string;
    sections: DashboardSection[];
}

function txt(svc: ServiceWithValue): string {
    return (svc.Service?.txt as dnsTypeTXT | undefined)?.Txt ?? "";
}

function list(values: (string | undefined)[]): string | undefined {
    const kept = values.filter((v): v is string => !!v);
    return kept.length ? kept.join(", ") : undefined;
}

function asArray<T>(v: T | T[] | undefined): T[] {
    if (!v) return [];
    return Array.isArray(v) ? v : [v];
}

/** The "all" policy of an SPF record, or its redirect when it has none. */
export function spfAll(svc: ServiceWithValue): string | undefined {
    const terms = parseSPF(txt(svc)).f.map(parseTerm);
    const all = terms.find((term) => term.isAll);
    if (all) return (all.qualifier ?? "+") + "all";
    const redirect = terms.find((term) => term.isModifier && term.name === "redirect");
    return redirect ? `redirect=${redirect.value}` : undefined;
}

/** The CAA authorities of a tag: "none" when issuance is denied, "any" when unrestricted. */
export function caaIssuers(svc: ServiceWithValue, tag: string): string {
    const values = asArray(svc.Service?.caa as dnsTypeCAA | dnsTypeCAA[] | undefined)
        .filter((r) => r.Tag === tag)
        .map((r) => r.Value.trim());
    if (!values.length) return "any";
    const issuers = values.filter((v) => v !== ";").map((v) => v.split(";")[0].trim());
    return issuers.length ? issuers.join(", ") : "none";
}

const dmarcColumns: DashboardColumn[] = [
    { key: "p", label: "dashboard.columns.policy", value: (s) => parseDMARC(txt(s)).p },
    { key: "sp", label: "dashboard.columns.subdomain-policy", value: (s) => parseDMARC(txt(s)).sp },
    {
        key: "pct",
        label: "dashboard.columns.percentage",
        value: (s) => String(parseDMARC(txt(s)).pct ?? 100),
    },
    { key: "rua", label: "dashboard.columns.reports", value: (s) => list(parseDMARC(txt(s)).rua) },
];

const spfColumns: DashboardColumn[] = [
    { key: "all", label: "dashboard.columns.default-policy", value: spfAll },
    {
        key: "include",
        label: "dashboard.columns.includes",
        value: (s) =>
            list(
                parseSPF(txt(s))
                    .f.map(parseTerm)
                    .filter((term) => term.name === "include")
                    .map((term) => term.value),
            ),
    },
    {
        key: "lookups",
        label: "dashboard.columns.lookups",
        value: (s) => String(countLocalLookups(parseSPF(txt(s))).count),
    },
];

const mxColumns: DashboardColumn[] = [
    {
        key: "mx",
        label: "dashboard.columns.servers",
        value: (s) =>
            list(
                asArray(s.Service?.mx as dnsTypeMX | dnsTypeMX[] | undefined)
                    .sort((a, b) => a.Preference - b.Preference)
                    .map((mx) => `${mx.Preference} ${mx.Mx}`),
            ),
    },
];

const dkimColumns: DashboardColumn[] = [
    {
        key: "k",
        label: "dashboard.columns.key-type",
        value: (s) =>
            s._svctype === "svcs.DKIMRecord" ? (parseDKIM(txt(s)).k ?? "rsa") : undefined,
    },
    {
        key: "target",
        label: "dashboard.columns.delegated-to",
        value: (s) => (s.Service?.cname as dnsTypeCNAME | undefined)?.Target,
    },
    {
        key: "testing",
        label: "dashboard.columns.testing",
        value: (s) =>
            s._svctype === "svcs.DKIMRecord" && parseDKIM(txt(s)).t?.includes("y")
                ? "y"
                : undefined,
    },
];

const mtastsColumns: DashboardColumn[] = [
    {
        key: "mode",
        label: "dashboard.columns.mode",
        value: (s) => s.Service?.mode as string | undefined,
    },
    { key: "id", label: "dashboard.columns.policy-id", value: (s) => parseMTASTS(txt(s)).id },
];

const tlsrptColumns: DashboardColumn[] = [
    {
        key: "rua",
        label: "dashboard.columns.reports",
        value: (s) => {
            const m = /(?:^|;)\s*rua=([^;]*)/.exec(txt(s));
            return m ? list(m[1].split(",").map((v) => v.trim())) : undefined;
        },
    },
];

const bimiColumns: DashboardColumn[] = [
    { key: "l", label: "dashboard.columns.logo", value: (s) => parseBIMI(txt(s)).l },
    { key: "a", label: "dashboard.columns.certificate", value: (s) => parseBIMI(txt(s)).a },
];

const caaColumns: DashboardColumn[] = [
    { key: "issue", label: "dashboard.columns.issue", value: (s) => caaIssuers(s, "issue") },
    {
        key: "issuewild",
        label: "dashboard.columns.issuewild",
        value: (s) => caaIssuers(s, "issuewild"),
    },
    {
        key: "iodef",
        label: "dashboard.columns.iodef",
        value: (s) =>
            list(
                asArray(s.Service?.caa as dnsTypeCAA | dnsTypeCAA[] | undefined)
                    .filter((r) => r.Tag === "iodef")
                    .map((r) => r.Value),
            ),
    },
];

const tlsaColumns: DashboardColumn[] = [
    {
        key: "tlsa",
        label: "dashboard.columns.parameters",
        value: (s) =>
            list(
                asArray(s.Service?.tlsa as dnsTypeTLSA | dnsTypeTLSA[] | undefined).map(
                    (r) => `${r.Usage} ${r.Selector} ${r.MatchingType}`,
                ),
            ),
    },
];

const sshfpColumns: DashboardColumn[] = [
    {
        key: "sshfp",
        label: "dashboard.columns.fingerprints",
        value: (s) =>
            list(
                asArray(s.Service?.SSHFP as dnsTypeSSHFP | dnsTypeSSHFP[] | undefined).map(
                    (r) => `${r.Algorithm} ${r.Type}`,
                ),
            ),
    },
];

export const dashboardThemes: DashboardTheme[] = [
    {
        id: "email",
        icon: "envelope-at",
        sections: [
            { id: "mx", types: ["svcs.MXs"], columns: mxColumns, showMissing: true },
            { id: "spf", types: ["svcs.SPF"], columns: spfColumns, showMissing: true },
            { id: "dmarc", types: ["svcs.DMARC"], columns: dmarcColumns, showMissing: true },
            {
                id: "dkim",
                types: ["svcs.DKIMRecord", "svcs.DKIMRedirection"],
                columns: dkimColumns,
                showMissing: false,
            },
            {
                id: "mta-sts",
                types: ["svcs.MTA_STS", "abstract.MTASTS"],
                columns: mtastsColumns,
                showMissing: true,
            },
            { id: "tls-rpt", types: ["svcs.TLS_RPT"], columns: tlsrptColumns, showMissing: true },
            {
                id: "bimi",
                types: ["svcs.BIMI", "abstract.BIMI"],
                columns: bimiColumns,
                showMissing: false,
            },
        ],
    },
    {
        id: "security",
        icon: "shield-lock",
        sections: [
            { id: "caa", types: ["svcs.CAAPolicy"], columns: caaColumns, showMissing: true },
            { id: "tlsa", types: ["svcs.TLSAs"], columns: tlsaColumns, showMissing: false },
            { id: "sshfp", types: ["svcs.SSHFPs"], columns: sshfpColumns, showMissing: false },
        ],
    },
];

/** Every service type listed by a theme. */
export function dashboardTypes(): string[] {
    return dashboardThemes.flatMap((theme) => theme.sections.flatMap((section) => section.types));
}
