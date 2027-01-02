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
    import TableRecords from "$lib/components/records/TableRecords.svelte";
    import DomainNameInput from "$lib/components/inputs/DomainName.svelte";
    import RawInput from "$lib/components/inputs/raw.svelte";
    import type { Domain } from "$lib/model/domain";
    import type { AbstractDelegationBody } from "$lib/services_bodies";
    
    interface Props {
        dn: string;
        origin: Domain;
        readonly?: boolean;
        value: AbstractDelegationBody;
    }

    let { dn, origin, readonly = false, value = $bindable() }: Props = $props();
</script>

<div class="mb-4">
    <h5 class="pb-1 border-bottom border-1">{$t("interface.name-servers")}</h5>
    <TableRecords
        class="mt-3"
        {dn}
        edit
        bind:rrs={(value["ns"] as any)}
        rrtype="NS"
    >
        {#snippet header(field: string)}
            {#if field == "Ns"}{$t("interface.name-server")}{/if}
        {/snippet}
        {#snippet field(idx: number, field: string)}
            {#if value["ns"] && Array.isArray(value["ns"]) && value["ns"][idx]}
                <DomainNameInput
                    id={"ns-" + idx}
                    origin={origin.domain}
                    {readonly}
                    bind:value={value["ns"][idx].Ns}
                />
            {/if}
        {/snippet}
    </TableRecords>
</div>

{#if value["ds"] && Array.isArray(value["ds"]) && value["ds"].length > 0}
    <div>
        <h5 class="pb-1 border-bottom border-1">{$t("interface.delegation-signers-dnssec")}</h5>
        <TableRecords
            class="mt-3"
            {dn}
            edit
            bind:rrs={(value["ds"] as any)}
            rrtype="DS"
        >
            {#snippet header(field: string)}
                {#if field == "KeyTag"}{$t("interface.key-tag")}{:else if field == "Algorithm"}{$t("interface.algorithm")}{:else if field == "DigestType"}{$t("interface.digest-type")}{:else if field == "Digest"}{$t("interface.digest")}{/if}
            {/snippet}
            {#snippet field(idx: number, field: string)}
                {#if value["ds"] && Array.isArray(value["ds"]) && value["ds"][idx]}
                    <RawInput
                        edit
                        index={field + idx.toString()}
                        bind:value={(value["ds"][idx] as any)[field]}
                    />
                {/if}
            {/snippet}
        </TableRecords>
    </div>
{/if}
