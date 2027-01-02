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
    import { t } from "$lib/translations";
    import { resolve } from "$app/paths";
    import {
        Card,
        Col,
        Container,
        Icon,
        Input,
        InputGroup,
        InputGroupText,
        Table,
        Row,
        Badge,
    } from "@sveltestrap/sveltestrap";

    import { getCheckers } from "$lib/api-base";
    import { availabilityBadges } from "$lib/utils";

    let checkersQ = $state(getCheckers());

    let searchQuery = $state("");
</script>

<Container class="flex-fill my-5">
    <Row class="mb-4">
        <Col md={8}>
            <h1 class="display-5">
                <Icon name="puzzle-fill"></Icon>
                {$t("interface.checkers")}
            </h1>
            <p class="d-flex gap-3 align-items-center text-muted">
                <span class="lead"> {$t("interface.manage-all-checkers")} </span>
                {#await checkersQ then checkersR}
                    <span>{$t("interface.total-2")} {Object.keys(checkersR.data ?? {}).length} {$t("interface.checkers-2")}</span>
                {/await}
            </p>
        </Col>
    </Row>

    <Row class="mb-4">
        <Col md={8} lg={6}>
            <InputGroup>
                <InputGroupText>
                    <Icon name="search"></Icon>
                </InputGroupText>
                <Input type="text" placeholder={$t("interface.search-checker")} bind:value={searchQuery} />
            </InputGroup>
        </Col>
    </Row>

    {#await checkersQ}
        {$t("interface.please-wait")}
    {:then checkersR}
        {@const checkers = checkersR.data}
        <div class="table-responsive">
            <Table hover striped>
                <thead>
                    <tr>
                        <th>{$t("interface.plugin-name")}</th>
                        <th>{$t("interface.availability")}</th>
                        <th>{$t("interface.actions")}</th>
                    </tr>
                </thead>
                <tbody>
                    {#if !checkers || Object.keys(checkers).length == 0}
                        <tr>
                            <td colspan="3" class="text-center text-muted py-2">
                                {$t("interface.no-checkers-available")}
                            </td>
                        </tr>
                    {:else}
                        {#each Object.entries(checkers ?? {}).filter(([name, _info]) => name
                                    .toLowerCase()
                                    .indexOf(searchQuery.toLowerCase()) > -1) as [checkerId, checkerInfo]}
                            <tr>
                                <td><strong>{checkerInfo.name || checkerId}</strong></td>
                                <td>
                                    {#if availabilityBadges(checkerInfo.availability).length > 0}
                                        {#each availabilityBadges(checkerInfo.availability) as badge}
                                            <Badge color={badge.color} class="me-1"
                                                >{badge.label}</Badge
                                            >
                                        {/each}
                                    {:else}
                                        <Badge color="secondary">{$t("interface.general")}</Badge>
                                    {/if}
                                </td>
                                <td>
                                    <a
                                        href={resolve("/checkers/[checkerId]", { checkerId })}
                                        class="btn btn-sm btn-primary"
                                    >
                                        <Icon name="gear-fill"></Icon>
                                        {$t("interface.manage")}
                                    </a>
                                </td>
                            </tr>
                        {/each}
                    {/if}
                </tbody>
            </Table>
        </div>
    {:catch error}
        <Card body color="danger">
            <p class="mb-0">
                <Icon name="exclamation-triangle-fill"></Icon>
                {$t("interface.error-loading-checkers")} {error.message}
            </p>
        </Card>
    {/await}
</Container>
