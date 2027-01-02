<!--
     This file is part of the happyDomain (R) project.
     Copyright (c) 2022-2024 happyDomain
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
    import { untrack } from "svelte";

    import { Button, FormGroup, Icon, Input } from "@sveltestrap/sveltestrap";

    import type { Domain } from "$lib/model/domain";
    import type { SvcsDMARCBody } from "$lib/services_bodies";
    import BasicInput from "$lib/components/inputs/basic.svelte";
    import { getRrtype, newRR } from "$lib/dns_rr";
    import { t } from "$lib/translations";
    import { parseDMARC, stringifyDMARC } from "./model";

    interface Props {
        dn: string;
        origin: Domain;
        value: SvcsDMARCBody;
    }

    let { dn, origin, value = $bindable() }: Props = $props();

    if (!value["txt"]) {
        value["txt"] = newRR(
            untrack(() => dn),
            getRrtype("TXT"),
        ) as any;
    }

    let val = $state(parseDMARC(value["txt"]?.Txt || ""));

    $effect(() => {
        value["txt"]!.Txt = stringifyDMARC(val, value["txt"]?.Txt || "");
    });

</script>

<div>
    <h4 class="text-primary pb-1 border-bottom border-1">
        {$t("interface.domain-based-message-authentication-reporting-and-conformance")}
    </h4>
    <form id="addSvcForm">
        <BasicInput
            edit
            index="v"
            specs={{
                id: "v",
                label: $t("interface.version"),
                placeholder: "DMARCv1",
                type: "string",
                description: $t("interface.defines-the-version-of-dmarc-to-use"),
            }}
            bind:value={val.v}
        />

        <BasicInput
            edit
            index="p"
            specs={{
                id: "p",
                label: $t("interface.requested-mail-receiver-policy"),
                type: "string",
                description: $t("interface.indicates-the-policy-to-be-enacted-by-the-receiver"),
                choices: ["none", "quarantine", "reject"],
                default: "none",
            }}
            bind:value={val.p}
        />

        <BasicInput
            edit
            index="sp"
            specs={{
                id: "sp",
                label: $t("interface.requested-mail-receiver-policy-for-all-subdomains"),
                type: "string",
                description:
                    $t("interface.indicates-the-policy-to-be-enacted-by-the-receiver-when-it-receives-mail-for-a-subdomain"),
                choices: ["none", "quarantine", "reject"],
                default: "none",
            }}
            bind:value={val.sp}
        />

        <h4 class="mt-1 text-primary pb-1 border-bottom border-1">
            RUA <small class="text-muted">{$t("interface.addresses-for-aggregate-feedback")}</small>
        </h4>
        <table class="table table-striped table-hover">
            <thead>
                <tr>
                    <th>RUA</th>
                </tr>
            </thead>
            <tbody>
                {#if val.rua && val.rua.length}
                    {#each val.rua as _rua, idx}
                        <tr>
                            <td>
                                <Input type="text" bsSize="sm" bind:value={val.rua[idx]} />
                            </td>
                            <td>
                                <Button
                                    type="button"
                                    color="danger"
                                    outline
                                    size="sm"
                                    onclick={() => val.rua.splice(idx, 1)}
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
                            onclick={() => val.rua.push("")}
                        >
                            <Icon name="plus" />
                            {$t("common.new-row")}
                        </Button>
                    </td>
                </tr>
            </tfoot>
        </table>

        <h4 class="mt-1 text-primary pb-1 border-bottom border-1">
            RUF <small class="text-muted">{$t("interface.addresses-for-message-specific-failure-information")}</small>
        </h4>

        <table class="table table-striped table-hover">
            <thead>
                <tr>
                    <th>RUF</th>
                </tr>
            </thead>
            <tbody>
                {#if val.ruf && val.ruf.length}
                    {#each val.ruf as _ruf, idx}
                        <tr>
                            <td>
                                <Input type="text" bsSize="sm" bind:value={val.ruf[idx]} />
                            </td>
                            <td>
                                <Button
                                    type="button"
                                    color="danger"
                                    outline
                                    size="sm"
                                    onclick={() => val.ruf.splice(idx, 1)}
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
                            onclick={() => val.ruf.push("")}
                        >
                            <Icon name="plus" />
                            {$t("common.new-row")}
                        </Button>
                    </td>
                </tr>
            </tfoot>
        </table>

        <FormGroup>
            <Input
                id="adkim"
                type="checkbox"
                label={$t("interface.strict-dkim-alignment")}
                checked={val.adkim == "s"}
                on:change={() => (val.adkim = val.adkim == "s" ? "r" : "s")}
            />
        </FormGroup>

        <FormGroup>
            <Input
                id="aspf"
                type="checkbox"
                label={$t("interface.strict-spf-alignment")}
                checked={val.aspf == "s"}
                on:change={() => (val.aspf = val.aspf == "s" ? "r" : "s")}
            />
        </FormGroup>

        <BasicInput
            edit
            index="ri"
            specs={{
                id: "ri",
                label: $t("interface.interval-between-aggregate-reports"),
                type: "time.Duration",
            }}
            bind:value={val.ri}
        />

        <h4 class="mt-1 text-primary pb-1 border-bottom border-1">{$t("interface.failure-reporting-options")}</h4>
        <table class="table table-striped table-hover">
            <thead>
                <tr>
                    <th>{$t("interface.failure-reporting-options")}</th>
                </tr>
            </thead>
            <tbody>
                {#if val.fo && val.fo.length}
                    {#each val.fo as _fo, idx}
                        <tr>
                            <td>
                                <Input type="text" bsSize="sm" bind:value={val.fo[idx]} />
                            </td>
                            <td>
                                <Button
                                    type="button"
                                    color="danger"
                                    outline
                                    size="sm"
                                    onclick={() => val.fo.splice(idx, 1)}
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
                            onclick={() => val.fo.push("")}
                        >
                            <Icon name="plus" />
                            {$t("common.new-row")}
                        </Button>
                    </td>
                </tr>
            </tfoot>
        </table>

        <h4 class="mt-1 text-primary pb-1 border-bottom border-1">{$t("interface.format-of-the-failure-reports")}</h4>
        <table class="table table-striped table-hover">
            <thead>
                <tr>
                    <th>{$t("interface.format-of-the-failure-reports")}</th>
                </tr>
            </thead>
            <tbody>
                {#if val.rf && val.rf.length}
                    {#each val.rf as _rf, idx}
                        <tr>
                            <td>
                                <Input type="text" bsSize="sm" bind:value={val.rf[idx]} />
                            </td>
                            <td>
                                <Button
                                    type="button"
                                    color="danger"
                                    outline
                                    size="sm"
                                    onclick={() => val.rf.splice(idx, 1)}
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
                            onclick={() => val.rf.push("")}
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
            index="pct"
            specs={{
                id: "pct",
                label: $t("interface.policy-applies-on"),
                placeholder: "100",
                type: "number",
                description: $t("interface.percentage-of-messages-to-which-the-dmarc-policy-is-to-be-applied"),
            }}
            bind:value={val.pct}
        />
    </form>
</div>
