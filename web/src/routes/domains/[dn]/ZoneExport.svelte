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
    import { goto } from "$app/navigation";
    import { page } from "$app/state";
    import { Alert, Button, ButtonGroup } from "@sveltestrap/sveltestrap";
    import hljs from "highlight.js/lib/core";
    import dns from "highlight.js/lib/languages/dns";
    import "highlight.js/styles/github.css";

    import { exportZone as APIExportZone, type ZoneExportFormat } from "$lib/api/zone";
    import PageTitle from "$lib/components/PageTitle.svelte";
    import TileLoader from "$lib/components/TileLoader.svelte";
    import type { Domain } from "$lib/model/domain";
    import { t } from "$lib/translations";
    import { downloadBlob } from "$lib/utils/checkers";

    hljs.registerLanguage("dns", dns);

    interface Props {
        domain: Domain;
        zoneId: string;
    }

    let { domain, zoneId }: Props = $props();

    const formats: ZoneExportFormat[] = ["absolute", "relative", "bind"];

    // The file each format is downloaded as: zone files for those BIND reads.
    const files: Record<ZoneExportFormat, { suffix: string; type: string }> = {
        absolute: { suffix: ".zone", type: "text/dns" },
        relative: { suffix: ".relative.txt", type: "text/plain" },
        bind: { suffix: ".db", type: "text/dns" },
    };

    let format = $derived.by((): ZoneExportFormat => {
        const asked = page.url.searchParams.get("format");
        return formats.find((f) => f === asked) ?? "absolute";
    });

    function chooseFormat(chosen: ZoneExportFormat): void {
        const url = new URL(page.url);
        if (chosen === "absolute") {
            url.searchParams.delete("format");
        } else {
            url.searchParams.set("format", chosen);
        }
        // The URL of this page, only its query changed: it carries the base path.
        // eslint-disable-next-line svelte/no-navigation-without-resolve
        goto(url, { replaceState: true, keepFocus: true, noScroll: true });
    }

    let zoneContent = $state<string | null>(null);
    let loadError = $state<Error | null>(null);
    let copied = $state(false);

    $effect(() => {
        zoneContent = null;
        loadError = null;
        let current = true;
        APIExportZone(domain, zoneId, format).then(
            (content) => {
                if (current) zoneContent = content;
            },
            (error) => {
                if (current) loadError = error;
            },
        );
        return () => {
            current = false;
        };
    });

    function copyToClipboard(content: string): void {
        navigator.clipboard.writeText(content).then(() => {
            copied = true;
            setTimeout(() => (copied = false), 2000);
        });
    }

    function downloadZone(content: string): void {
        const name = domain.domain.replace(/\.$/, "") || "root";
        const file = files[format];
        downloadBlob(content, name + file.suffix, file.type);
    }

    function highlight(content: string): string {
        return hljs.highlight(content, { language: "dns" }).value;
    }
</script>

<div class="flex-fill pb-1 pt-2 d-flex flex-column" style="min-width: 0;">
    <PageTitle title={$t("domains.view.title")} domain={domain.domain} class="border-0 pb-0 mb-2">
        <div class="flex-fill d-flex justify-content-end align-items-end gap-2 mb-2">
            <ButtonGroup size="sm" class="me-auto ms-3">
                {#each formats as f (f)}
                    <Button
                        color="secondary"
                        outline
                        active={format === f}
                        onclick={() => chooseFormat(f)}
                    >
                        {$t(`domains.view.format.${f}`)}
                    </Button>
                {/each}
            </ButtonGroup>
            <Button
                color="secondary"
                outline
                size="sm"
                onclick={() => zoneContent && downloadZone(zoneContent)}
                disabled={!zoneContent}
            >
                <i class="bi bi-download"></i>
                {$t("common.download")}
            </Button>
            <Button
                color="secondary"
                outline
                size="sm"
                onclick={() => zoneContent && copyToClipboard(zoneContent)}
                disabled={!zoneContent}
            >
                {#if copied}
                    <i class="bi bi-clipboard-check"></i>
                {:else}
                    <i class="bi bi-clipboard"></i>
                {/if}
                {$t("common.copy-clipboard")}
            </Button>
        </div>
    </PageTitle>
    <p class="text-muted small mb-2">{$t(`domains.view.format.${format}-hint`)}</p>
    {#if loadError}
        <Alert color="danger" class="mt-3">{loadError.message}</Alert>
    {:else if zoneContent === null}
        <div class="mt-5 text-center">
            <TileLoader class="mb-2" />
            <p>{$t("wait.formating")}</p>
        </div>
    {:else if format === "relative"}
        <pre class="flex-fill mb-2"><code>{zoneContent}</code></pre>
    {:else}
        <!-- eslint-disable-next-line svelte/no-at-html-tags -- highlight.js escapes what it highlights and adds only its own markup -->
        <pre class="flex-fill mb-2"><code>{@html highlight(zoneContent)}</code></pre>
    {/if}
</div>
