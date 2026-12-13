<!--
     This file is part of the happyDomain (R) project.
     Copyright (c) 2022-2026 happyDomain
     Authors: Pierre-Olivier Mercier, et al.

     This program is offered under a commercial and under the AGPL license.
     For commercial licensing, contact us at <contact@happydomain.org>.

     For AGPL licensing:
     This program is free software: you can redistribute it and/or modify
     it under the terms of the GNU Affero General Public License as published by
     the Free Software Foundation, either version 3 of the License, or
     (at your option) any later version.

     This program is distributed in the hope that it will be useful,
     but WITHOUT ANY WARRANTY; without even the implied warranty of
     MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
     GNU Affero General Public License for more details.

     You should have received a copy of the GNU Affero General Public License
     along with this program.  If not, see <https://www.gnu.org/licenses/>.
-->

<script lang="ts">
    import { Badge, Table } from "@sveltestrap/sveltestrap";

    import ChecksSummaryBadge from "$lib/components/checkers/ChecksSummaryBadge.svelte";
    import type { DashboardRow } from "$lib/dashboard/rows";
    import type { DashboardSection } from "$lib/dashboard/themes";
    import { domainLink } from "$lib/stores/domains";
    import { t } from "$lib/translations";
    import { domainLinks, serviceCheckerLinks } from "$links";

    interface Props {
        section: DashboardSection;
        rows: DashboardRow[];
    }

    let { section, rows }: Props = $props();

    const dn = (row: DashboardRow) => encodeURIComponent(domainLink(row.domain.domain_id));
    const sub = (row: DashboardRow) =>
        encodeURIComponent(row.subdomain === "" ? "@" : row.subdomain);

    function rowHref(row: DashboardRow) {
        if (!row.service?._id) return domainLinks().overview(dn(row));
        return domainLinks().service(dn(row), sub(row), encodeURIComponent(row.service._id));
    }

    function checksHref(row: DashboardRow) {
        return serviceCheckerLinks(dn(row), sub(row), encodeURIComponent(row.service?._id ?? ""))
            .list;
    }
</script>

<Table hover responsive size="sm" class="align-middle">
    <thead>
        <tr>
            <th>{$t("dashboard.columns.name")}</th>
            {#each section.columns as column (column.key)}
                <th>{$t(column.label)}</th>
            {/each}
            <th>{$t("dashboard.columns.checks")}</th>
        </tr>
    </thead>
    <tbody>
        {#each rows as row, i (row.service?._id ?? `${row.fqdn}-${i}`)}
            <tr class:text-body-secondary={!row.service}>
                <td>
                    <a href={rowHref(row)} class="font-monospace text-break">{row.fqdn}</a>
                    {#if row.domain.has_unpublished_changes}
                        <Badge
                            color="warning"
                            class="ms-1"
                            title={$t("dashboard.unpublished-changes-help")}
                        >
                            {$t("dashboard.unpublished-changes")}
                        </Badge>
                    {/if}
                </td>
                {#if row.service}
                    {#each section.columns as column (column.key)}
                        <td class="font-monospace small text-break">
                            {column.value(row.service) ?? ""}
                        </td>
                    {/each}
                    <td>
                        {#if row.status !== undefined}
                            <ChecksSummaryBadge status={row.status} href={checksHref(row)} />
                        {:else}
                            <span class="small text-body-secondary">
                                {$t("checkers.status.not-run")}
                            </span>
                        {/if}
                    </td>
                {:else}
                    <td colspan={section.columns.length + 1} class="fst-italic">
                        {$t("dashboard.missing")}
                    </td>
                {/if}
            </tr>
        {/each}
    </tbody>
</Table>
