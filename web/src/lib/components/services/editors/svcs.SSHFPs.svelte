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
    import { t } from "$lib/translations";
    import type { Domain } from "$lib/model/domain";
    import { getRrtype, newRR, type dnsResource, type dnsTypeSSHFP } from "$lib/dns_rr";

    interface Props {
        dn: string;
        origin: Domain;
        readonly?: boolean;
        value: dnsResource;
    }

    let { dn, origin, readonly = false, value = $bindable({}) }: Props = $props();
    const type = "svcs.SSHFPs";

    // The service body holds its records under "SSHFP", which dnsResource
    // does not know about.
    const body = value as Record<string, unknown>;
    if (!body["SSHFP"]) {
        body["SSHFP"] = [];
    }

    // Read back through the body on each access: the state proxy hands out the
    // reactive array, which a plain assignment expression would not.
    const getSSHFPArray = (): dnsTypeSSHFP[] => body["SSHFP"] as dnsTypeSSHFP[];

    function addSSHFP() {
        getSSHFPArray().push({
            ...(newRR("", getRrtype("SSHFP")) as dnsTypeSSHFP),
            Algorithm: 1,
            Type: 1,
        });
    }

    function deleteSSHFP(idx: number) {
        const sshfpArray = getSSHFPArray();
        if (sshfpArray) {
            sshfpArray.splice(idx, 1);
        }
    }
</script>

<table class="table table-striped table-hover">
    <thead>
        <tr>
            <th>Algorithm</th>
            <th>Type</th>
            <th>Fingerprint</th>
            <th></th>
        </tr>
    </thead>
    <tbody>
        {#if getSSHFPArray() && getSSHFPArray().length}
            {@const sshfpArray = getSSHFPArray()}
            {#each sshfpArray as sshfp, idx}
                <tr>
                    <td>
                        <Input type="number" bsSize="sm" bind:value={sshfpArray[idx].Algorithm} />
                    </td>
                    <td>
                        <Input type="number" bsSize="sm" bind:value={sshfpArray[idx].Type} />
                    </td>
                    <td>
                        <Input bsSize="sm" bind:value={sshfpArray[idx].FingerPrint} />
                    </td>
                    <td>
                        <Button
                            type="button"
                            color="danger"
                            outline
                            size="sm"
                            onclick={() => deleteSSHFP(idx)}
                        >
                            <Icon name="trash" />
                        </Button>
                    </td>
                </tr>
            {/each}
        {/if}
    </tbody>
    <tfoot>
        <tr>
            <td colspan="4">
                <Button
                    type="button"
                    color="primary"
                    outline
                    size="sm"
                    onclick={addSSHFP}
                >
                    <Icon name="plus" />
                    {$t("common.new-row")}
                </Button>
            </td>
        </tr>
    </tfoot>
</table>
