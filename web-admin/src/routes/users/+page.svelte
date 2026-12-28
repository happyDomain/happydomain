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

    import { getUsers, deleteUsersByUid } from "$lib/api-admin";
    import { toasts } from "$lib/stores/toasts";

    let usersQ = $state(getUsers());

    let searchQuery = $state("");

    async function handleDeleteUser(userId: string, userEmail: string) {
        if (confirm($t("interface.are-you-sure-you-want-to-delete-user-arg0", { arg0: userEmail }))) {
            try {
                const { error: err } = await deleteUsersByUid({ path: { uid: userId } });
                if (err) throw new Error((err as any)?.errmsg || String(err));
                // Refresh the users list
                usersQ = getUsers();
                toasts.addToast({
                    message: $t("interface.user-arg0-has-been-deleted-successfully", { arg0: userEmail }),
                    type: "success",
                    timeout: 5000,
                });
            } catch (error) {
                toasts.addErrorToast({
                    message: $t("interface.failed-to-delete-user") + error,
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
                <Icon name="people-fill"></Icon>
                {$t("interface.user-management")}
            </h1>
            <p class="d-flex gap-3 align-items-center text-muted">
                <span class="lead"> {$t("interface.manage-all-user-accounts")} </span>
                {#await usersQ then usersR}
                    <span>{$t("interface.total-2")} {usersR.data?.length ?? 0} {$t("interface.users-2")}</span>
                {/await}
            </p>
        </Col>
        <Col md={4} class="d-flex gap-2 justify-content-end align-items-start">
            <Button color="secondary" outline href="/users/counts">
                <Icon name="bar-chart-fill"></Icon>
                {$t("interface.counts")}
            </Button>
            <Button color="primary" href="/users/new">
                <Icon name="plus-circle"></Icon>
                {$t("interface.create-user")}
            </Button>
        </Col>
    </Row>

    <Row class="mb-4">
        <Col md={8} lg={6}>
            <InputGroup>
                <InputGroupText>
                    <Icon name="search"></Icon>
                </InputGroupText>
                <Input type="text" placeholder={$t("interface.search-users")} bind:value={searchQuery} />
            </InputGroup>
        </Col>
    </Row>

    {#await usersQ}
        {$t("interface.please-wait")}
    {:then usersR}
        {@const users = usersR.data || []}
        {@const filteredUsers = users.filter((i) => {
            const query = searchQuery.toLowerCase();
            return (
                (i.id && i.id.toLowerCase().indexOf(query) > -1) ||
                (i.email && i.email.toLowerCase().indexOf(query) > -1)
            );
        })}
        <div class="table-responsive">
            <Table hover striped>
                <thead>
                    <tr>
                        <th>ID</th>
                        <th>{$t("interface.email")}</th>
                        <th>{$t("interface.created")}</th>
                        <th>{$t("interface.last-seen-2")}</th>
                        <th>{$t("interface.actions")}</th>
                    </tr>
                </thead>
                <tbody>
                    {#each filteredUsers as user}
                        <tr>
                            <td>{user.id}</td>
                            <td>{user.email}</td>
                            <td>{user.created_at?.replace(/\.[0-9]+/, "") || ""}</td>
                            <td>{user.last_seen?.replace(/\.[0-9]+/, "") || ""}</td>
                            <td class="d-flex flex-nowrap gap-1">
                                <Button color="primary" outline size="sm" href="/users/{user.id}">
                                    <Icon name="pencil"></Icon>
                                </Button>
                                <Button
                                    color="primary"
                                    outline
                                    size="sm"
                                    onclick={() => handleDeleteUser(user.id!, user.email!)}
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
