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

<script module lang="ts">
    import type { dnsRR } from "$lib/dns_rr";

    export const controls = {
        Open(_record: dnsRR | null, _dn: string) { },
    };
</script>

<script lang="ts">
    
    import {
        Button,
        Icon,
        ModalBody,
        ModalFooter,
        ModalHeader,
        Spinner,
    } from "@sveltestrap/sveltestrap";

    import Modal from "$lib/components/Modal.svelte";

    import RecordEditor from "$lib/components/records/Editor.svelte";
    import { useZoneEditor } from "$lib/components/zones/editor";
    import { showChangedZone } from "$lib/components/zones/serviceActions";
    import type { Domain } from "$lib/model/domain";
    import type { Zone } from "$lib/model/zone";
    import { isReadOnlyProvider, providers_idx } from "$lib/stores/providers";
    import { notifyZoneDerived, zoneWasForked } from "$lib/stores/zonefeedback";
    import { emptyRR } from "$lib/dns";
    import { t } from "$lib/translations";


    const toggle = () => (isOpen = !isOpen);

    interface Props {
        isOpen?: boolean;
        origin: Domain;
        zone: Zone;
    }

    let { isOpen = $bindable(false), origin, zone }: Props = $props();

    const editor = useZoneEditor(() => origin);

    let readOnly = $derived(editor.readOnly || isReadOnlyProvider($providers_idx, origin.id_provider));

    let dn: string = $state("");
    let record: dnsRR | undefined = $state(undefined);
    let initialrecord: dnsRR | undefined = $state(undefined);

    let addRecordInProgress = $state(false);
    let deleteRecordInProgress = $state(false);

    // Closes the modal and shows the zone the change answered with, which is
    // a new one when the edited zone was already committed or published.
    function recordChanged(z: Zone): Promise<void> {
        toggle();
        if (zoneWasForked(zone, z)) notifyZoneDerived();
        return showChangedZone(editor, zone, z);
    }

    function deleteRecord() {
        if (!record) return;
        deleteRecordInProgress = true;
        editor.deleteRecord(zone.id, dn, record).then(
            (z: Zone) => {
                deleteRecordInProgress = false;
                return recordChanged(z);
            },
            (err: Error) => {
                deleteRecordInProgress = false;
                throw err;
            },
        );
    }

    function submitRecordForm(e: SubmitEvent) {
        e.preventDefault();

        if (!record || readOnly) return;

        addRecordInProgress = true;

        let promise: Promise<Zone>;
        if (initialrecord) {
            promise = editor.updateRecord(zone.id, dn, record, initialrecord);
        } else {
            promise = editor.addRecord(zone.id, dn, record);
        }

        promise.then(
            (z: Zone) => {
                addRecordInProgress = false;
                return recordChanged(z);
            },
            (err: Error) => {
                addRecordInProgress = false;
                throw err;
            },
        );
    }

    function Open(r: dnsRR, d: string): void {
        if (r) {
            initialrecord = JSON.parse(JSON.stringify(r));
            record = r;
        } else {
            initialrecord = undefined;
            record = emptyRR();
            record.Hdr.Rrtype = 1;
        }
        dn = d;
        isOpen = true;
    }

    controls.Open = Open;
</script>

{#if record}
    <Modal {isOpen} scrollable size="lg" {toggle}>
        <ModalHeader {toggle}>
            {#if initialrecord}
                {$t("records.update")}
            {:else}
                <!-- eslint-disable-next-line svelte/no-at-html-tags -- Translations ship with the app; interpolated values are literals or escaped -->
                {@html $t("records.form-new", {
                    domain: `<span class="font-monospace">${escape(origin.domain)}</span>`,
                })}
            {/if}
        </ModalHeader>
        <ModalBody>
            <form id="addRRForm" onsubmit={submitRecordForm}>
                <RecordEditor
                    bind:dn={dn}
                    {origin}
                    bind:record={record}
                />
            </form>
        </ModalBody>
        <ModalFooter>
            <div class="ms-auto"></div>
            {#if initialrecord && !readOnly}
                <Button
                    color="danger"
                    disabled={addRecordInProgress ||
                        deleteRecordInProgress ||
                        record.Hdr.Rrtype == 6}
                    title={$t("records.delete")}
                    on:click={deleteRecord}
                >
                    {#if deleteRecordInProgress}
                        <Spinner size="sm" />
                    {:else}
                        <Icon name="trash" />
                    {/if}
                </Button>
            {/if}
            <Button color="secondary" on:click={toggle}>
                {$t("common.cancel")}
            </Button>
            {#if readOnly}
                <!-- Nothing can be saved: Cancel is the only way out. -->
            {:else if initialrecord}
                <Button
                    disabled={addRecordInProgress || deleteRecordInProgress}
                    form="addRRForm"
                    type="submit"
                    color="success"
                >
                    {#if addRecordInProgress}
                        <Spinner size="sm" />
                    {/if}
                    {$t("records.update")}
                </Button>
            {:else}
                <Button form="addRRForm" type="submit" color="primary">
                    {$t("records.add")}
                </Button>
            {/if}
        </ModalFooter>
    </Modal>
{/if}
