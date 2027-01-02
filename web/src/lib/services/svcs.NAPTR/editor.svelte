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
    import BasicInput from "$lib/components/inputs/basic.svelte";
    import DomainNameInput from "$lib/components/inputs/DomainName.svelte";
    import type { Domain } from "$lib/model/domain";
    import type { SvcsNAPTRBody } from "$lib/services_bodies";
    import { getRrtype, newRR } from "$lib/dns_rr";

    interface Props {
        dn: string;
        origin: Domain;
        readonly?: boolean;
        value: SvcsNAPTRBody;
    }

    let { dn, origin, readonly = false, value = $bindable() }: Props = $props();

    // Initialize NAPTR record if needed
    if (!value["naptr"]) {
        value["naptr"] = newRR("", getRrtype("NAPTR")) as import("$lib/dns_rr").dnsTypeNAPTR;
    }
</script>

<div>
    <BasicInput
        class="mt-3"
        edit
        index="order"
        specs={{
            id: "order",
            label: $t("interface.order"),
            description: $t("interface.order-in-which-naptr-records-are-processed"),
            type: "uint16",
        }}
        bind:value={value["naptr"]!.Order}
    />

    <BasicInput
        edit
        index="preference"
        specs={{
            id: "preference",
            label: $t("interface.preference-2"),
            description: $t("interface.preference-for-records-with-the-same-order"),
            type: "uint16",
        }}
        bind:value={value["naptr"]!.Preference}
    />

    <BasicInput
        edit
        index="flags"
        specs={{
            id: "flags",
            label: $t("interface.flags-2"),
            description: $t("interface.control-aspects-of-the-rewriting-and-interpretation"),
            type: "string",
            placeholder: "S, A, U, P",
        }}
        bind:value={value["naptr"]!.Flags}
    />

    <BasicInput
        edit
        index="service"
        specs={{
            id: "service",
            label: $t("interface.service-2"),
            description: $t("interface.service-parameters"),
            type: "string",
            placeholder: "E2U+sip",
        }}
        bind:value={value["naptr"]!.Service}
    />

    <BasicInput
        edit
        index="regexp"
        specs={{
            id: "regexp",
            label: $t("interface.regular-expression"),
            description: $t("interface.substitution-expression-applied-to-the-original-string"),
            type: "string",
        }}
        bind:value={value["naptr"]!.Regexp}
    />

    <BasicInput
        edit
        index="replacement"
        specs={{
            id: "replacement",
            label: $t("interface.replacement"),
            description: $t("interface.next-domain-name-to-query"),
            type: "string",
            placeholder: "example.com.",
        }}
        bind:value={value["naptr"]!.Replacement}
    >
        <DomainNameInput
            id="spec-replacement-replacement"
            origin={origin.domain}
            placeholder="example.com."
            bind:value={value["naptr"]!.Replacement}
        />
    </BasicInput>
</div>
