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
    import { Alert } from "@sveltestrap/sveltestrap";

    import BasicInput from "$lib/components/inputs/basic.svelte";
    import type { Domain } from "$lib/model/domain";
    import type { AbstractOpenPGPBody } from "$lib/services_bodies";
    import { domainJoin } from "$lib/dns";
    import type { dnsTypeOPENPGPKEY } from "$lib/dns_rr";
    import { getRrtype, newRR } from "$lib/dns_rr";
    import { t } from "$lib/translations";
    import { createEmailIdentifierHasher } from "$lib/utils/email_identifier.svelte";

    interface Props {
        dn: string;
        origin: Domain;
        readonly?: boolean;
        value: AbstractOpenPGPBody;
    }

    let { dn, origin, readonly = false, value = $bindable() }: Props = $props();

    // Initialize OPENPGPKEY record if needed
    if (!value.openpgpkey) {
        value.openpgpkey = newRR("", getRrtype("OPENPGPKEY")) as dnsTypeOPENPGPKEY;
    }

    // Initialize username if not set
    if (value.username === undefined) {
        value.username = "";
    }

    // Initial name hash: extract from existing Hdr.Name if present, else empty
    function initialNameHash(): string {
        const existing = value["openpgpkey"]?.Hdr?.Name;
        if (!value["username"] && existing) {
            const parts = existing.split("._openpgpkey");
            if (parts.length > 0 && parts[0]) {
                return parts[0];
            }
        }
        return "";
    }

    const hasher = createEmailIdentifierHasher(
        () => value["username"],
        () => origin.id,
        initialNameHash(),
        value["username"] ?? "",
    );

    // When the name hash changes, update the domain name. A hash that had to be
    // dropped takes the owner name with it: keeping the old one would publish a
    // prefix that contradicts the username, which the backend rejects.
    $effect(() => {
        const hdr = value["openpgpkey"]?.Hdr;
        if (!hdr) return;

        if (hasher.hash) {
            hdr.Name = domainJoin(hasher.hash, "_openpgpkey", dn);
        } else if (hasher.dropped) {
            hdr.Name = "";
        }
    });
</script>

<div>
    {#if hasher.error && !hasher.hash}
        <Alert color="warning" class="py-2 small mb-0 mt-3">
            {$t("errors.email-identifier", { error: hasher.error })}
        </Alert>
    {/if}

    <BasicInput
        class="mt-3"
        edit
        index="username"
        specs={{
            id: "username",
            label: $t("interface.username"),
            description:
                $t("interface.email-username-e-g-user-for-user-domain-com-its-sha-256-hash-truncated-to-28-bytes-will-be"),
            type: "string",
            placeholder: "user",
        }}
        bind:value={value["username"]}
    />

    <BasicInput
        edit={!value["username"] || hasher.error !== ""}
        index="name-hash"
        specs={{
            id: "name-hash",
            label: $t("interface.name-hash"),
            description: value["username"]
                ? $t("interface.sha-256-hash-of-the-username-truncated-to-28-bytes-used-as-subdomain-prefix")
                : $t("interface.sha-256-hash-of-the-username-truncated-to-28-bytes-in-hex-edit-directly-or-provide-usernam"),
            type: "string",
            placeholder: "c93f1e400f26708f98cb19d936620da35eec8f72e57f9eec01c1afd6",
        }}
        bind:value={hasher.hash}
    />

    {#if value["openpgpkey"]}
        <BasicInput
            edit
            index="public-key"
            specs={{
                id: "public-key",
                label: $t("interface.public-key"),
                description: $t("interface.base64-encoded-openpgp-public-key-data"),
                type: "string",
                placeholder: $t("interface.enter-the-openpgp-public-key"),
            }}
            bind:value={value["openpgpkey"].PublicKey}
        />
    {/if}
</div>
