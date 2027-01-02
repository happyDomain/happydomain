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
    import { goto } from '$app/navigation';
    import {
        Alert,
        Button,
        Card,
        CardBody,
        CardHeader,
        Form,
        FormGroup,
        Icon,
        Input,
        InputGroup,
        Label,
        Spinner,
    } from "@sveltestrap/sveltestrap";

    import { putUsersByUidDomainsByDomain } from '$lib/api-admin';
    import { toasts } from '$lib/stores/toasts';

    interface Props {
        domainData: any;
        uid: string;
        domainId: string;
    }

    let { domainData, uid, domainId }: Props = $props();

    let domainName = $state('');
    let group = $state('');
    let id_owner = $state('');
    let id_provider = $state('');
    let loading = $state(false);
    let errorMessage = $state('');

    // Update local state when domainData changes
    $effect(() => {
        if (domainData) {
            domainName = domainData.domain || '';
            group = domainData.group || '';
            id_owner = domainData.id_owner || '';
            id_provider = domainData.id_provider || '';
        }
    });

    async function handleSubmit(e: Event) {
        e.preventDefault();

        loading = true;
        errorMessage = '';

        try {
            const { error: err } = await putUsersByUidDomainsByDomain({
                path: { uid, domain: domainId },
                body: {
                    domain: domainName,
                    group: group || undefined,
                    id_owner: id_owner,
                    id_provider: id_provider,
                }
            });
            if (err) throw new Error((err as any)?.errmsg || String(err));

            toasts.addToast({
                message: $t("interface.domain-arg0-has-been-updated-successfully", { arg0: domainName }),
                type: 'success',
                timeout: 5000,
            });

            goto(resolve("/domains"));
        } catch (error) {
            errorMessage = $t("interface.failed-to-update-domain") + error;
            toasts.addErrorToast({
                message: errorMessage,
                timeout: 10000,
            });
        } finally {
            loading = false;
        }
    }

    function handleCancel() {
        goto(resolve("/domains"));
    }
</script>

<Card class="mb-4">
    <CardHeader>
        <h5 class="mb-0">{$t("interface.domain-information")}</h5>
    </CardHeader>
    <CardBody>
        {#if errorMessage}
            <Alert color="danger" dismissible fade>
                {errorMessage}
            </Alert>
        {/if}

        <Form on:submit={handleSubmit}>
            <FormGroup>
                <Label for="domainId">{$t("interface.domain-id")}</Label>
                <Input
                    type="text"
                    id="domainId"
                    value={domainData?.id || ''}
                    disabled
                    readonly
                />
            </FormGroup>

            <FormGroup>
                <Label for="domainName">{$t("interface.domain-name-fqdn")}</Label>
                <Input
                    type="text"
                    id="domainName"
                    bind:value={domainName}
                    required
                    placeholder="example.com"
                />
                <small class="form-text text-muted">
                    {$t("interface.the-fully-qualified-domain-name")}
                </small>
            </FormGroup>

            <FormGroup>
                <Label for="group">{$t("interface.group")}</Label>
                <Input
                    type="text"
                    id="group"
                    bind:value={group}
                    placeholder={$t("interface.production")}
                />
                <small class="form-text text-muted">
                    {$t("interface.optional-hint-string-to-group-domains-together")}
                </small>
            </FormGroup>

            <FormGroup>
                <Label for="id_owner">{$t("interface.owner-id")}</Label>
                <InputGroup>
                    <Input
                        type="text"
                        id="id_owner"
                        bind:value={id_owner}
                        placeholder={$t("interface.owner-id-2")}
                    />
                    <Button
                        color="secondary"
                        outline
                        href="/users/{id_owner}"
                        disabled={!id_owner}
                    >
                        <Icon name="arrow-right"></Icon>
                    </Button>
                </InputGroup>
            </FormGroup>

            <FormGroup>
                <Label for="id_provider">{$t("interface.provider-id")}</Label>
                <InputGroup>
                    <Input
                        type="text"
                        id="id_provider"
                        bind:value={id_provider}
                        placeholder={$t("interface.provider-id-2")}
                    />
                    <Button
                        color="secondary"
                        outline
                        href="/providers/{id_provider}"
                        disabled={!id_provider}
                    >
                        <Icon name="arrow-right"></Icon>
                    </Button>
                </InputGroup>
            </FormGroup>

            <div class="d-flex gap-2 mt-4">
                <Button color="primary" type="submit" disabled={loading}>
                    {#if loading}
                        <Spinner size="sm" class="me-2" />
                    {:else}
                        <Icon name="check-circle" class="me-2"></Icon>
                    {/if}
                    {$t("interface.save-changes")}
                </Button>
                <Button
                    type="button"
                    color="secondary"
                    outline
                    onclick={handleCancel}
                    disabled={loading}
                >
                    {$t("interface.cancel")}
                </Button>
            </div>
        </Form>
    </CardBody>
</Card>
