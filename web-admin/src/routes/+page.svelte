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
    import { locale, t } from "$lib/translations";
    import { onDestroy, onMount } from "svelte";
    import {
        Alert,
        Badge,
        Button,
        Card,
        CardFooter,
        CardHeader,
        Col,
        Collapse,
        Container,
        Icon,
        ListGroup,
        ListGroupItem,
        Row,
    } from "@sveltestrap/sveltestrap";

    import { fetchMetrics, firstLabel, singleValue, sumValues, type Metrics } from "$lib/metrics";
    import { formatBytes, formatDuration } from "$lib/utils";

    // formatDuration in $lib/utils takes nanoseconds and may emit decimals;
    // metrics expose seconds and we want whole units, so floor to a unit
    // boundary before delegating.
    function fmtSeconds(s: number | undefined): string {
        if (s === undefined || !Number.isFinite(s)) return formatDuration(undefined);
        const sec = Math.floor(s);
        let unitNs: number;
        if (sec < 60) unitNs = 1e9;
        else if (sec < 3600) unitNs = 60 * 1e9;
        else if (sec < 86400) unitNs = 3600 * 1e9;
        else unitNs = 86400 * 1e9;
        return formatDuration(Math.floor((sec * 1e9) / unitNs) * unitNs);
    }
    import DatabaseBackupCard from "./DatabaseBackupCard.svelte";
    import PurgeCard from "./PurgeCard.svelte";
    import TidyCard from "./TidyCard.svelte";

    let metrics: Metrics | undefined = $state();
    let metricsError: string | undefined = $state();
    let lastUpdated: Date | undefined = $state();
    let isRefreshing = $state(false);
    let showMore = $state(false);
    let now = $state(Date.now() / 1000);
    let refreshTimer: ReturnType<typeof setInterval> | undefined;
    let tickTimer: ReturnType<typeof setInterval> | undefined;

    async function refresh() {
        isRefreshing = true;
        try {
            metrics = await fetchMetrics();
            metricsError = undefined;
            lastUpdated = new Date();
        } catch (err) {
            metricsError = err instanceof Error ? err.message : String(err);
        } finally {
            isRefreshing = false;
        }
    }

    onMount(() => {
        refresh();
        refreshTimer = setInterval(refresh, 15000);
        tickTimer = setInterval(() => (now = Date.now() / 1000), 1000);
    });

    onDestroy(() => {
        if (refreshTimer) clearInterval(refreshTimer);
        if (tickTimer) clearInterval(tickTimer);
    });

    let totalUsers = $derived(singleValue(metrics ?? {}, "happydomain_registered_users"));
    let totalDomains = $derived(singleValue(metrics ?? {}, "happydomain_domains"));
    let totalProviders = $derived(singleValue(metrics ?? {}, "happydomain_providers"));
    let totalZones = $derived(singleValue(metrics ?? {}, "happydomain_zones"));
    let schedulerQueue = $derived(singleValue(metrics ?? {}, "happydomain_scheduler_queue_depth"));
    let schedulerWorkers = $derived(
        singleValue(metrics ?? {}, "happydomain_scheduler_active_workers"),
    );
    let httpInFlight = $derived(singleValue(metrics ?? {}, "happydomain_http_requests_in_flight"));
    let buildVersion = $derived(firstLabel(metrics ?? {}, "happydomain_build_info", "version"));

    let httpRequestsTotal = $derived(sumValues(metrics ?? {}, "happydomain_http_requests_total"));
    let checksTotal = $derived(sumValues(metrics ?? {}, "happydomain_scheduler_checks_total"));
    let providerCallsTotal = $derived(
        sumValues(metrics ?? {}, "happydomain_provider_api_calls_total"),
    );
    let storageOpsTotal = $derived(
        sumValues(metrics ?? {}, "happydomain_storage_operations_total"),
    );
    let storageStatsErrors = $derived(
        sumValues(metrics ?? {}, "happydomain_storage_stats_errors_total"),
    );
    let goRoutines = $derived(singleValue(metrics ?? {}, "go_goroutines"));
    let goThreads = $derived(singleValue(metrics ?? {}, "go_threads"));
    let goMemAlloc = $derived(singleValue(metrics ?? {}, "go_memstats_alloc_bytes"));
    let processRSS = $derived(singleValue(metrics ?? {}, "process_resident_memory_bytes"));
    let processCPU = $derived(singleValue(metrics ?? {}, "process_cpu_seconds_total"));
    let processOpenFDs = $derived(singleValue(metrics ?? {}, "process_open_fds"));
    let processStart = $derived(singleValue(metrics ?? {}, "process_start_time_seconds"));
    let uptime = $derived(processStart === undefined ? undefined : now - processStart);

    function fmt(v: number | undefined): string {
        if (v === undefined || !Number.isFinite(v)) return "—";
        return Math.round(v).toLocaleString();
    }

    let checksFailed = $derived.by(() => {
        const samples = metrics?.["happydomain_scheduler_checks_total"];
        if (!samples) return undefined;
        return samples
            .filter((s) => {
                const st = s.labels["status"];
                return st && st !== "ok" && st !== "success";
            })
            .reduce((acc, s) => acc + s.value, 0);
    });
</script>

{#snippet tile(label: string, value: string, sub: string | null, icon: string, color: string)}
    <Col>
        <Card body class="h-100 border-0 shadow-sm bg-light">
            <div class="d-flex justify-content-between align-items-start mb-2">
                <h6 class="text-muted text-uppercase small mb-0">{label}</h6>
                <i class="bi bi-{icon} text-{color}" style="font-size: 1.25rem;"></i>
            </div>
            <div class="fs-2 fw-semibold font-monospace">{value}</div>
            {#if sub}<div class="small text-muted">{sub}</div>{/if}
        </Card>
    </Col>
{/snippet}

{#snippet row(label: string, value: string, badge: string | null)}
    <ListGroupItem class="d-flex justify-content-between align-items-center bg-transparent">
        <span class="text-muted small">{label}</span>
        <span class="font-monospace">
            {value}
            {#if badge}<Badge color="warning" class="text-bg-warning ms-2">{badge}</Badge>{/if}
        </span>
    </ListGroupItem>
{/snippet}

<Container class="flex-fill my-5">
    <div class="d-flex justify-content-between align-items-start flex-wrap gap-3 mb-4">
        <div>
            <h1 class="display-5 mb-1">
                <Icon name="speedometer2" class="text-primary"></Icon>
                {$t("interface.admin-dashboard")}
            </h1>
            <ul class="list-inline text-muted small mb-0">
                {#if buildVersion}
                    <li class="list-inline-item">
                        <Icon name="tag" class="me-1"
                        ></Icon>{#if !buildVersion?.startsWith("v")}v{/if}{buildVersion}
                    </li>
                {/if}
                <li class="list-inline-item">
                    <i class="bi bi-clock me-1"></i>{$t("interface.uptime")} {fmtSeconds(uptime)}
                </li>
            </ul>
        </div>
        <Button type="button" color="secondary" outline disabled={isRefreshing} on:click={refresh}>
            <Icon name="arrow-repeat" class="me-1 {isRefreshing ? 'spin' : ''}"></Icon>
            {$t("interface.refresh")}
        </Button>
    </div>

    {#if metricsError}
        <Alert color="warning" class="d-flex align-items-center">
            <Icon name="exclamation-triangle" class="me-2"></Icon>
            <div>{$t("interface.failed-to-load-metrics")} {metricsError}</div>
        </Alert>
    {/if}

    <div class="d-flex justify-content-between align-items-center gap-2 mt-4 mb-3 text-muted">
        <h2 class="h5 text-uppercase small fw-bold mb-0">{$t("interface.inventory")}</h2>
        <small>
            {lastUpdated ? $t("interface.updated-arg0", { arg0: lastUpdated.toLocaleTimeString($locale) }) : $t("interface.connecting")}
        </small>
    </div>
    <div class="row row-cols-2 row-cols-lg-4 g-3 mb-4">
        {@render tile($t("interface.users"), fmt(totalUsers), $t("interface.registered"), "people-fill", "primary")}
        {@render tile($t("interface.domains"), fmt(totalDomains), $t("interface.managed"), "globe2", "primary")}
        {@render tile(
            $t("interface.providers"),
            fmt(totalProviders),
            $t("interface.dns-backends"),
            "hdd-network-fill",
            "primary",
        )}
        {@render tile($t("interface.zone-snapshots"), fmt(totalZones), $t("interface.stored"), "clock-history", "primary")}
    </div>

    <h2 class="h5 text-muted text-uppercase small fw-bold mt-4 mb-3">{$t("interface.runtime")}</h2>
    <div class="row row-cols-2 row-cols-lg-4 g-3 mb-4">
        {@render tile($t("interface.checker-queue"), fmt(schedulerQueue), $t("interface.queued"), "list-task", "info")}
        {@render tile($t("interface.active-workers"), fmt(schedulerWorkers), $t("interface.running"), "cpu", "info")}
        {@render tile($t("interface.http-in-flight"), fmt(httpInFlight), $t("interface.serving"), "arrow-left-right", "info")}
        {@render tile($t("interface.memory-rss"), formatBytes(processRSS), $t("interface.resident"), "memory", "info")}
    </div>

    <div class="text-center mb-3">
        <Button
            color="link"
            class="text-decoration-none"
            onclick={() => (showMore = !showMore)}
            aria-expanded={showMore}
        >
            {showMore ? $t("interface.hide") : $t("interface.show")} {$t("interface.detailed-metrics-2")}
            <i class="bi bi-chevron-{showMore ? 'up' : 'down'} ms-1"></i>
        </Button>
    </div>

    <Collapse isOpen={showMore}>
        <Card class="border-0 shadow-sm mb-4">
            <CardHeader class="bg-transparent">
                <h3 class="h6 mb-0">{$t("interface.detailed-metrics")}</h3>
            </CardHeader>
            <Row class="g-0">
                <Col md={6}>
                    <div class="px-3 pt-2 small text-uppercase text-muted fw-bold">
                        {$t("interface.traffic-work")}
                    </div>
                    <ListGroup flush>
                        {@render row($t("interface.http-requests-served"), fmt(httpRequestsTotal), null)}
                        {@render row(
                            $t("interface.checks-executed"),
                            fmt(checksTotal),
                            checksFailed !== undefined && checksFailed > 0
                                ? $t("interface.failed-count", { value: fmt(checksFailed) })
                                : null,
                        )}
                        {@render row($t("interface.provider-api-calls"), fmt(providerCallsTotal), null)}
                        {@render row($t("interface.storage-operations"), fmt(storageOpsTotal), null)}
                        {@render row(
                            $t("interface.storage-stats-errors"),
                            fmt(storageStatsErrors),
                            storageStatsErrors && storageStatsErrors > 0 ? "warn" : null,
                        )}
                    </ListGroup>
                </Col>
                <Col md={6}>
                    <div class="px-3 pt-2 small text-uppercase text-muted fw-bold">
                        {$t("interface.runtime-process")}
                    </div>
                    <ListGroup flush>
                        {@render row($t("interface.cpu-time"), fmtSeconds(processCPU), null)}
                        {@render row($t("interface.heap-allocated"), formatBytes(goMemAlloc), null)}
                        {@render row("Goroutines", fmt(goRoutines), null)}
                        {@render row($t("interface.os-threads"), fmt(goThreads), null)}
                        {@render row($t("interface.open-file-descriptors"), fmt(processOpenFDs), null)}
                    </ListGroup>
                </Col>
            </Row>
            <CardFooter class="bg-transparent text-muted small">
                {$t("interface.source")} <a href="/metrics" target="_blank" rel="external noopener">/metrics</a> (Prometheus).
            </CardFooter>
        </Card>
    </Collapse>

    <section class="my-4">
        <h2 class="h4 mb-3">{$t("interface.database-management")}</h2>
        <div class="row g-3">
            <div class="col-lg-6 d-flex flex-column gap-3">
                <DatabaseBackupCard />
                <TidyCard />
            </div>
            <div class="col-lg-6">
                <PurgeCard />
            </div>
        </div>
    </section>
</Container>

<style>
    .tnum {
        font-variant-numeric: tabular-nums;
    }
    .spin {
        display: inline-block;
        animation: spin 0.8s linear infinite;
    }
    @keyframes spin {
        to {
            transform: rotate(360deg);
        }
    }
</style>
