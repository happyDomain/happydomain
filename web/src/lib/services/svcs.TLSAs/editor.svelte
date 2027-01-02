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
    import type { dnsTypeTLSA } from "$lib/dns_rr";
    import type { SvcsTLSAsBody } from "$lib/services_bodies";
    import { digestHex, hasSubtleCrypto, toHex } from "$lib/utils/crypto";

    interface Props {
        dn: string;
        origin: Domain;
        readonly?: boolean;
        value: SvcsTLSAsBody;
    }

    let { dn, origin, readonly = false, value = $bindable({ tlsa: [] }) }: Props = $props();

    if (!Array.isArray(value.tlsa)) {
        value.tlsa = [];
    }
    const records = (): dnsTypeTLSA[] => value.tlsa;

    // Port + protocol are encoded in the owner name ("_443._tcp.host"). Parse
    // them out of the first record so an existing service opens with the
    // matching form values.
    let port = $state<number>(443);
    let protocol = $state<"tcp" | "udp">("tcp");
    if (records()?.[0]?.Hdr?.Name) {
        const m = records()[0].Hdr.Name.match(/^_(\d+)\._(tcp|udp)/);
        if (m) {
            port = parseInt(m[1], 10);
            protocol = m[2] as "tcp" | "udp";
        }
    }

    const fullDn = $derived(`_${port}._${protocol}`);

    $effect(() => {
        for (const r of records()) {
            if (r?.Hdr) r.Hdr.Name = fullDn;
        }
    });

    // Numeric values are the RFC 6698 TLSA fields.
    const USAGE = $derived([
        {
            v: 3,
            label: $t("interface.dane-ee-end-entity-most-common"),
            hint: $t("interface.tlsa-hash-matches-the-leaf-certificate-no-ca-is-required-this-profile-is-recommended-for-l"),
        },
        {
            v: 2,
            label: $t("interface.dane-ta-trust-anchor"),
            hint: $t("interface.tlsa-hash-matches-a-ca-in-the-chain-you-run-pkix-validation-is-not-required"),
        },
        {
            v: 1,
            label: $t("interface.pkix-ee-end-entity-pkix"),
            hint: $t("interface.like-dane-ee-but-the-chain-must-also-validate-through-public-trust-roots"),
        },
        {
            v: 0,
            label: $t("interface.pkix-ta-trust-anchor-pkix"),
            hint: $t("interface.like-dane-ta-plus-pkix-validation-rarely-used"),
        },
    ]);
    const SELECTOR = $derived([
        {
            v: 1,
            label: $t("interface.spki-public-key-only-recommended"),
            hint: $t("interface.matches-the-subject-public-key-info-survives-cert-renewals-that-keep-the-same-key-pair"),
        },
        {
            v: 0,
            label: $t("interface.cert-full-certificate"),
            hint: $t("interface.matches-the-whole-certificate-you-must-rotate-the-tlsa-at-every-cert-renewal"),
        },
    ]);
    const MATCHING = $derived([
        {
            v: 1,
            label: $t("interface.sha256-recommended"),
            hint: $t("interface.32-byte-hash-64-hex-chars-universally-supported"),
        },
        {
            v: 2,
            label: "SHA-512",
            hint: $t("interface.64-byte-hash-stronger-same-guarantees-as-sha-256-in-practice"),
        },
        {
            v: 0,
            label: $t("interface.full-exact"),
            hint: $t("interface.match-the-raw-bytes-produces-very-long-records-use-only-when-a-hash-is-not-acceptable"),
        },
    ]);

    const PRESETS = $derived([
        {
            id: "le-dane-ee-spki",
            label: $t("interface.let-s-encrypt-dane-ee-spki-sha-256"),
            u: 3,
            s: 1,
            m: 1,
        },
        { id: "pkix-ee-spki", label: $t("interface.public-ca-pkix-ee-spki-sha-256"), u: 1, s: 1, m: 1 },
        {
            id: "dane-ta-spki",
            label: $t("interface.self-hosted-ca-dane-ta-spki-sha-256"),
            u: 2,
            s: 1,
            m: 1,
        },
    ]);

    function addRecord() {
        const r: dnsTypeTLSA = {
            Hdr: { Name: fullDn, Rrtype: 52, Class: 1, Ttl: 3600, Rdlength: 0 },
            Usage: 3,
            Selector: 1,
            MatchingType: 1,
            Certificate: "",
        };
        records().push(r);
    }
    function removeRecord(i: number) {
        records().splice(i, 1);
    }
    function applyPreset(i: number, id: string) {
        const p = PRESETS.find((x) => x.id === id);
        if (!p) return;
        const r = records()[i];
        r.Usage = p.u;
        r.Selector = p.s;
        r.MatchingType = p.m;
    }

    let fetching = $state<number | null>(null);
    let errorMsg = $state<string>("");

    // Hashing an uploaded certificate needs a secure context, unavailable when
    // served over plain HTTP. Fetching from the live server keeps working, as
    // the hashes are computed server-side.
    const canHash = hasSubtleCrypto();

    async function fetchLive(i: number) {
        fetching = i;
        errorMsg = "";
        try {
            const host = dn || origin.domain;
            const res = await fetch(`/api/domains/${origin.id}/fetch-certificate`, {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({ host, port, proto: protocol }),
            });
            if (!res.ok) {
                const body = await res.json().catch(() => ({}));
                throw new Error(body.errmsg || $t("interface.http-arg0", { arg0: res.status }));
            }
            const data = await res.json();
            const r = records()[i];
            // Usage 1/3 are end-entity, so the leaf cert (chain[0]); 0/2 are
            // trust-anchor, so the next link up if the chain has one.
            const slot = r.Usage === 1 || r.Usage === 3 ? 0 : Math.min(1, data.chain.length - 1);
            const c = data.chain[slot];
            r.Certificate = pickHash(c, r.Selector, r.MatchingType);
        } catch (e: any) {
            errorMsg = $t("interface.fetch-failed-arg0", { arg0: e.message || e });
        } finally {
            fetching = null;
        }
    }

    function pickHash(c: any, selector: number, matching: number): string {
        // Matching=0 (Full) expects hex of raw DER.
        const b64 = selector === 1 ? c.spki_der_base64 : c.der_base64;
        if (matching === 0) return hexFromBase64(b64);
        if (selector === 1) return matching === 2 ? c.spki_sha512 : c.spki_sha256;
        return matching === 2 ? c.cert_sha512 : c.cert_sha256;
    }

    function hexFromBase64(b64: string): string {
        const bin = atob(b64);
        return toHex(Array.from(bin, (c) => c.charCodeAt(0)));
    }

    // Accepts PEM (one or more "-----BEGIN CERTIFICATE-----" blocks) or raw
    // DER. We compute the hash client-side so the user's certificate file
    // never leaves the browser.
    async function onUpload(i: number, ev: Event) {
        const input = ev.target as HTMLInputElement;
        const f = input.files?.[0];
        if (!f) return;
        try {
            const buf = new Uint8Array(await f.arrayBuffer());
            const der = isPEM(buf) ? firstPEMBlock(buf) : buf;
            const r = records()[i];
            const target = r.Selector === 1 ? extractSPKI(der) : der;
            const hash = await hashBytes(target, r.MatchingType);
            r.Certificate = hash;
        } catch (e: any) {
            errorMsg = $t("interface.upload-failed-arg0", { arg0: e.message || e });
        } finally {
            input.value = "";
        }
    }

    function isPEM(b: Uint8Array): boolean {
        const head = new TextDecoder().decode(b.slice(0, 27));
        return head.startsWith("-----BEGIN");
    }
    function firstPEMBlock(b: Uint8Array): Uint8Array {
        const text = new TextDecoder().decode(b);
        const m = text.match(/-----BEGIN [^-]+-----([\s\S]+?)-----END /);
        if (!m) throw new Error($t("interface.no-pem-block-found"));
        const b64 = m[1].replace(/\s+/g, "");
        const bin = atob(b64);
        const out = new Uint8Array(bin.length);
        for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
        return out;
    }
    // Walks Certificate → TBSCertificate → SubjectPublicKeyInfo. Strict (no
    // recovery on malformed DER) — the user can always upload again or paste
    // the hash by hand.
    function extractSPKI(der: Uint8Array): Uint8Array {
        const seq = readTLV(der, 0);
        const tbs = readTLV(der, seq.content);
        let p = tbs.content;
        if (der[p] === 0xa0) {
            // Skip optional [0] version tag
            p = readTLV(der, p).next;
        }
        p = readTLV(der, p).next; // serial
        p = readTLV(der, p).next; // signature AlgorithmIdentifier
        p = readTLV(der, p).next; // issuer
        p = readTLV(der, p).next; // validity
        p = readTLV(der, p).next; // subject
        const spki = readTLV(der, p);
        return der.slice(p, spki.next);
    }
    function readTLV(b: Uint8Array, o: number): { content: number; next: number } {
        o++; // tag
        let len = b[o++];
        if (len & 0x80) {
            const n = len & 0x7f;
            len = 0;
            for (let i = 0; i < n; i++) len = (len << 8) | b[o++];
        }
        return { content: o, next: o + len };
    }
    async function hashBytes(b: Uint8Array, matching: number): Promise<string> {
        if (matching === 0) {
            return toHex(b);
        }
        const algo = matching === 2 ? "SHA-512" : "SHA-256";
        const h = await digestHex(algo, b as BufferSource);
        if (h === undefined) {
            throw new Error(
                $t("interface.hashing-a-certificate-requires-a-secure-connection-https-or-localhost"),
            );
        }
        return h;
    }
</script>

<div class="d-flex flex-column gap-3">
    <div class="row g-3 align-items-end">
        <div class="col-sm-3">
            <label for="tlsa-port" class="form-label fw-semibold mb-1">{$t("interface.service-port")}</label>
            <input
                id="tlsa-port"
                class="form-control form-control-sm"
                type="number"
                min="1"
                max="65535"
                bind:value={port}
                disabled={readonly}
            />
        </div>
        <div class="col-sm-3">
            <label for="tlsa-proto" class="form-label fw-semibold mb-1">{$t("interface.protocol")}</label>
            <select
                id="tlsa-proto"
                class="form-select form-select-sm"
                bind:value={protocol}
                disabled={readonly}
            >
                <option value="tcp">TCP</option>
                <option value="udp">UDP</option>
            </select>
        </div>
        <div class="col-sm-6 text-muted">
            <small>{$t("interface.tlsa-owner")} <code class="px-1">{fullDn}.{dn || origin.domain}</code></small>
        </div>
    </div>

    {#if errorMsg}
        <div class="alert alert-danger py-2 mb-0" role="alert">{errorMsg}</div>
    {/if}

    {#each records() as rec, i}
        <fieldset class="border rounded p-3">
            <legend class="float-none w-auto px-2 fs-6 text-secondary">{$t("interface.record")}{i + 1}</legend>

            <div class="mb-3" style="max-width: 28rem;">
                <label for="tlsa-preset-{i}" class="form-label fw-semibold mb-1">{$t("interface.preset")}</label>
                <select
                    id="tlsa-preset-{i}"
                    class="form-select form-select-sm"
                    disabled={readonly}
                    onchange={(e) => applyPreset(i, (e.currentTarget as HTMLSelectElement).value)}
                >
                    <option value="">{$t("interface.choose-a-preset")}</option>
                    {#each PRESETS as p}
                        <option value={p.id}>{p.label}</option>
                    {/each}
                </select>
            </div>

            <div class="row g-3">
                <div class="col-md-4">
                    <label for="tlsa-usage-{i}" class="form-label fw-semibold mb-1"
                        >{$t("interface.certificate-usage")}</label
                    >
                    <select
                        id="tlsa-usage-{i}"
                        class="form-select form-select-sm"
                        bind:value={rec.Usage}
                        disabled={readonly}
                    >
                        {#each USAGE as u}
                            <option value={u.v}>{u.v} — {u.label}</option>
                        {/each}
                    </select>
                    <small class="form-text text-muted"
                        >{USAGE.find((x) => x.v === rec.Usage)?.hint || ""}</small
                    >
                </div>
                <div class="col-md-4">
                    <label for="tlsa-sel-{i}" class="form-label fw-semibold mb-1">{$t("interface.selector")}</label>
                    <select
                        id="tlsa-sel-{i}"
                        class="form-select form-select-sm"
                        bind:value={rec.Selector}
                        disabled={readonly}
                    >
                        {#each SELECTOR as s}
                            <option value={s.v}>{s.v} — {s.label}</option>
                        {/each}
                    </select>
                    <small class="form-text text-muted"
                        >{SELECTOR.find((x) => x.v === rec.Selector)?.hint || ""}</small
                    >
                </div>
                <div class="col-md-4">
                    <label for="tlsa-mt-{i}" class="form-label fw-semibold mb-1"
                        >{$t("interface.matching-type")}</label
                    >
                    <select
                        id="tlsa-mt-{i}"
                        class="form-select form-select-sm"
                        bind:value={rec.MatchingType}
                        disabled={readonly}
                    >
                        {#each MATCHING as m}
                            <option value={m.v}>{m.v} — {m.label}</option>
                        {/each}
                    </select>
                    <small class="form-text text-muted"
                        >{MATCHING.find((x) => x.v === rec.MatchingType)?.hint || ""}</small
                    >
                </div>
            </div>

            <div class="mt-3">
                <label for="tlsa-cert-{i}" class="form-label fw-semibold mb-1"
                    >{$t("interface.certificate-data-hex")}</label
                >
                <textarea
                    id="tlsa-cert-{i}"
                    class="form-control font-monospace small"
                    rows="3"
                    bind:value={rec.Certificate}
                    disabled={readonly}
                    spellcheck="false"
                    placeholder={$t("interface.paste-a-hex-encoded-hash-or-use-the-buttons-below-to-compute-it")}
                ></textarea>
            </div>

            {#if !readonly}
                <div class="d-flex flex-wrap gap-2 mt-3 align-items-center">
                    <!-- The server is asked through the domain: a zone template has none. -->
                    {#if origin.id}
                        <button
                            type="button"
                            class="btn btn-sm btn-outline-secondary"
                            onclick={() => fetchLive(i)}
                            disabled={fetching !== null}
                        >
                            {fetching === i ? $t("interface.fetching") : $t("interface.fetch-from-live-server")}
                        </button>
                    {/if}
                    <label
                        class="btn btn-sm btn-outline-secondary mb-0"
                        class:disabled={!canHash && rec.MatchingType !== 0}
                        title={canHash || rec.MatchingType === 0
                            ? undefined
                            : $t("interface.hashing-a-certificate-in-your-browser-requires-a-secure-connection-access-happydomain-over")}
                    >
                        <input
                            type="file"
                            accept=".pem,.crt,.cer,.der"
                            onchange={(e) => onUpload(i, e)}
                            disabled={!canHash && rec.MatchingType !== 0}
                            hidden
                        />
                        {$t("interface.upload-certificate-pem-der")}
                    </label>
                    <button
                        type="button"
                        class="btn btn-sm btn-danger ms-auto"
                        onclick={() => removeRecord(i)}
                    >
                        {$t("interface.remove")}
                    </button>
                </div>
            {/if}
        </fieldset>
    {/each}

    {#if !readonly}
        <button
            type="button"
            class="btn btn-sm btn-outline-primary align-self-start"
            onclick={addRecord}
        >
            {$t("interface.add-tlsa-record")}
        </button>
    {/if}
</div>
