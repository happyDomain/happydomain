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
    import type { AbstractMatrixIMBody } from "$lib/services_bodies";
    import type { dnsTypeSRV } from "$lib/dns_rr";

    interface Props {
        dn: string;
        origin: Domain;
        readonly?: boolean;
        value: AbstractMatrixIMBody;
    }

    let { dn, origin, readonly = false, value = $bindable() }: Props = $props();

    // Initialize records array if needed (treat as array despite type definition)
    if (!(value as any)["records"]) {
        (value as any)["records"] = [];
    }

    // Type-safe accessor for records as array
    const recordsArray = $derived((value as any)["records"] as Array<dnsTypeSRV>);

    // Ensure all records have the correct Hdr.Name
    $effect(() => {
        if (recordsArray) {
            for (const record of recordsArray) {
                if (record?.Hdr && record.Hdr.Name !== "_matrix._tcp") {
                    record.Hdr.Name = "_matrix._tcp";
                }
            }
        }
    });
</script>

<TableRecords
    class="mt-3"
    dn="_matrix._tcp"
    edit
    bind:rrs={(value as any)["records"]}
    rrtype="SRV"
>
    {#snippet header(field: string)}
        {#if field == "Priority"}{$t("interface.priority")}{:else if field == "Weight"}{$t("interface.weight")}{:else if field == "Port"}{$t("interface.port")}{:else if field == "Target"}{$t("interface.target")}{/if}
    {/snippet}
    {#snippet field(idx: number, field: string)}
        {#if recordsArray && recordsArray[idx]}
            {#if field == "Target"}
                <DomainNameInput
                    id={"target-" + field + idx.toString()}
                    origin={origin.domain}
                    {readonly}
                    bind:value={recordsArray[idx].Target}
                />
            {:else}
                <RawInput
                    edit
                    index={field + idx.toString()}
                    specs={{
                          id: field,
                          type: "uint16",
                    }}
                    bind:value={recordsArray[idx][field as keyof dnsTypeSRV]}
                />
            {/if}
        {/if}
    {/snippet}
</TableRecords>
