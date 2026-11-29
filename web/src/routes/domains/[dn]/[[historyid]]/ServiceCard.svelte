<!--
     This file is part of the happyDomain (R) project.
     Copyright (c) 2022-2024 happyDomain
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
        Dropdown,
        DropdownItem,
        DropdownMenu,
        DropdownToggle,
        Icon,
        Input,
        Progress,
        Spinner,
    } from "@sveltestrap/sveltestrap";

    import { base } from "$app/paths";

    import ServiceBadges from "./ServiceBadges.svelte";
    import { controls as ctrlServiceDetails } from "../ServiceDetailsOffcanvas.svelte";
    import { deleteService, isDeletable, saveService, servicePath } from "../serviceActions";
    import { getServiceSpec } from "$lib/api/service_specs";
    import { controls as ctrlRecord } from "$lib/components/modals/Record.svelte";
    import RecordText from "$lib/components/records/RecordText.svelte";
    import Service from "$lib/components/services/Service.svelte";
    import PropagationCountdown from "$lib/components/services/PropagationCountdown.svelte";
    import type { dnsRR } from "$lib/dns_rr";
    import type { Domain } from "$lib/model/domain";
    import type { ServiceWithValue } from "$lib/model/service.svelte";
    import { navigate } from "$lib/stores/config";
    import { servicesSpecs, servicesSpecsLoaded } from "$lib/stores/services";
    import { t } from "$lib/translations";

    interface Props {
        dn: string;
        origin: Domain;
        service: ServiceWithValue;
        // The zone shown, the service belongs to.
        zoneId: string;
    }

    let { dn, origin, service, zoneId }: Props = $props();

    let spec = $derived($servicesSpecsLoaded ? $servicesSpecs[service._svctype] : undefined);
    let canDelete = $derived(isDeletable(service));
    let path = $derived(service._id ? servicePath(origin, zoneId, service) : undefined);

    // Will be changed by PropagationCountdown
    let isPropagating = $state(true);

    let menuOpen = $state(false);
    let ttlSaveInProgress = $state(false);
    let deleteInProgress = $state(false);

    function saveTtl(e: Event) {
        service._ttl = parseInt((e.target as HTMLInputElement).value, 10) || 0;
        ttlSaveInProgress = true;
        saveService(origin, service).then(
            () => {
                setTimeout(() => {
                    ttlSaveInProgress = false;
                }, 500);
            },
            (err) => {
                ttlSaveInProgress = false;
                throw err;
            },
        );
    }

    function removeService() {
        if (deleteInProgress) return;
        deleteInProgress = true;
        deleteService(origin, service).then(
            () => {
                deleteInProgress = false;
            },
            (err) => {
                deleteInProgress = false;
                throw err;
            },
        );
    }

    function editService() {
        if (path) navigate(path);
    }
</script>

<!-- Each card stacks its own layers; with its menu open, it goes over the next ones. -->
<article class={["service-card card position-relative", menuOpen ? "z-2" : "z-1"]}>
    <header class="service-head card-body d-flex align-items-start gap-3 pb-2">
        <div class="flex-fill min-w-0">
            <div class="d-flex flex-wrap align-items-center gap-2 mb-1">
                <h3 class="h6 fw-semibold mb-0">
                    <a
                        href={path ? base + path : undefined}
                        class="stretched-link link-body-emphasis text-decoration-none"
                    >
                        {spec?.name ?? service._svctype}
                    </a>
                </h3>
                <ServiceBadges {service} />
            </div>
            {#if spec?.description}
                <p class="small text-body-secondary mb-0">
                    {spec.description}
                </p>
            {/if}
            {#if service._comment}
                <p
                    class="small text-body-secondary fst-italic text-truncate mb-0"
                    title={service._comment}
                >
                    {service._comment}
                </p>
            {/if}
        </div>
        <!-- Above the link stretched over the card, and the records with their menu. -->
        <div class="d-flex align-items-center gap-2 flex-shrink-0 position-relative z-3">
            {#if service._propagated_at && isPropagating}
                <Progress
                    class="rounded flex-shrink-0"
                    style="width: 10rem"
                    barClassName="px-2 text-end"
                    value={100}
                    color="primary"
                    striped
                    animated
                >
                    <PropagationCountdown
                        bind:isPropagating
                        propagatedAt={service._propagated_at}
                        localeString="service.propagating"
                    />
                </Progress>
            {/if}
            <Dropdown size="sm" autoClose="outside" bind:isOpen={menuOpen}>
                <DropdownToggle
                    color="secondary"
                    outline
                    size="sm"
                    title={$t("service.actions")}
                    aria-label={$t("service.actions")}
                >
                    ···
                </DropdownToggle>
                <DropdownMenu end style="width: 16rem">
                    {#if service._id}
                        <div class="px-3 py-1">
                            <label
                                for={`svc_ttl_${service._id}`}
                                title={$t("service.ttl-long")}
                                class="form-label d-flex align-items-center gap-2 small text-body-secondary mb-1"
                            >
                                {$t("service.default-ttl")}
                                {#if ttlSaveInProgress}
                                    <Spinner size="sm" />
                                {/if}
                            </label>
                            <Input
                                id={`svc_ttl_${service._id}`}
                                bsSize="sm"
                                min="0"
                                type="number"
                                title={$t("service.ttl-tip")}
                                value={service._ttl}
                                on:change={saveTtl}
                            />
                        </div>
                        <DropdownItem divider />
                    {/if}
                    <DropdownItem
                        on:click={() => {
                            menuOpen = false;
                            ctrlServiceDetails.Open(service);
                        }}
                    >
                        <Icon name="info-circle" />
                        {$t("domains.service-details")}
                    </DropdownItem>
                    <DropdownItem disabled={!path} aria-disabled={!path} on:click={editService}>
                        <Icon name="pencil" />
                        {$t("service.edit")}
                    </DropdownItem>
                    {#if canDelete}
                        <DropdownItem
                            class="text-danger"
                            disabled={deleteInProgress}
                            on:click={removeService}
                        >
                            {#if deleteInProgress}
                                <Spinner size="sm" />
                            {:else}
                                <Icon name="trash" />
                            {/if}
                            {$t("service.delete")}
                        </DropdownItem>
                    {/if}
                </DropdownMenu>
            </Dropdown>
        </div>
    </header>

    <div class="service-records list-group list-group-flush mx-3 mb-3 pt-2 border-top">
        {#await getServiceSpec(service._svctype)}
            <div class="text-center text-body-tertiary small py-1">
                <Spinner size="sm" class="me-1" />
                {$t("common.loading")}
            </div>
        {:then specs}
            <Service {specs} bind:value={service.Service}>
                {#snippet aservice(_type: string, rr: unknown)}
                    {#if rr}
                        <!-- Above the link stretched over the card. -->
                        <button
                            type="button"
                            class="list-group-item list-group-item-action position-relative z-2 px-2 py-1 small"
                            onclick={() => ctrlRecord.Open(rr as dnsRR, service._domain)}
                        >
                            <RecordText {dn} {origin} rr={rr as dnsRR} />
                        </button>
                    {/if}
                {/snippet}
            </Service>
        {/await}
    </div>
</article>

<style>
    /* Only the service is tinted on hover, so the records keep their own hover. */
    .service-head {
        border-top-left-radius: var(--bs-card-inner-border-radius);
        border-top-right-radius: var(--bs-card-inner-border-radius);
        transition: background-color 0.15s;
    }

    .service-card:hover .service-head {
        background: var(--hd-bg-hover);
    }

    .service-records {
        --bs-border-style: dashed;
        --bs-list-group-bg: transparent;
    }

    .service-records:empty {
        display: none;
    }
</style>
