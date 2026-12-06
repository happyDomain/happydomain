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
    import { resolve } from "$app/paths";

    import { Alert, Button, FormGroup, Input, Label, Spinner } from "@sveltestrap/sveltestrap";

    import { countServices, isGlobalTemplate } from "$lib/model/zone_template";
    import { refreshZoneTemplates, zoneTemplates } from "$lib/stores/zone_templates";
    import { errorMessage } from "$lib/api/errors";
    import { localError } from "$lib/stores/errors";
    import { t } from "$lib/translations";

    interface Props {
        id: string;
        templateId: string;
        // The templates are loaded the first time the picker is active:
        // they may have been changed from another page.
        active: boolean;
        disabled?: boolean;
    }

    let { id, templateId = $bindable(), active, disabled = false }: Props = $props();

    let loading = $state(false);
    let loaded = false;
    let error = $state<string | null>(null);

    let mine = $derived($zoneTemplates?.filter((tpl) => !isGlobalTemplate(tpl)) ?? []);
    let globals = $derived($zoneTemplates?.filter((tpl) => isGlobalTemplate(tpl)) ?? []);
    let chosen = $derived($zoneTemplates?.find((tpl) => tpl.id === templateId));

    function load(): void {
        loaded = true;
        loading = true;
        error = null;
        refreshZoneTemplates()
            .then((list) => {
                if (!templateId && list.length > 0) templateId = list[0].id;
            })
            .catch((err) => (error = errorMessage(localError(err), $t)))
            .finally(() => (loading = false));
    }

    $effect(() => {
        if (active && !loaded) load();
    });
</script>

{#if loading && $zoneTemplates === undefined}
    <div class="text-center"><Spinner size="sm" /></div>
{:else if error}
    <Alert color="danger" fade={false} class="mb-0">
        <strong>{$t("zone-templates.errors.load")}</strong>
        <span class="d-block">{error}</span>
        <Button class="mt-2" size="sm" outline color="danger" on:click={load}>
            {$t("zone-templates.retry")}
        </Button>
    </Alert>
{:else if $zoneTemplates?.length === 0}
    <p class="mb-0">
        {$t("zone-templates.apply.none")}
        <a href={resolve("/templates")}>
            {$t("zone-templates.apply.manage")}
        </a>
    </p>
{:else}
    <FormGroup class="mb-0">
        <Label for={id}>
            {$t("zone-templates.apply.template")}
        </Label>
        <Input {id} type="select" bind:value={templateId} {disabled}>
            {#if mine.length > 0}
                <optgroup label={$t("zone-templates.mine")}>
                    {#each mine as tpl (tpl.id)}
                        <option value={tpl.id}>{tpl.name}</option>
                    {/each}
                </optgroup>
            {/if}
            {#if globals.length > 0}
                <optgroup label={$t("zone-templates.global")}>
                    {#each globals as tpl (tpl.id)}
                        <option value={tpl.id}>{tpl.name}</option>
                    {/each}
                </optgroup>
            {/if}
        </Input>
        {#if chosen}
            <div class="form-text">
                {#if chosen.description}{chosen.description} ·{/if}
                {$t("zone-templates.services", {
                    count: countServices(chosen),
                })}
            </div>
        {/if}
    </FormGroup>
{/if}
