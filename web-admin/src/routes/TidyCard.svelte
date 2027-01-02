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
    import { postTidy } from '$lib/api-admin';
    import { toasts } from '$lib/stores/toasts';

    let { class: className = "" } = $props();
    let isProcessing = $state(false);

    async function tidyDatabase() {
        if (!confirm($t("interface.this-will-clean-up-orphaned-records-and-optimize-storage-continue")))
            return;

        isProcessing = true;

        try {
            const { error: err } = await postTidy();
            if (err) throw new Error((err as any)?.errmsg || String(err));

            toasts.addToast({
                type: "success",
                title: $t("interface.database-tidied-successfully"),
                timeout: 5000
            });
        } catch (err) {
            toasts.addErrorToast({
                message: err instanceof Error ? err.message : $t("interface.unknown-error-occurred"),
                timeout: 10000,
            });
        } finally {
            isProcessing = false;
        }
    }
</script>

<div class="card {className}">
    <div class="card-body">
        <h3 class="h5 mb-3">{$t("interface.tidy")}</h3>
        <p class="text-muted mb-3">
            {$t("interface.performs-cleanup-and-maintenance-operations-on-the-database-removing-orphaned-records-and-")}
        </p>
        <button
            type="button"
            class="btn btn-primary"
            disabled={isProcessing}
            onclick={tidyDatabase}
        >
            <i class="bi bi-arrow-repeat me-2"></i>
            {isProcessing ? $t("interface.processing-2") : $t("interface.tidy-database")}
        </button>
    </div>
</div>
