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
    import { t } from "$lib/translations";
    import type { Component } from "svelte";

    import type { Domain } from "$lib/model/domain";
    import type { ComplianceIssue } from "$lib/services/compliance";
    import type { ServiceBody } from "$lib/services_bodies";
    import OrphanEditor from '$lib/services/svcs.Orphan/editor.svelte';
    import EditorCompliance from '$lib/components/services/EditorCompliance.svelte';

    interface Props {
        dn: string;
        origin: Domain;
        type: string;
        value: ServiceBody;
        serviceId?: string;
        // Whether the editor is still filling the body in: it must not be
        // saved meanwhile.
        busy?: boolean;
    }

    let { dn, origin, type, value = $bindable({}), serviceId, busy = $bindable(false) }: Props = $props();

    // Every editor takes these props, but the body it expects depends on the
    // service type, which is only known here as a string: the pairing of a
    // type with its body is what each editor declares for itself.
    type ServiceEditorComponent = Component<
        Omit<Props, "busy"> & {
            readonly?: boolean;
            issues?: ComplianceIssue[];
            // Called by an editor filling the body in asynchronously.
            onbusy?: (busy: boolean) => void;
        }
    >;

    // Reported by EditorCompliance, for editors to mark the fields at fault.
    let issues: ComplianceIssue[] = $state([]);

    // Shown for a service type no editor claims, and when loading one fails.
    const FallbackEditor = OrphanEditor as ServiceEditorComponent;

    // Map of all editor modules (lazy loaded). Each service owns a folder named
    // after its service type, so the type resolves to a path directly.
    const editorModules = import.meta.glob('$lib/services/*/editor.svelte');

    // Index the editors by the name of the folder holding them, which is the
    // service type, whatever shape the bundler gives to the glob keys.
    const editors: Record<string, () => Promise<unknown>> = {};
    for (const [path, load] of Object.entries(editorModules)) {
        const svctype = path.split("/").at(-2);
        if (svctype) editors[svctype] = load;
    }

    // Dynamically load the appropriate editor component
    let componentPromise = $derived(
        (async () => {
            if (editors[type]) {
                const module = await editors[type]() as { default: ServiceEditorComponent };
                return module.default;
            }

            // Fallback to Orphan editor for unknown types
            return FallbackEditor;
        })()
    );
</script>

{#await componentPromise}
    <div class="text-center p-3">
        <div class="spinner-border spinner-border-sm text-primary" role="status">
            <span class="visually-hidden">{$t("interface.loading-editor")}</span>
        </div>
    </div>
{:then EditorComponent}
    {#key value}
        <EditorComponent
            {dn}
            {origin}
            {type}
            {issues}
            onbusy={(b: boolean) => (busy = b)}
            bind:value={value}
        />
    {/key}
    <EditorCompliance {dn} {origin} {type} {value} {serviceId} bind:issues />
{:catch error}
    <div class="alert alert-warning">
        <p>{$t("interface.failed-to-load-editor-for-type")} {type}</p>
        <p class="small text-muted">{$t("interface.error-2")} {error.message}</p>
    </div>
    <FallbackEditor {dn} {origin} {type} bind:value={value} />
{/await}
