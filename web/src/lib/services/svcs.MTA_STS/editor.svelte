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
    import { untrack } from "svelte";

    import type { Domain } from "$lib/model/domain";
    import type { SvcsMTASTSBody } from "$lib/services_bodies";
    import BasicInput from "$lib/components/inputs/basic.svelte";
    import { getRrtype, newRR } from "$lib/dns_rr";
    import { parseMTASTS, stringifyMTASTS } from "./model";

    interface Props {
        dn: string;
        origin: Domain;
        value: SvcsMTASTSBody;
    }

    let { dn, origin, value = $bindable() }: Props = $props();

    if (!value["txt"]) {
        value["txt"] = newRR(
            untrack(() => dn),
            getRrtype("TXT"),
        ) as any;
    }

    let val = $state(parseMTASTS(value["txt"]?.Txt || ""));

    $effect(() => {
        value["txt"]!.Txt = stringifyMTASTS(val, value["txt"]?.Txt || "");
    });

</script>

<div>
    <h4 class="text-primary pb-1 border-bottom border-1">{$t("interface.mta-strict-transport-security")}</h4>
    <BasicInput
        edit
        index="v"
        specs={{
            id: "v",
            label: $t("interface.version"),
            placeholder: "STSv1",
            type: "string",
            description: $t("interface.defines-the-version-of-sts-to-use"),
        }}
        bind:value={val.v}
    />

    <BasicInput
        edit
        index="id"
        specs={{
            id: "id",
            label: $t("interface.policy-identifier"),
            placeholder: "20160831085700Z",
            type: "string",
            description: $t("interface.a-short-string-used-to-track-policy-updates"),
        }}
        bind:value={val.id}
    />
</div>
