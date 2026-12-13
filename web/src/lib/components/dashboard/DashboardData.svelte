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
    import { onMount, type Snippet } from "svelte";

    import { Button, Card, Spinner } from "@sveltestrap/sveltestrap";

    import { errorMessage } from "$lib/api/errors";
    import type { DashboardDomain } from "$lib/model/dashboard";
    import { dashboard, refreshDashboard } from "$lib/stores/dashboard";
    import { localError, showError } from "$lib/stores/errors";
    import { t } from "$lib/translations";

    interface Props {
        children: Snippet<[DashboardDomain[]]>;
    }

    let { children }: Props = $props();

    let loadError = $state<string | null>(null);

    function load() {
        // The store may already hold the services, loaded by another page:
        // they are shown at once, while refreshed.
        refreshDashboard().then(
            () => (loadError = null),
            (err) => {
                if ($dashboard !== undefined) {
                    showError(err, { title: $t("dashboard.errors.load") });
                } else {
                    localError(err);
                }
                loadError = errorMessage(err, $t);
            },
        );
    }

    onMount(load);
</script>

{#if loadError && $dashboard === undefined}
    <Card body color="danger" outline>
        <p class="mb-2">{$t("dashboard.errors.load")}: {loadError}</p>
        <Button size="sm" color="danger" outline onclick={load}>{$t("dashboard.retry")}</Button>
    </Card>
{:else if $dashboard === undefined}
    <Card body>
        <p class="text-center mb-0">
            <Spinner size="sm" class="me-2" />
            {$t("dashboard.loading")}
        </p>
    </Card>
{:else}
    {@render children($dashboard)}
{/if}
