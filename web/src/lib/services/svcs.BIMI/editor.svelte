<!--
     This file is part of the happyDomain (R) project.
     Copyright (c) 2022-2026 happyDomain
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
    import { FormGroup, Input } from "@sveltestrap/sveltestrap";

    import type { Domain } from "$lib/model/domain";
    import type { SvcsBIMIBody } from "$lib/services_bodies";
    import BasicInput from "$lib/components/inputs/basic.svelte";
        import { getRrtype, newRR } from "$lib/dns_rr";
    import {
        isBIMIDeclination,
        parseBIMI,
        stringifyBIMI,
        stringifyBIMIDeclination,
    } from "./model";

    interface Props {
        dn: string;
        origin: Domain;
        value: SvcsBIMIBody;
    }

    let { dn, origin, value = $bindable() }: Props = $props();

    if (!value["txt"]) {
        value["txt"] = newRR("default._bimi", getRrtype("TXT")) as any;
    }

    let initialTxt = value["txt"]!.Txt || "";
    let val = $state(parseBIMI(initialTxt));
    let selector = $state(
        value["txt"]!.Hdr?.Name?.replace("._bimi", "") || "default",
    );
    let decline = $state(isBIMIDeclination(initialTxt));

    $effect(() => {
        const txt = value["txt"]!;
        if (decline) {
            txt.Txt = stringifyBIMIDeclination(val.v || "BIMI1");
        } else {
            txt.Txt = stringifyBIMI(val, txt.Txt || "");
        }
        if (txt.Hdr) {
            txt.Hdr.Name = selector + "._bimi";
        }
    });

</script>

<div>
    <h4 class="text-primary pb-1 border-bottom border-1">{$t("interface.brand-indicators-for-message-identification")}</h4>

    <form id="addSvcForm">
        <BasicInput
            edit
            index="v"
            specs={{
                id: "v",
                label: $t("interface.version"),
                placeholder: "BIMI1",
                type: "string",
                description: $t("interface.defines-the-version-of-bimi-to-use"),
            }}
            bind:value={val.v}
        />

        <BasicInput
            edit
            index="selector"
            specs={{
                id: "selector",
                label: $t("interface.selector-2"),
                placeholder: "default",
                type: "string",
                description: $t("interface.name-of-the-bimi-record-use-default-unless-you-publish-multiple-logos"),
            }}
            bind:value={selector}
        />

        <FormGroup>
            <Input
                id="bimi-decline"
                type="checkbox"
                label={$t("interface.decline-to-participate-in-bimi")}
                bind:checked={decline}
            />
            <small class="form-text text-muted">
                {$t("interface.publishes-an-explicit-empty-record-so-receivers-know-your-domain-has-chosen-not-to-partici")}
            </small>
        </FormGroup>

        {#if !decline}
            <BasicInput
                edit
                index="l"
                specs={{
                    id: "l",
                    label: $t("interface.logo"),
                    placeholder: "https://example.com/logo.svg",
                    type: "string",
                    description: $t("interface.https-url-of-the-svg-tiny-portable-secure-logo"),
                }}
                bind:value={val.l}
            />

            <BasicInput
                edit
                index="a"
                specs={{
                    id: "a",
                    label: $t("interface.authority"),
                    placeholder: "https://example.com/vmc.pem",
                    type: "string",
                    description: $t("interface.https-url-of-the-verified-mark-certificate-pem-required-by-gmail-and-yahoo"),
                }}
                bind:value={val.a}
            />

            <BasicInput
                edit
                index="e"
                specs={{
                    id: "e",
                    label: $t("interface.evidence"),
                    placeholder: "https://example.com/evidence",
                    type: "string",
                    description: $t("interface.https-url-of-an-evidence-document-optional"),
                }}
                bind:value={val.e}
            />
        {/if}
    </form>
</div>
