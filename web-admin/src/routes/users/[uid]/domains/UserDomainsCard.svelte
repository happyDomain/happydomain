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
    import {
        Alert,
        Badge,
        Card,
        CardBody,
        CardHeader,
        Icon,
        ListGroup,
        ListGroupItem,
        Spinner,
    } from "@sveltestrap/sveltestrap";

    import type { HappydnsDomain, HappydnsErrorResponse } from '$lib/api-admin';

    interface UserDomainsCardProps {
        domainsQ: Promise<(
            | { data: HappydnsDomain[]; error: undefined }
            | { data: undefined; error: HappydnsErrorResponse }
        ) & { request: Request; response: Response }>;
        userId: string;
    }

    let { domainsQ, userId }: UserDomainsCardProps = $props();
</script>

{#await domainsQ}
    <Card>
        <CardBody>
            <div class="text-center">
                <Spinner color="primary" size="sm" />
                <span class="ms-2">{$t("interface.loading-domains")}</span>
            </div>
        </CardBody>
    </Card>
{:then domainsR}
    {@const userDomains = domainsR.data || []}
    <Card>
        <CardHeader>
            <div class="d-flex justify-content-between align-items-center">
                <h5 class="mb-0">
                    <Icon name="globe"></Icon>
                    {$t("interface.user-domains")}
                </h5>
                <Badge color="secondary">{userDomains.length} {$t("interface.domains-2")}</Badge>
            </div>
        </CardHeader>
        {#if userDomains.length === 0}
            <CardBody>
                <p class="text-muted mb-0">{$t("interface.this-user-has-no-domains")}</p>
            </CardBody>
        {:else}
            <ListGroup flush>
                {#each userDomains as domain}
                    <ListGroupItem href="/users/{userId}/domains/{domain.id}" action>
                        <strong>{domain.domain}</strong>
                        {#if domain.group}
                            <Badge color="info" class="ms-2">{domain.group}</Badge>
                        {/if}
                        <div class="small text-muted">
                            <code>{domain.id}</code>
                        </div>
                    </ListGroupItem>
                {/each}
            </ListGroup>
        {/if}
    </Card>
{:catch}
    <Card>
        <CardBody>
            <Alert color="warning" class="mb-0">
                {$t("interface.unable-to-load-domains")}
            </Alert>
        </CardBody>
    </Card>
{/await}
