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
    import { Button, Icon, Input } from "@sveltestrap/sveltestrap";

    import type { Domain } from "$lib/model/domain";
    import type { SvcsDKIMRecordBody } from "$lib/services_bodies";
    import BasicInput from "$lib/components/inputs/basic.svelte";
    import { newRR, getRrtype } from "$lib/dns_rr";
    import { t } from "$lib/translations";
    import { parseDKIM, stringifyDKIM } from "./model.svelte";

    interface Props {
        dn: string;
        origin: Domain;
        value: SvcsDKIMRecordBody;
    }

    let { dn, origin, value = $bindable() }: Props = $props();

    if (!value["txt"]) {
        value["txt"] = newRR("._domainkey", getRrtype("TXT")) as any;
    }

    let val = $state(parseDKIM(value["txt"]!.Txt || ""));
    let selector = $state(value["txt"]!.Hdr?.Name?.replace("._domainkey", "") || "");

    $effect(() => {
        const txt = value["txt"]!;
        txt.Txt = stringifyDKIM(val, txt.Txt || "");
        if (txt.Hdr) {
            txt.Hdr.Name = selector + "._domainkey";
        }
    });

</script>

<div>
    <h4 class="text-primary pb-1 border-bottom border-1">{$t("interface.domainkeys-identified-mail")}</h4>

    <form id="addSvcForm">
        <BasicInput
            edit
            index="v"
            specs={{
                id: "v",
                label: $t("interface.version"),
                placeholder: "DKIM1",
                type: "string",
                description: $t("interface.defines-the-version-of-dkim-to-use"),
            }}
            bind:value={val.v}
        />

        <BasicInput
            edit
            index="selector"
            specs={{
                id: "selector",
                label: $t("interface.selector-2"),
                placeholder: "mail",
                type: "string",
                description: $t("interface.name-of-the-key"),
            }}
            bind:value={selector}
        />

        <h4 class="mt-1 text-primary pb-1 border-bottom border-1">{$t("interface.hash-algorithms")}</h4>
        <table class="table table-striped table-hover">
            <thead>
                <tr>
                    <th>{$t("interface.hash-algorithms")}</th>
                </tr>
            </thead>
            <tbody>
                {#if val.h && val.h.length}
                    {#each val.h as _rua, idx}
                        <tr>
                            <td>
                                <Input bsSize="sm" bind:value={val.h[idx]} />
                            </td>
                            <td>
                                <Button
                                    type="button"
                                    color="danger"
                                    outline
                                    size="sm"
                                    onclick={() => {
                                        if (val.h) val.h.splice(idx, 1);
                                    }}
                                >
                                    <Icon name="trash" />
                                </Button>
                            </td>
                        </tr>
                    {/each}
                {:else}
                    <tr>
                        <td colspan={2} class="fst-italic text-center">
                            {$t("common.no-content")}
                        </td>
                    </tr>
                {/if}
            </tbody>
            <tfoot>
                <tr>
                    <td colspan="1">
                        <Button
                            type="button"
                            color="primary"
                            outline
                            size="sm"
                            onclick={() => {
                                if (!val.h) val.h = [];
                                val.h.push("");
                            }}
                        >
                            <Icon name="plus" />
                            {$t("common.new-row")}
                        </Button>
                    </td>
                </tr>
            </tfoot>
        </table>

        <BasicInput
            edit
            index="k"
            specs={{
                id: "k",
                label: $t("interface.key-type"),
                choices: ["rsa", "ed25519"],
                type: "string",
            }}
            bind:value={val.k}
        />

        <BasicInput
            edit
            index="n"
            specs={{
                id: "n",
                label: $t("interface.notes"),
                type: "string",
                description: $t("interface.notes-intended-for-a-foreign-postmaster"),
            }}
            bind:value={val.n}
        />

        <BasicInput
            edit
            index="p"
            specs={{
                id: "p",
                label: $t("interface.public-key"),
                type: "string",
            }}
            bind:value={val.p}
        />

        <table class="table table-striped table-hover">
            <thead>
                <tr>
                    <th>{$t("interface.service-types")}</th>
                </tr>
            </thead>
            <tbody>
                {#if val.s && val.s.length}
                    {#each val.s as _rua, idx}
                        <tr>
                            <td>
                                <Input bsSize="sm" bind:value={val.s[idx]} />
                            </td>
                            <td>
                                <Button
                                    type="button"
                                    color="danger"
                                    outline
                                    size="sm"
                                    onclick={() => {
                                        if (val.s) val.s.splice(idx, 1);
                                    }}
                                >
                                    <Icon name="trash" />
                                </Button>
                            </td>
                        </tr>
                    {/each}
                {:else}
                    <tr>
                        <td colspan={2} class="fst-italic text-center">
                            {$t("common.no-content")}
                        </td>
                    </tr>
                {/if}
            </tbody>
            <tfoot>
                <tr>
                    <td colspan="1">
                        <Button
                            type="button"
                            color="primary"
                            outline
                            size="sm"
                            onclick={() => {
                                if (!val.s) val.s = [];
                                val.s.push("");
                            }}
                        >
                            <Icon name="plus" />
                            {$t("common.new-row")}
                        </Button>
                    </td>
                </tr>
            </tfoot>
        </table>

        <table class="table table-striped table-hover">
            <thead>
                <tr>
                    <th>{$t("interface.flags")}</th>
                </tr>
            </thead>
            <tbody>
                {#if val.t && val.t.length}
                    {#each val.t as _rua, idx}
                        <tr>
                            <td>
                                <Input bsSize="sm" bind:value={val.t[idx]} />
                            </td>
                            <td>
                                <Button
                                    type="button"
                                    color="danger"
                                    outline
                                    size="sm"
                                    onclick={() => {
                                        if (val.t) val.t.splice(idx, 1);
                                    }}
                                >
                                    <Icon name="trash" />
                                </Button>
                            </td>
                        </tr>
                    {/each}
                {:else}
                    <tr>
                        <td colspan={2} class="fst-italic text-center">
                            {$t("common.no-content")}
                        </td>
                    </tr>
                {/if}
            </tbody>
            <tfoot>
                <tr>
                    <td colspan="1">
                        <Button
                            type="button"
                            color="primary"
                            outline
                            size="sm"
                            onclick={() => {
                                if (!val.t) val.t = [];
                                val.t.push("");
                            }}
                        >
                            <Icon name="plus" />
                            {$t("common.new-row")}
                        </Button>
                    </td>
                </tr>
            </tfoot>
        </table>
    </form>
</div>
