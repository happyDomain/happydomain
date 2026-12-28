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
    import type { AbstractXMPPBody } from "$lib/services_bodies";
    import type { dnsTypeSRV } from "$lib/dns_rr";

    interface Props {
        dn: string;
        origin: Domain;
        readonly?: boolean;
        value: AbstractXMPPBody;
    }

    let { dn, origin, readonly = false, value = $bindable() }: Props = $props();

        // The editor splits the RRset into one bucket per service, kept
    // alongside the body. The API ignores those extra keys.
    const valueData = value as AbstractXMPPBody & {
        "xmpp-client"?: dnsTypeSRV[];
        "xmpp-server"?: dnsTypeSRV[];
        "xmpps-client"?: dnsTypeSRV[];
        "xmpps-server"?: dnsTypeSRV[];
        jabber?: dnsTypeSRV[];
        [key: string]: any;
    };

    // Initialize records array if needed
    if (!valueData.records) {
        valueData.records = [];
    }

    // Service type configurations with their prefixes. Order: STARTTLS c2s/s2s
    // first (most common), then XEP-0368 direct-TLS variants, legacy _jabber last.
    const services = $derived([
        { key: "xmpp-client", prefix: "_xmpp-client._tcp", label: $t("interface.xmpp-client-starttls") },
        { key: "xmpp-server", prefix: "_xmpp-server._tcp", label: $t("interface.xmpp-server-starttls") },
        { key: "xmpps-client", prefix: "_xmpps-client._tcp", label: $t("interface.xmpp-client-direct-tls-xep-0368") },
        { key: "xmpps-server", prefix: "_xmpps-server._tcp", label: $t("interface.xmpp-server-direct-tls-xep-0368") },
        { key: "jabber", prefix: "_jabber._tcp", label: $t("interface.jabber-legacy") },
    ]);

    // One-time init: split records into per-service arrays
    {
        const records = valueData.records ?? [];
        for (const service of services) {
            valueData[service.key] = records.filter(
                (srv) => srv?.Hdr?.Name?.startsWith(service.prefix) || false,
            );
        }
    }

    // When records in service arrays change, sync back to main array (one-way sync)
    $effect(() => {
        const allRecords: dnsTypeSRV[] = [];
        for (const service of services) {
            if (valueData[service.key]) {
                allRecords.push(...valueData[service.key]);
            }
        }
        valueData.records = allRecords;
    });
</script>

{#each services as service}
    <div class="mb-4">
        <h5 class="pb-1 border-bottom border-1">{service.label}</h5>
        <TableRecords
            class="mt-3"
            dn={service.prefix}
            edit
            bind:rrs={valueData[service.key]}
            rrtype="SRV"
        >
            {#snippet header(field: string)}
                {#if field == "Priority"}{$t("interface.priority")}{:else if field == "Weight"}{$t("interface.weight")}{:else if field == "Port"}{$t("interface.port")}{:else if field == "Target"}{$t("interface.target")}{/if}
            {/snippet}
            {#snippet field(idx: number, field: string)}
                {#if valueData[service.key] && valueData[service.key][idx]}
                    {#if field == "Target"}
                        <DomainNameInput
                            id={"target-" + service.key + idx.toString()}
                            origin={origin.domain}
                            {readonly}
                            bind:value={valueData[service.key][idx].Target}
                        />
                    {:else}
                        <RawInput
                            edit
                            index={service.key + idx.toString()}
                            specs={{
                                id: field,
                                type: "uint16",
                            }}
                            bind:value={valueData[service.key][idx][field]}
                        />
                    {/if}
                {/if}
            {/snippet}
        </TableRecords>
    </div>
{/each}
