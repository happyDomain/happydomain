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
    import { resolve } from "$app/paths";

    import { Container, Input } from "@sveltestrap/sveltestrap";

    import DashboardData from "$lib/components/dashboard/DashboardData.svelte";
    import ServiceTable from "$lib/components/dashboard/ServiceTable.svelte";
    import DashboardSection from "$lib/components/DashboardSection.svelte";
    import PageTitle from "$lib/components/PageTitle.svelte";
    import { sectionRows } from "$lib/dashboard/rows";
    import type { DashboardTheme } from "$lib/dashboard/themes";
    import { serviceName } from "$lib/services/infos";
    import { servicesSpecs } from "$lib/stores/services";
    import { t } from "$lib/translations";

    interface Props {
        data: { theme: DashboardTheme };
    }

    let { data }: Props = $props();
    let theme = $derived(data.theme);

    let filter = $state("");
    let needle = $derived(filter.trim().toLowerCase());
</script>

<svelte:head>
    <title>{$t(`dashboard.themes.${theme.id}.title`)} - HappyDomain</title>
</svelte:head>

<Container class="flex-fill my-5">
    <p class="mb-2">
        <a href={resolve("/dashboard")} class="small text-decoration-none">
            <i class="bi bi-chevron-left"></i>
            {$t("dashboard.title")}
        </a>
    </p>
    <PageTitle
        title={$t(`dashboard.themes.${theme.id}.title`)}
        subtitle={$t("dashboard.description")}
    />

    <Input
        type="search"
        bind:value={filter}
        placeholder={$t("dashboard.filter")}
        aria-label={$t("dashboard.filter")}
        class="mb-4"
        style="max-width: 24rem"
    />

    <DashboardData>
        {#snippet children(domains)}
            {@const unpublished = domains.filter((d) => !d.published_zone_id).length}
            {#if unpublished}
                <p class="small text-body-secondary">
                    <i class="bi bi-info-circle me-1"></i>
                    {$t("dashboard.never-published", { count: unpublished })}
                </p>
            {/if}
            {#each theme.sections as section, i (section.id)}
                {@const rows = sectionRows(domains, section).filter(
                    (r) => !needle || r.fqdn.toLowerCase().includes(needle),
                )}
                <DashboardSection
                    class={i ? "mt-5" : ""}
                    title={$serviceName($servicesSpecs[section.types[0]], section.types[0])}
                >
                    {#if rows.length}
                        <ServiceTable {section} {rows} />
                    {:else}
                        <p class="text-body-secondary fst-italic">{$t("dashboard.empty")}</p>
                    {/if}
                </DashboardSection>
            {/each}
        {/snippet}
    </DashboardData>
</Container>
