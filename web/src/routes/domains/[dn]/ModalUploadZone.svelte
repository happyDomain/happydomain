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

<script module lang="ts">
    /** Where the services imported into the zone come from. */
    export type ImportSource = "text" | "file" | "domain" | "template";

    export const controls = {
        Open(_source?: ImportSource) {},
    };
</script>

<script lang="ts">
    import {
        Alert,
        Button,
        FormGroup,
        Input,
        Label,
        ModalBody,
        ModalFooter,
        ModalHeader,
        Spinner,
        TabContent,
        TabPane,
    } from "@sveltestrap/sveltestrap";

    import Modal from "$lib/components/Modal.svelte";
    import SelectDomain from "$lib/components/domains/SelectDomain.svelte";
    import ChooseTemplate from "$lib/components/zone_templates/ChooseTemplate.svelte";

    import { applyOtherZone, importZoneFile } from "$lib/api/zone";
    import { applyZoneTemplate } from "$lib/api/zone_template";
    import type { HappydnsDomainWithCheckStatus } from "$lib/api-base/types.gen";
    import type { Domain } from "$lib/model/domain";
    import type { Zone } from "$lib/model/zone";
    import type { ImportMode } from "$lib/model/zone_template";
    import { domains_by_groups, groups } from "$lib/stores/domains";
    import { toasts } from "$lib/stores/toasts";
    import { zoneTemplates } from "$lib/stores/zone_templates";
    import { errorMessage } from "$lib/api/errors";
    import { localError } from "$lib/stores/errors";
    import { t } from "$lib/translations";
    import ImportModeChooser from "./ImportModeChooser.svelte";
    import { controls as ctrlDiffZone } from "./ModalDiffZone.svelte";

    interface Props {
        domain: Domain;
        // Given the new revision of the zone, whichever zone was shown.
        onimported: (zone: Zone) => void;
        isOpen?: boolean;
    }

    let { domain, onimported, isOpen = $bindable(false) }: Props = $props();

    let source = $state<ImportSource>("text");
    let mode = $state<ImportMode>("merge");
    let text = $state("");
    let files: FileList | undefined = $state();
    let domainId = $state("");
    let templateId = $state("");
    let inProgress = $state(false);
    let error = $state<string | null>(null);
    // Remounts the tabs on each opening, for the one asked to be active.
    let openings = $state(0);

    // The zone the services go to: none before the first import.
    let editing = $derived(domain.zone_history?.[0]);

    // The domains whose zone can be imported, in the order of the select.
    const isOther = (d: HappydnsDomainWithCheckStatus) =>
        d.id !== domain.id && (d.zone_history?.length ?? 0) > 0;
    let others = $derived(
        $groups.flatMap((name) => ($domains_by_groups[name] ?? []).filter(isOther)),
    );
    let otherDomain = $derived(others.find((d) => d.id === domainId));

    let chosen = $derived($zoneTemplates?.find((tpl) => tpl.id === templateId));

    let ready = $derived.by(() => {
        switch (source) {
            case "text":
                return text.trim() !== "";
            case "file":
                return !!files?.[0];
            case "domain":
                return !!editing && !!otherDomain;
            case "template":
                return !!editing && !!chosen;
        }
    });

    $effect(() => {
        if (!otherDomain && others.length > 0) domainId = others[0].id;
    });

    function zoneFile(): File | string {
        if (source === "file" && files?.[0]) return files[0];
        return text;
    }

    // Each import makes a new revision of the zone, keeping the zone being
    // edited in the history.
    async function apply(): Promise<{ zone: Zone; title: string }> {
        switch (source) {
            case "domain":
                return {
                    zone: await applyOtherZone(domain, { domain_id: domainId, mode }),
                    title: $t("zones.import.done-domain", { domain: otherDomain?.domain ?? "" }),
                };
            case "template":
                return {
                    zone: await applyZoneTemplate(domain, { template_id: templateId, mode }),
                    title: $t("zone-templates.apply.done", { name: chosen?.name ?? "" }),
                };
            default:
                return {
                    zone: await importZoneFile(domain, zoneFile(), mode),
                    title: $t("zones.import.done"),
                };
        }
    }

    async function submit(e: SubmitEvent) {
        e.preventDefault();
        if (inProgress || !ready) return;

        inProgress = true;
        error = null;
        try {
            const { zone, title } = await apply();
            isOpen = false;
            if (editing) {
                toasts.addToast({
                    type: "success",
                    title,
                    message: $t("zone-templates.apply.review"),
                    timeout: 10000,
                    onclick: () => ctrlDiffZone.Open(),
                });
            }
            onimported(zone);
        } catch (err) {
            error = errorMessage(localError(err), $t);
        } finally {
            inProgress = false;
        }
    }

    function Open(from: ImportSource = "text"): void {
        source = from;
        mode = "merge";
        text = "";
        files = undefined;
        domainId = "";
        templateId = "";
        error = null;
        inProgress = false;
        openings++;
        isOpen = true;
    }

    function toggle(): void {
        isOpen = !isOpen;
    }

    controls.Open = Open;
</script>

<Modal {isOpen} size="lg" {toggle}>
    <ModalHeader style="background: var(--bs-secondary-bg)" {toggle}>
        {$t("zones.import.title", { domain: domain.domain })}
    </ModalHeader>
    <ModalBody>
        <form id="importZoneForm" onsubmit={submit}>
            {#key openings}
                <TabContent on:tab={(e) => (source = e.detail as ImportSource)}>
                    <TabPane tabId="text" tab={$t("zones.import-text")} active={source === "text"}>
                        <Input
                            class="mt-3 font-monospace"
                            type="textarea"
                            style="height: 200px;"
                            aria-label={$t("zones.import-text")}
                            placeholder="@     3600 IN MX     10 mail&#10;www   3600 IN CNAME  @"
                            bind:value={text}
                            disabled={inProgress}
                        />
                    </TabPane>
                    <TabPane tabId="file" tab={$t("zones.import-file")} active={source === "file"}>
                        <Input
                            class="mt-3"
                            type="file"
                            aria-label={$t("zones.import.file")}
                            bind:files
                            disabled={inProgress}
                        />
                    </TabPane>
                    <TabPane
                        tabId="domain"
                        tab={$t("zones.import-domain")}
                        active={source === "domain"}
                    >
                        <div class="mt-3">
                            {#if !editing}
                                <p class="mb-0">{$t("zones.import.no-zone")}</p>
                            {:else if others.length === 0}
                                <p class="mb-0">{$t("zones.import.no-domain")}</p>
                            {:else}
                                <FormGroup class="mb-0">
                                    <Label for="import-zone-domain">
                                        {$t("zones.import.domain")}
                                    </Label>
                                    <SelectDomain
                                        id="import-zone-domain"
                                        filter={isOther}
                                        bind:selectedDomain={domainId}
                                        disabled={inProgress}
                                    />
                                    <div class="form-text">{$t("zones.import.domain-help")}</div>
                                </FormGroup>
                            {/if}
                        </div>
                    </TabPane>
                    <TabPane
                        tabId="template"
                        tab={$t("zones.import-template")}
                        active={source === "template"}
                    >
                        <div class="mt-3">
                            {#if !editing}
                                <p class="mb-0">{$t("zones.import.no-zone")}</p>
                            {:else}
                                <ChooseTemplate
                                    id="import-zone-template"
                                    bind:templateId
                                    active={isOpen && source === "template"}
                                    disabled={inProgress}
                                />
                            {/if}
                        </div>
                    </TabPane>
                </TabContent>
            {/key}

            {#if editing}
                <ImportModeChooser bind:mode disabled={inProgress} />
            {:else if source === "text" || source === "file"}
                <p class="mt-3 mb-0 text-muted">{$t("zones.import.first-zone")}</p>
            {/if}
        </form>
        {#if error}
            <Alert color="danger" fade={false} class="mt-3 mb-0">{error}</Alert>
        {/if}
    </ModalBody>
    <ModalFooter>
        {#if editing}
            <small class="text-muted me-auto">{$t("zones.import.no-publish")}</small>
        {/if}
        <Button outline color="secondary" on:click={() => (isOpen = false)}>
            {$t("common.cancel")}
        </Button>
        <Button
            color={editing && mode === "overwrite" ? "danger" : "primary"}
            type="submit"
            form="importZoneForm"
            disabled={inProgress || !ready}
        >
            {#if inProgress}
                <Spinner size="sm" />
            {/if}
            {#if editing}
                {$t(`zones.import.submit-${mode}`)}
            {:else}
                {$t("zones.import.submit")}
            {/if}
        </Button>
    </ModalFooter>
</Modal>
