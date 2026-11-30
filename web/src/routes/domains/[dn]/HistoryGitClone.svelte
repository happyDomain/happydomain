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
    import { base, resolve } from "$app/paths";

    import { Button, Icon, Input, InputGroup } from "@sveltestrap/sveltestrap";

    import type { Domain } from "$lib/model/domain";
    import { domainLink } from "$lib/stores/domains";
    import { t } from "$lib/translations";

    interface Props {
        domain: Domain;
    }

    let { domain }: Props = $props();

    // The domain name, or its identifier when the account holds it twice.
    let url = $derived(
        window.location.origin +
            base +
            "/api/git/" +
            encodeURIComponent(domainLink(domain.id).replace(/\.$/, "")) +
            ".git",
    );

    let copied = $state(false);

    function copy(): void {
        navigator.clipboard.writeText("git clone " + url).then(() => {
            copied = true;
            setTimeout(() => (copied = false), 2000);
        });
    }
</script>

<div class="border-top pt-2 mt-2 mb-2 small">
    <label for="history-git-url" class="fw-semibold mb-1">
        <Icon name="git" />
        {$t("history.git.title")}
    </label>
    <InputGroup size="sm">
        <Input
            id="history-git-url"
            readonly
            value={url}
            on:focus={(e) => (e.currentTarget as HTMLInputElement).select()}
        />
        <Button color="secondary" outline title={$t("history.git.copy")} on:click={copy}>
            <Icon name={copied ? "clipboard-check" : "clipboard"} />
        </Button>
    </InputGroup>
    <p class="text-muted mb-0 mt-1">
        {$t("history.git.help")}
        <a href={resolve("/me#security")}>{$t("history.git.api-key")}</a>
    </p>
</div>
