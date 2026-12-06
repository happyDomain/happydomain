<!--
     This file is part of the happyDomain (R) project.
     Copyright (c) 2022-2025 happyDomain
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
    import type { ClassValue } from "svelte/elements";

    import { Button, Icon, Spinner } from "@sveltestrap/sveltestrap";

    import { getDomain as APIGetDomain } from "$lib/api/domains";
    import { errorMessage } from "$lib/api/errors";
    import type { Domain } from "$lib/model/domain";
    import { domains_idx } from "$lib/stores/domains";
    import { isReadOnlyProvider, providers_idx } from "$lib/stores/providers";
    import { localError } from "$lib/stores/errors";
    import { thisZone } from "$lib/stores/thiszone";
    import { getCachedDiffZoneSummary, zoneDiffVersion } from "$lib/stores/zonediff";
    import { t } from "$lib/translations";
    import { controls as ctrlDiffZone } from "./ModalDiffZone.svelte";
    import { controls as ctrlDomainDelete } from "./ModalDomainDelete.svelte";

    interface Props {
        class?: ClassValue;
        domain: Domain;
        history: string;
    }

    let { class: className, domain, history }: Props = $props();

    // The server refuses to publish through a read-only provider: the button
    // only opens the differences.
    let readOnly = $derived(isReadOnlyProvider($providers_idx, domain.id_provider));
    let publishLabel = $derived(
        readOnly ? $t("domains.actions.view-diff") : $t("domains.actions.propagate"),
    );
    let publishIcon = $derived(readOnly ? "eye" : "cloud-upload");

    async function getDomain(id: string): Promise<Domain> {
        return await APIGetDomain(id);
    }

    // The summary of the differences with the provider. A failure is shown in
    // place of the button, and offered to report when nobody planned for it.
    function diffSummary(zoneId: string): Promise<{ nbDiffs: number }> {
        return getCachedDiffZoneSummary(domain, "@", zoneId).catch((err) => {
            throw localError(err);
        });
    }

    function showDiff(): void {
        if (!history) {
            return;
        }

        ctrlDiffZone.Open();
    }
</script>

{#if $domains_idx[domain.id] && $thisZone}
    <div class={["d-flex flex-column", className]}>
        {#if $domains_idx[domain.id].zone_history && history === $domains_idx[domain.id].zone_history[0]}
            {#if $thisZone.partial}
                <!-- Comparing a partial zone means exploring the public DNS again:
                     only the modal computes the differences, on demand. -->
                <Button color="primary" title={publishLabel} on:click={showDiff}>
                    <Icon name={publishIcon} aria-hidden="true" />
                    {publishLabel}
                </Button>
            {:else}
                {#key $zoneDiffVersion}
                    {#await diffSummary($thisZone.id)}
                        <Button color="primary" outline title={publishLabel} on:click={showDiff}>
                            <Spinner size="sm" />
                            {publishLabel}
                        </Button>
                    {:then zoneDiffSummary}
                        <Button
                            color="primary"
                            outline={zoneDiffSummary && !zoneDiffSummary.nbDiffs}
                            title={publishLabel}
                            on:click={showDiff}
                        >
                            <Icon name={publishIcon} aria-hidden="true" />
                            {publishLabel}
                            {#if zoneDiffSummary && zoneDiffSummary.nbDiffs}
                                <small class="text-muted">({zoneDiffSummary.nbDiffs})</small>
                            {/if}
                        </Button>
                    {:catch err}
                        <p class="mb-0 text-center">
                            <Icon name="exclamation-triangle" class="text-danger" />
                            {errorMessage(err, $t)}
                        </p>
                        <Button
                            color="danger"
                            class="mt-3"
                            outline
                            on:click={() => ctrlDomainDelete.Open()}
                        >
                            <Icon name="trash" />
                            {$t("domains.stop")}
                        </Button>
                    {/await}
                {/key}
            {/if}
        {:else}
            {#if readOnly}
                <Button color="secondary" outline title={publishLabel} on:click={showDiff}>
                    <Icon name={publishIcon} aria-hidden="true" />
                    {publishLabel}
                </Button>
            {:else}
                <Button color="warning" title={$t("domains.actions.rollback")} on:click={showDiff}>
                    <Icon name="cloud-upload" aria-hidden="true" />
                    {$t("domains.actions.rollback")}
                </Button>
            {/if}
            <p class="mt-2 mb-1 text-center">
                {#await getDomain(domain.id)}
                    {$t("history.loading")}
                {:then domain}
                    {#if domain.zone_meta && domain.zone_meta[history]}
                        {@const history_meta = domain.zone_meta[history]}
                        <span class="d-block text-truncate">
                            {#if history_meta.published}
                                {$t("history.published-on")}
                                {new Intl.DateTimeFormat(undefined, {
                                    dateStyle: "long",
                                    timeStyle: "long",
                                }).format(new Date(history_meta.published))}
                            {:else if history_meta.commit_date}
                                {$t("history.committed-on")}
                                {new Intl.DateTimeFormat(undefined, {
                                    dateStyle: "long",
                                    timeStyle: "long",
                                }).format(new Date(history_meta.commit_date))}
                            {:else}
                                {$t("history.modified-on")}
                                {new Intl.DateTimeFormat(undefined, {
                                    dateStyle: "long",
                                    timeStyle: "long",
                                }).format(new Date(history_meta.last_modified))}
                            {/if}
                        </span>
                        {#if history_meta.commit_message}
                            <span class="d-block text-truncate" title={history_meta.commit_message}>
                                {history_meta.commit_message}
                            </span>
                        {/if}
                    {/if}
                {/await}
            </p>
        {/if}
    </div>
{/if}
