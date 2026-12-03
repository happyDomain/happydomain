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

    import { Input } from "@sveltestrap/sveltestrap";

    import type { HappydnsDomainWithCheckStatus } from "$lib/api-base/types.gen";
    import { domains_by_groups, groups } from "$lib/stores/domains";
    import { t } from "$lib/translations";

    interface Props {
        class?: ClassValue;
        id?: string;
        disabled?: boolean;
        // The domains to offer; all of them by default.
        filter?: (domain: HappydnsDomainWithCheckStatus) => boolean;
        selectedDomain: string;
    }

    let {
        class: className,
        id,
        disabled = false,
        filter,
        selectedDomain = $bindable(),
    }: Props = $props();

    // The groups in the order of the list of domains, without those emptied
    // by the filter.
    let options = $derived(
        $groups
            .map((name) => ({
                name,
                domains: ($domains_by_groups[name] ?? []).filter((d) => !filter || filter(d)),
            }))
            .filter((group) => group.domains.length > 0),
    );
</script>

{#key options}
    <Input type="select" class={className} {id} {disabled} bind:value={selectedDomain}>
        {#each options as group (group.name)}
            <optgroup label={group.name || $t("domaingroups.no-group")}>
                {#each group.domains as domain (domain.id)}
                    <option value={domain.id}>{domain.domain}</option>
                {/each}
            </optgroup>
        {/each}
    </Input>
{/key}
