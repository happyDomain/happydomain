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
    import { Alert, Button, Icon } from "@sveltestrap/sveltestrap";

    import { errorMessage } from "$lib/api/errors";
    import { t } from "$lib/translations";

    interface Props {
        error: Error;
        // Asks the step again, when there is no step shown to go on from.
        onretry?: () => void;
    }

    let { error, onretry }: Props = $props();
</script>

<Alert color="danger" class="d-flex align-items-center gap-3">
    <Icon name="exclamation-triangle-fill" />
    <div class="flex-fill">
        <strong>{$t("provider.step-error")}</strong>
        <div class="small">{errorMessage(error, $t)}</div>
    </div>
    {#if onretry}
        <Button color="danger" outline size="sm" onclick={onretry}>
            <Icon name="arrow-clockwise" />
            {$t("common.retry")}
        </Button>
    {/if}
</Alert>
