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
    import { Icon } from "@sveltestrap/sveltestrap";

    import type { ImportMode } from "$lib/model/zone_template";
    import { t } from "$lib/translations";

    interface Props {
        mode: ImportMode;
        disabled?: boolean;
    }

    let { mode = $bindable(), disabled = false }: Props = $props();

    const modes = [
        { m: "merge", icon: "union" },
        { m: "overwrite", icon: "arrow-repeat" },
    ] as const;
</script>

<fieldset class="mt-4">
    <legend class="section-title">{$t("zones.import.mode")}</legend>
    <div class="row g-2">
        {#each modes as { m, icon } (m)}
            <div class="col-sm-6">
                <label class="mode-card mode-{m}" for="import-zone-{m}">
                    <input
                        class="form-check-input mt-1"
                        type="radio"
                        name="import-zone-mode"
                        id="import-zone-{m}"
                        value={m}
                        bind:group={mode}
                        {disabled}
                    />
                    <span>
                        <strong>
                            <Icon name={icon} class="me-1" />
                            {$t(`zones.import.${m}`)}
                        </strong>
                        <span class="d-block small text-muted">
                            {$t(`zones.import.${m}-help`)}
                        </span>
                    </span>
                </label>
            </div>
        {/each}
    </div>
</fieldset>

<style>
    .section-title {
        margin-bottom: 0.5rem;
        font-size: 0.8rem;
        font-weight: 600;
        letter-spacing: 0.05em;
        text-transform: uppercase;
        color: var(--bs-secondary-color);
    }

    .mode-card {
        display: flex;
        gap: 0.75rem;
        height: 100%;
        padding: 0.75rem 1rem;
        border: 1px solid var(--bs-border-color);
        border-radius: var(--bs-border-radius);
        cursor: pointer;
        transition:
            border-color 0.15s,
            background-color 0.15s;
    }

    .mode-card:hover {
        border-color: var(--bs-secondary-color);
    }

    .mode-merge:has(input:checked) {
        border-color: var(--bs-primary);
        background-color: var(--bs-primary-bg-subtle);
    }

    .mode-overwrite:has(input:checked) {
        border-color: var(--bs-danger);
        background-color: var(--bs-danger-bg-subtle);
    }

    .mode-overwrite input:checked {
        border-color: var(--bs-danger);
        background-color: var(--bs-danger);
    }
</style>
