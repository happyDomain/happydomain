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
    import { formMessage } from "$lib/form-messages";
    import { createEventDispatcher } from "svelte";

    import {
        Button,
        Icon,
        Input,
        InputGroup,
        InputGroupText,
        type InputType,
    } from "@sveltestrap/sveltestrap";

    import {
        REDACTED_SECRET,
        REDACTED_SECRET_B64,
        type Field,
    } from "$lib/model/custom_form.svelte";
    import { effectiveKeystore, keystores } from "$lib/stores/keystores";
    import { t } from "$lib/translations";

    import DurationInput from "./Duration.svelte";
    import KeystoreSelect from "./KeystoreSelect.svelte";
    import { useKeystoreChoice } from "./keystoreChoice.svelte";

    const dispatch = createEventDispatcher();

    interface Props {
        edit?: boolean;
        index: string;
        specs?: Field;
        readonly?: boolean;
        // Show the secret in clear until the user hides it.
        revealed?: boolean;
        value: any;
        [key: string]: unknown;
    }

    let {
        edit = false,
        index,
        specs = { id: "", type: "" },
        readonly = false,
        revealed = false,
        value = $bindable(),
        ...rest
    }: Props = $props();
    let val: any = $derived(value);

    let isDuration: boolean = $derived(
        specs.type === "time.Duration" || specs.type === "common.Duration",
    );

    // svelte-ignore state_referenced_locally
    let secretVisible = $state(revealed);

    const choice = useKeystoreChoice();

    // The object's keystore keeps references: this field holds a pointer to a
    // secret kept elsewhere, not the secret itself, so it is shown in clear.
    let referenceHint: string | undefined = $derived.by(() => {
        if (!specs.secret || !choice || !$keystores) return undefined;
        const ks = effectiveKeystore(
            $keystores,
            choice.objectType,
            choice.objectId,
            choice.value,
            choice.unattended,
        );
        return ks?.references ? (ks.referenceHint ?? "") : undefined;
    });
    let isReference: boolean = $derived(referenceHint !== undefined);

    // Counted from mount: the effect also runs then, and must not empty the
    // value the form was opened with.
    let seenReset = choice?.resetSecrets ?? 0;
    $effect(() => {
        const reset = choice?.resetSecrets ?? 0;
        if (reset === seenReset) return;
        seenReset = reset;
        if (specs.secret && edit && !readonly) {
            replacing = false;
            value = "";
        }
    });

    // The server withheld this value: what we hold is the placeholder standing
    // in for a stored credential, and submitting it back unchanged is what
    // tells the server to keep that credential. It must therefore travel back
    // verbatim, hence a read-only input, replaced whole or not at all.
    // A `[]byte`-typed secret is base64 on the wire, so the sentinel never
    // shows up as the literal REDACTED_SECRET for those fields.
    let isRedacted: boolean = $derived(
        Boolean(specs.secret) &&
            (specs.type === "[]byte" || specs.type === "[]uint8"
                ? value === REDACTED_SECRET_B64
                : value === REDACTED_SECRET),
    );

    // Set while the user is typing a replacement, so we can offer to put the
    // placeholder back and leave the stored credential alone after all.
    let replacing = $state(false);

    // There is nothing behind the placeholder to reveal, and an eye suggesting
    // otherwise would read as "your secret is one click away".
    $effect(() => {
        if (isRedacted) secretVisible = false;
    });

    function replaceSecret() {
        replacing = true;
        value = "";
        // Sveltestrap owns the <input>, so reach for it by the id set below.
        document.getElementById("spec-" + index + "-" + specs.id)?.focus();
    }

    function keepStoredSecret() {
        replacing = false;
        value =
            specs.type === "[]byte" || specs.type === "[]uint8"
                ? REDACTED_SECRET_B64
                : REDACTED_SECRET;
    }

    let inputtype: InputType = $derived(
        specs.type && (specs.type.startsWith("uint") || specs.type.startsWith("int"))
            ? "number"
            : specs.type && specs.type === "bool"
              ? "checkbox"
              : specs.textarea
                ? "textarea"
                : specs.secret && !secretVisible && !isReference
                  ? "password"
                  : "text",
    );

    // Placeholders (used to show an inherited value when the field is empty)
    // would otherwise leak secret values in plaintext, since the `placeholder`
    // HTML attribute is not masked by type="password". Show none while the eye
    // toggle is off: bullets would make the empty field look already filled.
    let displayPlaceholder: string | undefined = $derived(
        isReference
            ? referenceHint || specs.placeholder
            : specs.secret && !secretVisible
              ? undefined
              : specs.placeholder,
    );

    let inputmax: number | undefined = $derived(computeInputmax(specs));
    let inputmin: number | undefined = $derived(computeInputmin(specs));

    function computeInputmax(specs: Field) {
        if (specs.type) {
            if (specs.type == "int8" || specs.type == "uint8") return 255;
            else if (specs.type == "int16" || specs.type == "uint16") return 65536;
            else if (
                specs.type == "int" ||
                specs.type == "uint" ||
                specs.type == "int32" ||
                specs.type == "uint32"
            )
                return 2147483647;
            else if (
                specs.type == "time.Duration" ||
                specs.type == "common.Duration" ||
                specs.type == "int64" ||
                specs.type == "uint64"
            )
                return 9007199254740991;
        }
        return undefined;
    }
    function computeInputmin(specs: Field) {
        if (inputmax) {
            if (specs.type && specs.type.startsWith("uint")) return 0;
            else return -inputmax - 1;
        }
        return undefined;
    }

    function checkBase64(val: string): boolean {
        try {
            atob(val);
            return true;
        } catch {
            return false;
        }
    }

    let feedback: string | undefined = $derived(computeFeedback(value));
    function computeFeedback(val: unknown) {
        if (typeof val === "number") {
            if (inputmax && val > inputmax) {
                return t.get("errors.too-high", { max: inputmax });
            } else if (inputmin && val < inputmin) {
                return t.get("errors.too-low", { min: inputmin });
            }
        }
        if (
            typeof val === "string" &&
            specs.type &&
            (specs.type === "[]uint8" || specs.type === "[]byte") &&
            !checkBase64(val)
        ) {
            if (checkBase64(val + "==")) {
                return (
                    t.get("errors.base64") +
                    " " +
                    t.get("errors.suggestion", { suggestion: `${val}==` })
                );
            } else if (checkBase64(val + "=")) {
                return (
                    t.get("errors.base64") +
                    " " +
                    t.get("errors.suggestion", { suggestion: `${val}=` })
                );
            } else if (checkBase64(val + "a")) {
                return t.get("errors.base64") + " " + t.get("errors.base64-unfinished");
            } else {
                return t.get("errors.base64") + " " + t.get("errors.base64-illegal-char");
            }
        }
        return undefined;
    }

    function parseValue(e: InputEvent) {
        if (e.target && "value" in e.target) {
            const target = e.target as HTMLInputElement;
            val = target.value;

            if (specs.type && (specs.type.startsWith("int") || specs.type.startsWith("uint"))) {
                if (
                    target.value.length != 0 &&
                    target.value == parseInt(target.value, 10).toString()
                ) {
                    value = parseInt(target.value, 10);
                }
            } else {
                value = val;
            }
        }
    }
</script>

<InputGroup size="sm" {...rest}>
    {#if edit && specs.choices && specs.choices.length > 0}
        <Input
            id={"spec-" + index + "-" + specs.id}
            type="select"
            required={specs.required}
            {readonly}
            bind:value
            on:focus={() => dispatch("focus")}
            on:blur={() => dispatch("blur")}
        >
            {#each specs.choices as opt}
                <option value={opt}>{formMessage($t, opt)}</option>
            {/each}
        </Input>
    {:else if inputtype === "checkbox"}
        <Input
            id={"spec-" + index + "-" + specs.id}
            type={inputtype}
            {feedback}
            invalid={feedback !== undefined}
            placeholder={displayPlaceholder}
            plaintext={!edit || readonly}
            readonly={!edit || readonly}
            required={specs.required}
            bind:checked={value}
            on:focus={() => dispatch("focus")}
            on:blur={() => dispatch("blur")}
        />
    {:else if isDuration}
        <DurationInput
            id={"spec-" + index + "-" + specs.id}
            max={inputmax}
            placeholder={displayPlaceholder}
            plaintext={!edit || readonly}
            required={specs.required}
            bind:value
            onfocus={() => dispatch("focus")}
            onblur={() => dispatch("blur")}
        />
    {:else}
        <Input
            id={"spec-" + index + "-" + specs.id}
            type={inputtype}
            {feedback}
            invalid={feedback !== undefined}
            min={inputmin}
            max={inputmax}
            placeholder={displayPlaceholder}
            plaintext={!edit || readonly}
            readonly={!edit || readonly || isRedacted}
            required={specs.required}
            bind:value={val}
            on:focus={() => dispatch("focus")}
            on:blur={() => dispatch("blur")}
            on:input={parseValue}
        />
    {/if}

    {#if specs.secret}
        {#if isReference}
            <InputGroupText title={referenceHint || $t("keystores.reference")}>
                <Icon name="link-45deg" />
            </InputGroupText>
        {:else}
            <Button
                color="secondary"
                outline
                size="sm"
                type="button"
                disabled={isRedacted}
                onclick={() => (secretVisible = !secretVisible)}
                title={isRedacted ? $t("interface.hidden-by-the-server") : secretVisible ? $t("interface.hide") : $t("interface.show")}
            >
                <Icon name={secretVisible ? "eye-slash" : "eye"} />
            </Button>
        {/if}

        {#if edit && !readonly && isRedacted}
            <Button
                color="secondary"
                outline
                size="sm"
                type="button"
                onclick={replaceSecret}
                title={$t("interface.replace-this-secret")}
            >
                <Icon name="pencil" />
            </Button>
        {:else if edit && !readonly && replacing}
            <Button
                color="secondary"
                outline
                size="sm"
                type="button"
                onclick={keepStoredSecret}
                title={$t("interface.keep-the-current-secret")}
            >
                <Icon name="arrow-counterclockwise" />
            </Button>
        {/if}

        {#if edit && !readonly}
            <KeystoreSelect index={index + "-" + specs.id} />
        {/if}
    {/if}
</InputGroup>
