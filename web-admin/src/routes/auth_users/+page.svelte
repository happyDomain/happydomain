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

    import { getAuth, deleteAuthByUid, postAuthInvite } from "$lib/api-admin";
    import { toasts } from "$lib/stores/toasts";

    let authUsersQ = $state(getAuth());

    let searchQuery = $state("");

    async function sendInvitation() {
        const email = prompt($t("interface.enter-the-email-address-to-invite"));
        if (!email) {
            return;
        }

        try {
            const { error: err } = await postAuthInvite({
                body: {
                    email: email,
                },
            });
            if (err) throw new Error((err as any)?.errmsg || String(err));
            // Refresh the auth users list
            authUsersQ = getAuth();
            toasts.addToast({
                message: $t("interface.invitation-sent-to-arg0-successfully", { arg0: email }),
                type: "success",
                timeout: 5000,
            });
        } catch (error) {
            toasts.addErrorToast({
                message: $t("interface.failed-to-send-invitation") + error,
                timeout: 10000,
            });
        }
    }
</script>

<Container class="flex-fill my-5">
    <Row class="mb-4">
        <Col md={8}>
            <h1 class="display-5">
                <Icon name="shield-lock-fill"></Icon>
                {$t("interface.auth-user-management")}
            </h1>
            <p class="d-flex gap-3 align-items-center text-muted">
                <span class="lead"> {$t("interface.manage-all-authentication-accounts")} </span>
                {#await authUsersQ then authUsersR}
                    <span>{$t("interface.total-2")} {authUsersR.data?.length ?? 0} {$t("interface.auth-users")}</span>
                {/await}
            </p>
        </Col>
        <Col md={4} class="text-end d-flex gap-2 justify-content-md-end align-items-start">
            <Button color="primary" outline onclick={sendInvitation}>
                <Icon name="envelope-plus"></Icon>
                {$t("interface.send-invitation")}
            </Button>
            <Button color="primary" href="/auth_users/new">
                <Icon name="plus-circle"></Icon>
                {$t("interface.create-auth-user")}
            </Button>
        </Col>
    </Row>

    <Row class="mb-4">
        <Col md={8} lg={6}>
            <InputGroup>
                <InputGroupText>
                    <Icon name="search"></Icon>
                </InputGroupText>
                <Input type="text" placeholder={$t("interface.search-auth-users")} bind:value={searchQuery} />
            </InputGroup>
        </Col>
    </Row>

    {#await authUsersQ}
        {$t("interface.please-wait")}
    {:then authUsersR}
        {@const authUsers = authUsersR.data}
        <div class="table-responsive">
            <Table hover striped>
                <thead>
                    <tr>
                        <th>ID</th>
                        <th>{$t("interface.email")}</th>
                        <th>{$t("interface.created")}</th>
                        <th>{$t("interface.last-login")}</th>
                        <th>{$t("interface.actions")}</th>
                    </tr>
                </thead>
                <tbody>
                    {#each (authUsers ?? []).filter((i) => (i.id?.toLowerCase() ?? "").indexOf(searchQuery.toLowerCase()) > -1 || (i.email?.toLowerCase() ?? "").indexOf(searchQuery.toLowerCase()) > -1) as authUser}
                        <tr>
                            <td>{authUser.id}</td>
                            <td>{authUser.email}</td>
                            <td>{authUser.createdAt?.replace(/\.[0-9]+/, "") ?? ""}</td>
                            <td>{authUser.lastLoggedIn?.replace(/\.[0-9]+/, "")}</td>
                            <td class="d-flex flex-nowrap gap-1">
                                <Button
                                    color="primary"
                                    outline
                                    size="sm"
                                    href="/auth_users/{authUser.id}"
                                >
                                    <Icon name="pencil"></Icon>
                                </Button>
                                <Button
                                    color="primary"
                                    outline
                                    size="sm"
                                    onclick={async () => {
                                        if (
                                            confirm(
                                                $t("interface.are-you-sure-you-want-to-delete-auth-user-arg0", { arg0: authUser.email }),
                                            )
                                        ) {
                                            try {
                                                const { error: err } = await deleteAuthByUid({
                                                    path: { uid: authUser.id ?? "" },
                                                });
                                                if (err)
                                                    throw new Error(
                                                        (err as any)?.errmsg || String(err),
                                                    );
                                                // Refresh the auth users list
                                                authUsersQ = getAuth();
                                                toasts.addToast({
                                                    message: $t("interface.auth-user-arg0-has-been-deleted-successfully", { arg0: authUser.email }),
                                                    type: "success",
                                                    timeout: 5000,
                                                });
                                            } catch (error) {
                                                toasts.addErrorToast({
                                                    message: $t("interface.failed-to-delete-auth-user") + error,
                                                    timeout: 10000,
                                                });
                                            }
                                        }
                                    }}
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
