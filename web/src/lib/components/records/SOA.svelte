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
    import type { ClassValue } from "svelte/elements";

    import BasicInput from "$lib/components/inputs/basic.svelte";
    import DomainNameInput from "$lib/components/inputs/DomainName.svelte";
    import MboxInput from "$lib/components/inputs/Mbox.svelte";
    import type { dnsTypeSOA } from "$lib/dns_rr";

    interface Props {
        class?: ClassValue;
        // Origin of the zone, the names of the record being relative to it.
        origin: string;
        value?: dnsTypeSOA;
    }

    let { class: className, origin, value = $bindable({} as dnsTypeSOA) }: Props = $props();
</script>

<div class={className}>
    <BasicInput
        edit
        index="soa_mname"
        specs={{
              id: "mname",
              label: $t("interface.name-server-2"),
              placeholder: "ns0",
              type: "string",
              description: $t("interface.the-domain-name-of-the-name-server-that-was-the-original-or-primary-source-of-data-for-thi"),
              }}
        bind:value={value.Ns}
    >
        <DomainNameInput id="spec-soa_mname-mname" {origin} placeholder="ns0" bind:value={value.Ns} />
    </BasicInput>

    <BasicInput
        edit
        index="soa_rname"
        specs={{
              id: "rname",
              label: $t("interface.contact-email"),
              placeholder: "dnsmaster",
              type: "string",
              description: $t("interface.the-e-mail-address-of-the-person-responsible-for-this-zone"),
              }}
        bind:value={value.Mbox}
    >
        <MboxInput id="spec-soa_rname-rname" {origin} placeholder="dnsmaster" bind:value={value.Mbox} />
    </BasicInput>

    <BasicInput
        edit
        index="soa_serial"
        specs={{
              id: "serial",
              label: $t("interface.zone-serial"),
              placeholder: "2147483647",
              type: "uint32",
              description: $t("interface.the-unsigned-32-bit-version-number-of-the-original-copy-of-the-zone-zone-transfers-preserv"),
              }}
        bind:value={value.Serial}
    />

    <BasicInput
        edit
        index="soa_refresh"
        specs={{
              id: "refresh",
              label: $t("interface.slave-refresh-time"),
              placeholder: "",
              type: "time.Duration",
              description: $t("interface.the-time-interval-before-the-zone-should-be-refreshed-by-name-servers-other-than-the-prima"),
              }}
        bind:value={value.Refresh}
    />

    <BasicInput
        edit
        index="soa_retry"
        specs={{
              id: "retry",
              label: $t("interface.retry-interval-on-failed-refresh"),
              placeholder: "",
              type: "time.Duration",
              description: $t("interface.the-time-interval-that-should-elapse-before-a-failed-refresh-should-be-retried-by-a-slave-"),
              }}
        bind:value={value.Retry}
    />

    <BasicInput
        edit
        index="soa_expire"
        specs={{
              id: "expire",
              label: $t("interface.authoritative-expiry"),
              placeholder: "",
              type: "time.Duration",
              description: $t("interface.time-value-that-specifies-the-upper-limit-on-the-time-interval-that-can-elapse-before-the-"),
              }}
        bind:value={value.Expire}
    />

    <BasicInput
        edit
        index="soa_nxttl"
        specs={{
              id: "nxttl",
              label: $t("interface.negative-caching-time"),
              placeholder: "",
              type: "time.Duration",
              description: $t("interface.maximal-time-a-resolver-should-cache-a-negative-authoritative-answer-such-as-nxdomain"),
              }}
        bind:value={value.Minttl}
    />
</div>
