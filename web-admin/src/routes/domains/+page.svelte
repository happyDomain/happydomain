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
        Button,
        Col,
        Container,
        Icon,
        Input,
        InputGroup,
        InputGroupText,
        Table,
        Row,
    } from "@sveltestrap/sveltestrap";

    import { getDomains, deleteDomainsByDomain } from "$lib/api-admin";
    import { toasts } from "$lib/stores/toasts";

    let domainsQ = $state(getDomains());

    let searchQuery = $state("");

    async function handleDeleteDomain(domainId: string, domainName: string) {
        if (confirm($t("interface.are-you-sure-you-want-to-delete-domain-arg0", { arg0: domainName }))) {
            try {
                const { error: err } = await deleteDomainsByDomain({ path: { domain: domainId } });
                if (err) throw new Error((err as any)?.errmsg || String(err));
                // Refresh the domains list
                domainsQ = getDomains();
                toasts.addToast({
                    message: $t("interface.domain-arg0-has-been-deleted-successfully", { arg0: domainName }),
                    type: "success",
                    timeout: 5000,
                });
            } catch (error) {
                toasts.addErrorToast({
                    message: $t("interface.failed-to-delete-domain") + error,
                    timeout: 10000,
                });
            }
        }
    }
</script>

<Container class="flex-fill my-5">
    <Row class="mb-4">
        <Col md={8}>
            <h1 class="display-5">
                <Icon name="globe"></Icon>
                {$t("interface.domain-management")}
            </h1>
            <p class="d-flex gap-3 align-items-center text-muted">
                <span class="lead"> {$t("interface.manage-all-domains")} </span>
                {#await domainsQ then domainsR}
                    <span>{$t("interface.total-2")} {domainsR.data?.length ?? 0} {$t("interface.domains-2")}</span>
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
                <Input type="text" placeholder={$t("interface.search-domains")} bind:value={searchQuery} />
            </InputGroup>
        </Col>
    </Row>

    {#await domainsQ}
        {$t("interface.please-wait")}
    {:then domainsR}
        {@const domains = domainsR.data ?? []}
        <div class="table-responsive">
            <Table hover striped>
                <thead>
                    <tr>
                        <th>ID</th>
                        <th>{$t("interface.domain-name")}</th>
                        <th>{$t("interface.group")}</th>
                        <th>{$t("interface.owner-id")}</th>
                        <th>{$t("interface.provider-id")}</th>
                        <th>{$t("interface.actions")}</th>
                    </tr>
                </thead>
                <tbody>
                    {#each domains.filter((d) => (d.id && d.id
                                    .toLowerCase()
                                    .indexOf(searchQuery.toLowerCase()) > -1) || (d.domain && d.domain
                                    .toLowerCase()
                                    .indexOf(searchQuery.toLowerCase()) > -1) || (d.group && d.group
                                    .toLowerCase()
                                    .indexOf(searchQuery.toLowerCase()) > -1)) as domain}
                        <tr>
                            <td>{domain.id}</td>
                            <td>{domain.domain}</td>
                            <td>{domain.group || "-"}</td>
                            <td>{domain.id_owner || "-"}</td>
                            <td>{domain.id_provider || "-"}</td>
                            <td class="d-flex flex-nowrap gap-1">
                                <Button
                                    color="primary"
                                    outline
                                    size="sm"
                                    href="/users/{domain.id_owner}/domains/{domain.id}"
                                >
                                    <Icon name="pencil"></Icon>
                                </Button>
                                <Button
                                    color="primary"
                                    outline
                                    size="sm"
                                    onclick={() =>
                                        handleDeleteDomain(domain.id || "", domain.domain || "")}
                                >
                                    <Icon name="trash"></Icon>
                                </Button>
                            </td>
                        </tr>
                    {/each}
                </tbody>
            </Table>
        </div>
    {/await}
</Container>
