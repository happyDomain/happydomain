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
        Badge,
        Button,
        Card,
        CardBody,
        CardHeader,
        Icon,
        Spinner,
    } from "@sveltestrap/sveltestrap";

    import type { HappydnsUserAuth } from '$lib/api-admin';
    import {
        patchAuthByUid,
        postAuthByUidValidationLink,
        postAuthByUidSendValidationEmail,
        postAuthByUidValidateEmail,
    } from '$lib/api-admin';
    import { toasts } from '$lib/stores/toasts';

    interface Props {
        authUser: HappydnsUserAuth;
        uid: string;
        onRefresh: () => void;
    }

    let {
        authUser,
        uid,
        onRefresh,
    }: Props = $props();

    let actionLoading = $state('');

    async function handleGenerateValidationLink() {
        actionLoading = 'validation_link';
        try {
            const response = await postAuthByUidValidationLink({ path: { uid } });
            if (response.error) throw new Error((response.error as any)?.errmsg || String(response.error));
            if (response.data) {
                await navigator.clipboard.writeText(response.data);
            }
            toasts.addToast({
                message: $t("interface.validation-link-generated-and-copied-to-clipboard"),
                type: 'success',
                timeout: 5000,
            });
        } catch (error) {
            toasts.addErrorToast({
                message: $t("interface.failed-to-generate-validation-link") + error,
                timeout: 10000,
            });
        } finally {
            actionLoading = '';
        }
    }

    async function handleSendValidationEmail() {
        actionLoading = 'send_validation';
        try {
            const { error: err } = await postAuthByUidSendValidationEmail({ path: { uid } });
            if (err) throw new Error((err as any)?.errmsg || String(err));
            toasts.addToast({
                message: $t("interface.validation-email-sent-successfully"),
                type: 'success',
                timeout: 5000,
            });
        } catch (error) {
            toasts.addErrorToast({
                message: $t("interface.failed-to-send-validation-email") + error,
                timeout: 10000,
            });
        } finally {
            actionLoading = '';
        }
    }

    async function handleValidateEmail() {
        if (!confirm($t("interface.are-you-sure-you-want-to-mark-this-email-as-verified"))) return;

        actionLoading = 'validate_email';
        try {
            const { error: err } = await postAuthByUidValidateEmail({ path: { uid } });
            if (err) throw new Error((err as any)?.errmsg || String(err));
            onRefresh();
            toasts.addToast({
                message: $t("interface.email-marked-as-verified-successfully"),
                type: 'success',
                timeout: 5000,
            });
        } catch (error) {
            toasts.addErrorToast({
                message: $t("interface.failed-to-validate-email") + error,
                timeout: 10000,
            });
        } finally {
            actionLoading = '';
        }
    }

    async function handleUnverifyEmail() {
        if (!confirm($t("interface.are-you-sure-you-want-to-mark-this-email-as-unverified"))) return;

        actionLoading = 'validate_email';
        try {
            const { error: err } = await patchAuthByUid({
                path: { uid },
                // An explicit null is required to clear the field: undefined
                // would be dropped from the JSON body.
                body: { emailVerification: null } as any,
            });
            if (err) throw new Error((err as any)?.errmsg || String(err));
            onRefresh();
            toasts.addToast({
                message: $t("interface.email-marked-as-unverified-successfully"),
                type: 'success',
                timeout: 5000,
            });
        } catch (error) {
            toasts.addErrorToast({
                message: $t("interface.failed-to-unverify-email") + error,
                timeout: 10000,
            });
        } finally {
            actionLoading = '';
        }
    }
</script>

<Card class="mb-4">
    <CardHeader>
        <h5 class="mb-0 d-flex align-items-center gap-2">
            <Icon name={authUser.emailVerification == null ? "envelope-exclamation" : "envelope-check"}></Icon>
            {$t("interface.email-verification")}
            {#if authUser.emailVerification != null}
                <Badge color="success">{$t("interface.verified")}</Badge>
            {:else}
                <Badge color="danger">{$t("interface.not-verified")}</Badge>
            {/if}
        </h5>
    </CardHeader>
    <CardBody class="d-flex flex-column gap-2">
        {#if authUser.emailVerification != null}
            <Button
                color="warning"
                outline
                onclick={handleUnverifyEmail}
                disabled={actionLoading !== ''}
            >
                {#if actionLoading === 'validate_email'}
                    <Spinner size="sm" class="me-2" />
                {:else}
                    <Icon name="x-circle" class="me-2"></Icon>
                {/if}
                {$t("interface.mark-email-as-unverified")}
            </Button>
        {:else}
            <Button
                color="success"
                outline
                onclick={handleValidateEmail}
                disabled={actionLoading !== ''}
            >
                {#if actionLoading === 'validate_email'}
                    <Spinner size="sm" class="me-2" />
                {:else}
                    <Icon name="check-circle" class="me-2"></Icon>
                {/if}
                {$t("interface.mark-email-as-verified")}
            </Button>
        {/if}

        <Button
            color="primary"
            outline
            onclick={handleGenerateValidationLink}
            disabled={actionLoading !== ''}
        >
            {#if actionLoading === 'validation_link'}
                <Spinner size="sm" class="me-2" />
            {:else}
                <Icon name="link-45deg" class="me-2"></Icon>
            {/if}
            {$t("interface.generate-validation-link")}
        </Button>

        <Button
            color="primary"
            outline
            onclick={handleSendValidationEmail}
            disabled={actionLoading !== ''}
        >
            {#if actionLoading === 'send_validation'}
                <Spinner size="sm" class="me-2" />
            {:else}
                <Icon name="envelope" class="me-2"></Icon>
            {/if}
            {$t("interface.send-validation-email")}
        </Button>
    </CardBody>
</Card>
