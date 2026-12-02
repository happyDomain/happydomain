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
    import { page } from "$app/state";
    import { Card, CardBody, Col, Container, Icon, Row } from "@sveltestrap/sveltestrap";

    import type { HappydnsSharedCheck } from "$lib/api-base/types.gen";
    import type { CheckerScope } from "$lib/api/checkers";
    import ExecutionDetailPage from "$lib/components/checkers/ExecutionDetailPage.svelte";
    import ExecutionSidebarContent from "$lib/components/checkers/ExecutionSidebarContent.svelte";
    import { servicesSpecs } from "$lib/stores/services";
    import { t } from "$lib/translations";
    import { formatCheckDate } from "$lib/utils";

    interface Props {
        data: { shared: HappydnsSharedCheck };
    }

    let { data }: Props = $props();

    let shareId = $derived(page.params.shareId!);

    let shared = $derived(data.shared);
    let scope: CheckerScope = $derived({ shareId });
    let checkerId = $derived(shared.checker.id ?? shared.execution.checkerId);
    let execId = $derived(shared.execution.id);

    let serviceName = $derived(
        shared.serviceType
            ? ($servicesSpecs[shared.serviceType]?.name ?? shared.serviceType)
            : undefined,
    );
    let subdomainName = $derived(
        shared.subdomain && shared.subdomain !== "@" ? shared.subdomain : undefined,
    );
</script>

<svelte:head>
    <meta name="robots" content="noindex, nofollow" />
</svelte:head>

<Container fluid class="d-flex flex-column flex-fill">
    <Row class="flex-fill">
        <Col
            sm={4}
            md={3}
            class="py-2 sticky-top d-flex flex-column"
            style="background-color: var(--bs-secondary-bg); z-index: 0; max-height: 100vh; overflow-y: auto;"
        >
            <Card class="mt-3">
                <CardBody class="p-2">
                    <div class="text-muted small text-uppercase fw-semibold mb-1">
                        <Icon name="share"></Icon>
                        {$t("checkers.shared.banner")}
                    </div>
                    {#if shared.domainName}
                        <div class="fw-bold font-monospace text-break">
                            {#if subdomainName}{subdomainName}.{/if}{shared.domainName}
                        </div>
                    {/if}
                    {#if serviceName}
                        <div class="text-muted">{serviceName}</div>
                    {/if}
                    <div class="text-muted small mt-1">
                        {$t("checkers.shared.expires", {
                            date: formatCheckDate(shared.expiresAt),
                        })}
                    </div>
                </CardBody>
            </Card>
            <ExecutionSidebarContent {checkerId} {execId} {scope} readonly />
        </Col>

        <div class="col-sm-8 col-md-9 d-flex p-0">
            {#key shareId}
                <ExecutionDetailPage {scope} {checkerId} {execId} {shared} />
            {/key}
        </div>
    </Row>
</Container>
