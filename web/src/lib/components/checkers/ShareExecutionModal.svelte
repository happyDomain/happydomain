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
    import {
        Button,
        Icon,
        Input,
        InputGroup,
        ModalBody,
        ModalFooter,
        ModalHeader,
    } from "@sveltestrap/sveltestrap";

    import Modal from "$lib/components/Modal.svelte";

    import { t } from "$lib/translations";
    import { toasts } from "$lib/stores/toasts";
    import { formatCheckDate } from "$lib/utils";

    interface Props {
        isOpen?: boolean;
        url: string;
        expiresAt?: Date | string;
    }

    let { isOpen = $bindable(false), url, expiresAt }: Props = $props();

    let copied = $state(false);
    let resetTimer: ReturnType<typeof setTimeout> | undefined;

    function toggle(): void {
        isOpen = !isOpen;
    }

    async function copyUrl(): Promise<void> {
        try {
            await navigator.clipboard.writeText(url);
            copied = true;
            if (resetTimer) clearTimeout(resetTimer);
            resetTimer = setTimeout(() => (copied = false), 2000);
        } catch (error) {
            toasts.addErrorToast({
                message: $t("checkers.share.copy-failed", { error: String(error) }),
                timeout: 5000,
            });
        }
    }
</script>

<Modal {isOpen} {toggle} size="lg">
    <ModalHeader {toggle}>
        {$t("checkers.share.title")}
    </ModalHeader>
    <ModalBody>
        <p>{$t("checkers.share.description")}</p>
        <InputGroup>
            <Input
                type="text"
                value={url}
                readonly
                onfocus={(e) => (e.currentTarget as HTMLInputElement).select()}
            />
            <Button color="primary" onclick={copyUrl}>
                <Icon name={copied ? "clipboard-check" : "clipboard"}></Icon>
                {copied ? $t("checkers.share.copied") : $t("checkers.share.copy")}
            </Button>
        </InputGroup>
        {#if expiresAt}
            <p class="text-muted small mt-3 mb-0">
                <Icon name="clock-history"></Icon>
                {$t("checkers.share.expires", { date: formatCheckDate(expiresAt) })}
            </p>
        {/if}
    </ModalBody>
    <ModalFooter>
        <Button color="secondary" onclick={toggle}>
            {$t("checkers.share.close")}
        </Button>
    </ModalFooter>
</Modal>
