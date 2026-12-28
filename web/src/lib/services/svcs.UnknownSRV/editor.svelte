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
    import BasicInput from "$lib/components/inputs/basic.svelte";
    import type { Domain } from "$lib/model/domain";
    import type { SvcsUnknownSRVBody } from "$lib/services_bodies";
    import type { dnsTypeSRV, dnsRR } from "$lib/dns_rr";

    interface Props {
        dn: string;
        origin: Domain;
        readonly?: boolean;
        value: SvcsUnknownSRVBody;
    }

    let { dn, origin, readonly = false, value = $bindable() }: Props = $props();

    // Initialize srv array if needed (treat as array despite type definition)
    if (!value["srv"]) {
        value["srv"] = [] as any;
    }

    // Type-safe accessor for srv as array
    const srvArray = $derived(value["srv"] as any as Array<dnsTypeSRV>);

    // One-time extract of service name and protocol from first SRV record's name
    const initialMatch = (value["srv"] as any as Array<dnsTypeSRV>)?.[0]?.Hdr?.Name?.match(
        /^_([^.]+)\._([^.]+)/,
    );
    let serviceName = $state<string>(initialMatch?.[1] ?? "http");
    let protocol = $state<string>(initialMatch?.[2] ?? "tcp");

    // Construct the full DN with service and protocol prefix
    let fullDn = $derived(`_${serviceName}._${protocol}`);

    // Sync the DN to all SRV records
    $effect(() => {
        if (srvArray) {
            for (const record of srvArray) {
                if (record?.Hdr) {
                    record.Hdr.Name = fullDn;
                }
            }
        }
    });
</script>

<div>
    <BasicInput
        edit
        index="service"
        specs={{
            id: "service",
            label: $t("interface.service-name"),
            description: $t("interface.the-symbolic-name-of-the-desired-service"),
            type: "string",
            placeholder: "http",
        }}
        bind:value={serviceName}
    />

    <BasicInput
        edit
        index="protocol"
        specs={{
            id: "protocol",
            label: $t("interface.protocol-2"),
            description: $t("interface.protocol-used-to-establish-the-connection"),
            type: "string",
            choices: ["tcp", "udp"],
        }}
        bind:value={protocol}
    />

    <TableRecords
        class="mt-3"
        dn={fullDn}
        edit
        bind:rrs={value["srv"] as any as dnsRR[]}
        rrtype="SRV"
    >
        {#snippet header(field: string)}
            {#if field == "Priority"}{$t("interface.priority")}{:else if field == "Weight"}{$t("interface.weight")}{:else if field == "Port"}{$t("interface.port")}{:else if field == "Target"}{$t("interface.target")}{/if}
        {/snippet}
        {#snippet field(idx: number, field: string)}
            {#if srvArray && srvArray[idx]}
                {#if field == "Target"}
                    <DomainNameInput
                        id={"target-" + idx.toString()}
                        origin={origin.domain}
                        {readonly}
                        bind:value={srvArray[idx].Target}
                    />
                {:else}
                    <RawInput
                        edit
                        index={idx.toString()}
                        specs={{
                              id: field,
                              type: "uint16",
                        }}
                        bind:value={srvArray[idx][field as keyof dnsTypeSRV]}
                    />
                {/if}
            {/if}
        {/snippet}
    </TableRecords>
</div>
