import { error, type Load } from "@sveltejs/kit";
import { get } from "svelte/store";

import { getSharedCheck } from "$lib/api/checkers";
import { t } from "$lib/translations";

export const load: Load = async ({ params, parent }) => {
    // The root layout loads the translations the error message needs.
    await parent();

    try {
        return { shared: await getSharedCheck(params.shareId!) };
    } catch {
        error(404, { message: get(t)("checkers.shared.not-found") });
    }
};
