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
    import type { Domain } from "$lib/model/domain";
    import type { AbstractOriginBody } from "$lib/services_bodies";
    import { getRrtype, newRR, type dnsTypeSOA } from "$lib/dns_rr";
    import SOA from "$lib/components/records/SOA.svelte";
    import TableRecords from "$lib/components/records/TableRecords.svelte";
    import DomainNameInput from "$lib/components/inputs/DomainName.svelte";

    interface Props {
        dn: string;
        origin: Domain;
        value: AbstractOriginBody;
    }

    let { dn, origin, value = $bindable() }: Props = $props();

    // A standalone generator starts with an empty body. Initialize only the
    // missing records before binding them to children with default values.
    if (!value.soa) value.soa = newRR("", getRrtype("SOA")) as dnsTypeSOA;
    if (value.ns === undefined) value.ns = [];
</script>

<div>
    <h4 class="text-primary pb-1 border-bottom border-1">{$t("interface.start-of-authority-soa-record")}</h4>
    <SOA class="mt-3" origin={origin.domain} bind:value={value["soa"]} />
</div>
<hr />
<div>
    <h4 class="text-primary pb-1 border-bottom border-1">{$t("interface.zone-s-name-servers-ns-records")}</h4>
    <TableRecords class="mt-3" {dn} edit bind:rrs={value["ns"]} rrtype="NS">
        {#snippet header(field: string)}
            {#if field == "Ns"}{$t("interface.name-servers")}{/if}
        {/snippet}
        {#snippet field(idx: number, field: string)}
            {#if value["ns"] && value["ns"][idx]}
                <DomainNameInput
                    id={"ns-" + idx}
                    origin={origin.domain}
                    bind:value={(value["ns"][idx] as Record<string, any>)[field]}
                />
            {/if}
        {/snippet}
    </TableRecords>
</div>
