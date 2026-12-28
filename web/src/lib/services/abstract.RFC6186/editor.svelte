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
    import type { AbstractRFC6186Body } from "$lib/services_bodies";
    import type { dnsTypeSRV } from "$lib/dns_rr";

    interface Props {
        dn: string;
        origin: Domain;
        readonly?: boolean;
        value: AbstractRFC6186Body;
    }

    let { dn, origin, readonly = false, value = $bindable() }: Props = $props();

    // Initialize srv array if needed (treat as array despite type definition)
    if (!(value as any)["srv"]) {
        (value as any)["srv"] = [];
    }

    // Service type configurations with their prefixes
    const services = $derived([
        { key: "submission", prefix: "_submission._tcp", label: $t("interface.email-submission") },
        {
            key: "submissions",
            prefix: "_submissions._tcp",
            label: $t("interface.email-submission-over-tls-rfc-8314"),
        },
        { key: "imap", prefix: "_imap._tcp", label: "IMAP" },
        { key: "imaps", prefix: "_imaps._tcp", label: $t("interface.imap-over-tls") },
        { key: "pop3", prefix: "_pop3._tcp", label: "POP3" },
        { key: "pop3s", prefix: "_pop3s._tcp", label: $t("interface.pop3-over-tls") },
    ]);

    // One-time init: split records from srv into per-service arrays
    {
        const srvArray = ((value as any)["srv"] ?? []) as Array<dnsTypeSRV>;
        for (const service of services) {
            (value as any)[service.key] = srvArray.filter(
                (srv: dnsTypeSRV) => srv?.Hdr?.Name?.startsWith(service.prefix) || false,
            );
        }
    }

    // When records in service arrays change, sync back to main array (one-way sync)
    $effect(() => {
        const allRecords: Array<dnsTypeSRV> = [];
        for (const service of services) {
            const serviceArray = (value as any)[service.key] as Array<dnsTypeSRV>;
            if (serviceArray) {
                allRecords.push(...serviceArray);
            }
        }
        (value as any)["srv"] = allRecords;
    });
</script>

{#each services as service}
    <div class="mb-4">
        <h5 class="pb-1 border-bottom border-1">{service.label}</h5>
        <TableRecords
            class="mt-3"
            dn={service.prefix}
            edit
            bind:rrs={(value as any)[service.key]}
            rrtype="SRV"
        >
            {#snippet header(field: string)}
                {#if field == "Priority"}{$t("interface.priority")}{:else if field == "Weight"}{$t("interface.weight")}{:else if field == "Port"}{$t("interface.port")}{:else if field == "Target"}{$t("interface.target")}{/if}
            {/snippet}
            {#snippet field(idx: number, field: string)}
                {@const serviceArray = (value as any)[service.key] as Array<dnsTypeSRV>}
                {#if serviceArray && serviceArray[idx]}
                    {#if field == "Target"}
                        <DomainNameInput
                            id={"target-" + service.key + idx.toString()}
                            origin={origin.domain}
                            {readonly}
                            bind:value={serviceArray[idx].Target}
                        />
                    {:else}
                        <RawInput
                            edit
                            index={service.key + idx.toString()}
                            specs={{
                                id: field,
                                type: "uint16",
                            }}
                            bind:value={serviceArray[idx][field as keyof dnsTypeSRV]}
                        />
                    {/if}
                {/if}
            {/snippet}
        </TableRecords>
    </div>
{/each}
