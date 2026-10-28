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
    import { invalidateAll } from "$app/navigation";
    import { navigate } from "$lib/stores/config";
    import { page } from "$app/state";

    import { Button, Col, Container, Icon, Row, Spinner } from "@sveltestrap/sveltestrap";

    import { deleteDomain as APIDeleteDomain } from "$lib/api/domains";
    import SelectDomain from "$lib/components/domains/SelectDomain.svelte";
    import type { Domain } from "$lib/model/domain";
    import type { ZoneMeta } from "$lib/model/zone";
    import HistoryTimeline from "$lib/components/zones/HistoryTimeline.svelte";
    import LogDaysTimeline from "$lib/components/domains/LogDaysTimeline.svelte";
    import { groupLogsByDay, isProblem } from "$lib/domain_logs";
    import { domainLink, domains_idx, refreshDomains } from "$lib/stores/domains";
    import { getZone, thisZone } from "$lib/stores/thiszone";
    import { invalidateZoneDiff } from "$lib/stores/zonediff";
    import { t } from "$lib/translations";
    import ButtonZonePublish from "./ButtonZonePublish.svelte";
    import ModalDiffZone from "./ModalDiffZone.svelte";
    import ModalDomainDelete, { controls as ctrlDomainDelete } from "./ModalDomainDelete.svelte";
    import ModalUploadZone from "./ModalUploadZone.svelte";
    import NewSubdomainPath from "./NewSubdomainPath.svelte";
    import ServiceDetailsOffcanvas from "./ServiceDetailsOffcanvas.svelte";
    import ServiceSidebar from "./ServiceSidebar.svelte";
    import ZoneSidebar from "./ZoneSidebar.svelte";

    interface Props {
        data: { domain: Domain };
        children?: import("svelte").Snippet;
    }

    let { data, children }: Props = $props();

    let selectedDomain = $derived(data.domain.id);
    function domainChange(dn: string) {
        if (dn != data.domain.id) {
            navigate(
                "/domains/" +
                    encodeURIComponent(domainLink(dn)) +
                    (page.route.id
                        ? page.route.id.startsWith("/domains/[dn]/logs")
                            ? "/logs"
                            : page.route.id.startsWith("/domains/[dn]/history")
                              ? "/history"
                              : page.route.id.startsWith("/domains/[dn]/[[historyid]]/export")
                                ? "/export"
                                : ""
                        : ""),
            );
        }
        if (selectedDomain != dn) {
            selectedDomain = dn;
        }
    }

    let selectedHistory: string | undefined = $derived(page.data.history);

    function retrieveZoneDone(zm: ZoneMeta): void {
        if (page.data.definedhistory) {
            refreshDomains().then(() => {
                navigate(
                    "/domains/" +
                        encodeURIComponent(domainLink(selectedDomain)) +
                        "/" +
                        encodeURIComponent(zm.id),
                );
            });
        } else {
            refreshDomains().then(() => {
                invalidateAll();
            });
        }
    }

    // Each publication adds a snapshot to the history: refresh what the
    // current page shows of it.
    function zoneApplied(zm: ZoneMeta): void {
        refreshDomains().then(() => {
            if (page.route.id?.startsWith("/domains/[dn]/history")) {
                navigate(
                    "/domains/" +
                        encodeURIComponent(domainLink(selectedDomain)) +
                        "/history/" +
                        encodeURIComponent(zm.id),
                    { invalidateAll: true },
                );
            } else if ($thisZone) {
                // The diff summaries compare against the zone reloaded here.
                getZone(data.domain, $thisZone.id).then(() => invalidateZoneDiff());
            }
        });
    }

    let deleteInProgress = $state(false);
    function detachDomain(): void {
        deleteInProgress = true;
        APIDeleteDomain($domains_idx[selectedDomain].id).then(
            () => {
                refreshDomains().then(
                    () => {
                        deleteInProgress = false;
                        navigate("/domains");
                    },
                    () => {
                        deleteInProgress = false;
                        navigate("/domains");
                    },
                );
            },
            (err: unknown) => {
                deleteInProgress = false;
                throw err;
            },
        );
    }
    $effect(() => {
        domainChange(selectedDomain);
    });
    $effect(() => {
        domainChange(data.domain.id);
    });
</script>

<svelte:head>
    <title>{data.domain.domain} - HappyDomain</title>
</svelte:head>

<Container fluid class="d-flex flex-column flex-fill">
    <Row class="flex-fill">
        <Col
            sm={4}
            md={3}
            class="py-2 sticky-top d-flex flex-column justify-content-between"
            style="background-color: var(--bs-secondary-bg); overflow-y: auto; max-height: 100vh; z-index: 0"
        >
            {#if $domains_idx[selectedDomain]}
                {@const isZonePage =
                    page.route.id &&
                    (page.route.id === "/domains/[dn]" ||
                        page.route.id === "/domains/[dn]/[[historyid]]")}
                <div class="d-flex">
                    <Button href={isZonePage ? "/domains/" : ".."} class="fw-bolder" color="link">
                        <Icon name={isZonePage ? "chevron-up" : "chevron-left"} />
                    </Button>
                    <SelectDomain bind:selectedDomain />
                </div>

                {#if page.route.id && page.route.id.startsWith("/domains/[dn]/history")}
                    <a
                        href="/domains/{encodeURIComponent(domainLink(selectedDomain))}"
                        class="sidebar-back d-flex align-items-center gap-1 mt-3 text-muted text-decoration-none fw-semibold"
                    >
                        <Icon name="chevron-left" />
                        {$t("zones.return-to")}
                    </a>
                    {#if page.data.historyDomain}
                        <div class="min-h-0 overflow-y-auto">
                            <HistoryTimeline
                                domain={page.data.historyDomain}
                                selected={page.params.zid}
                                dn={encodeURIComponent(domainLink(selectedDomain))}
                            />
                        </div>
                    {/if}
                {:else if page.route.id && page.route.id.startsWith("/domains/[dn]/logs")}
                    <a
                        href="/domains/{encodeURIComponent(domainLink(selectedDomain))}"
                        class="sidebar-back d-flex align-items-center gap-1 mt-3 text-muted text-decoration-none fw-semibold"
                    >
                        <Icon name="chevron-left" />
                        {$t("zones.return-to")}
                    </a>
                    {#if page.data.logs}
                        {@const onlyProblems = page.url.searchParams.get("only") === "problems"}
                        <div class="min-h-0 overflow-y-auto">
                            <LogDaysTimeline
                                days={groupLogsByDay(
                                    onlyProblems ? page.data.logs.filter(isProblem) : page.data.logs,
                                )}
                                {onlyProblems}
                                filterHref={(only) =>
                                    "/domains/" +
                                    encodeURIComponent(domainLink(selectedDomain)) +
                                    "/logs" +
                                    (only ? "?only=problems" : "")}
                            />
                        </div>
                    {/if}
                {:else if page.route.id && page.route.id.startsWith("/domains/[dn]/[[historyid]]/export")}
                    <a
                        href="/domains/{encodeURIComponent(domainLink(selectedDomain))}"
                        class="sidebar-back d-flex align-items-center gap-1 mt-3 text-muted text-decoration-none fw-semibold"
                    >
                        <Icon name="chevron-left" />
                        {$t("zones.return-to")}
                    </a>
                {:else if page.route.id === "/domains/[dn]/[[historyid]]/[subdomain]/[serviceid]"}
                    <ServiceSidebar
                        origin={data.domain}
                        subdomain={page.data.subdomain ?? ""}
                        serviceid={page.data.serviceid ?? ""}
                        historyId={page.data.history ?? ""}
                    />
                {:else}
                    <ZoneSidebar
                        origin={data.domain}
                        {selectedDomain}
                        {selectedHistory}
                        onretrieveZoneDone={retrieveZoneDone}
                    />
                {/if}

                <div class="flex-fill"></div>

                {#if !(data.domain.zone_history && $domains_idx[selectedDomain] && data.domain.id === $domains_idx[selectedDomain].id && selectedHistory)}
                    <Button
                        color="danger"
                        class="mt-3"
                        outline
                        disabled={deleteInProgress}
                        on:click={() => ctrlDomainDelete.Open()}
                    >
                        {#if deleteInProgress}
                            <Spinner size="sm" />
                        {:else}
                            <Icon name="trash" />
                        {/if}
                        {$t("domains.stop")}
                    </Button>
                {:else}
                    <ButtonZonePublish domain={data.domain} history={selectedHistory} />
                {/if}
            {:else}
                <div class="mt-4 text-center">
                    <Spinner color="primary" />
                </div>
            {/if}
        </Col>
        <Col sm={8} md={9} class="d-flex">
            {@render children?.()}
        </Col>
    </Row>
</Container>

<NewSubdomainPath origin={data.domain} />

<ModalUploadZone
    domain={data.domain}
    {selectedHistory}
    on:retrieveZoneDone={(ev) => retrieveZoneDone(ev.detail)}
/>

<ModalDomainDelete on:detachDomain={detachDomain} />

<ModalDiffZone domain={data.domain} {selectedHistory} onapplied={zoneApplied} />

<ServiceDetailsOffcanvas domain={data.domain} {selectedHistory} />
