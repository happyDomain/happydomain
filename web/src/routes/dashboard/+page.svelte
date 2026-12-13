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

    import {
        Badge,
        Card,
        CardHeader,
        Col,
        Container,
        ListGroup,
        ListGroupItem,
        Row,
    } from "@sveltestrap/sveltestrap";

    import DashboardData from "$lib/components/dashboard/DashboardData.svelte";
    import PageTitle from "$lib/components/PageTitle.svelte";
    import { sectionSummary } from "$lib/dashboard/rows";
    import { dashboardThemes } from "$lib/dashboard/themes";
    import { serviceName } from "$lib/services/infos";
    import { servicesSpecs } from "$lib/stores/services";
    import { t } from "$lib/translations";
</script>

<svelte:head>
    <title>{$t("dashboard.title")} - HappyDomain</title>
</svelte:head>

<Container class="flex-fill my-5">
    <PageTitle title={$t("dashboard.title")} subtitle={$t("dashboard.description")} />

    <DashboardData>
        {#snippet children(domains)}
            <Row class="g-4" cols={{ xs: 1, lg: 2 }}>
                {#each dashboardThemes as theme (theme.id)}
                    <Col>
                        <Card class="h-100">
                            <CardHeader class="d-flex align-items-center gap-2">
                                <i class="bi bi-{theme.icon} text-primary"></i>
                                <a
                                    href={resolve("/dashboard/[theme]", { theme: theme.id })}
                                    class="stretched-link fw-semibold text-decoration-none"
                                >
                                    {$t(`dashboard.themes.${theme.id}.title`)}
                                </a>
                            </CardHeader>
                            <ListGroup flush>
                                {#each theme.sections as section (section.id)}
                                    {@const summary = sectionSummary(domains, section)}
                                    <ListGroupItem
                                        class="d-flex justify-content-between align-items-center gap-2"
                                    >
                                        <span>
                                            {$serviceName(
                                                $servicesSpecs[section.types[0]],
                                                section.types[0],
                                            )}
                                        </span>
                                        <span class="text-nowrap">
                                            {#if summary.issues}
                                                <Badge color="warning" class="me-1">
                                                    {$t("dashboard.issues", {
                                                        count: summary.issues,
                                                    })}
                                                </Badge>
                                            {/if}
                                            <span class="small text-body-secondary">
                                                {$t("dashboard.coverage", {
                                                    covered: summary.covered,
                                                    total: summary.published,
                                                })}
                                            </span>
                                        </span>
                                    </ListGroupItem>
                                {/each}
                            </ListGroup>
                        </Card>
                    </Col>
                {/each}
            </Row>
        {/snippet}
    </DashboardData>
</Container>
