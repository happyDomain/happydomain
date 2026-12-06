// This file is part of the happyDomain (R) project.
// Copyright (c) 2022-2026 happyDomain
// Authors: Pierre-Olivier Mercier, et al.
//
// This program is offered under a commercial and under the AGPL license.
// For commercial licensing, contact us at <contact@happydomain.org>.
//
// For AGPL licensing:
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

import {
    postUsers,
    postAuth,
    postAuthLogout,
    patchUsers,
    postUsersByUserIdRecovery,
    postUsersByUserIdEmail,
    postUsersByUserIdNewPassword,
    deleteUsersByUserId,
    postUsersByUserIdDelete,
    postUsersByUserIdSettings,
    getUsersByUserId,
    getUsersByUserIdIsAuthUser,
} from "$lib/api-base/sdk.gen";
import type { UserSettings } from "$lib/model/usersettings";
import type { User, SignUpForm, LoginForm } from "$lib/model/user";
import { purgeApiCaches } from "$lib/offline-cache";
import { ApiError, unwrapSdkResponse, unwrapEmptyResponse } from "./errors";

export async function registerUser(form: SignUpForm): Promise<boolean> {
    return unwrapEmptyResponse(await postUsers({ body: form }));
}

export async function authUser(form: LoginForm): Promise<User> {
    return unwrapSdkResponse(await postAuth({ body: form })) as User;
}

export async function logout(): Promise<boolean> {
    return unwrapEmptyResponse(await postAuthLogout());
}

export async function specialUserOperations(
    email: string,
    kind: "recovery" | "validation",
): Promise<{ errmsg: string }> {
    return unwrapSdkResponse(
        await patchUsers({
            body: {
                email,
                kind,
            },
        }),
    ) as { errmsg: string };
}

export function forgotAccountPassword(email: string): Promise<{ errmsg: string }> {
    return specialUserOperations(email, "recovery");
}

export async function resendValidationEmail(email: string): Promise<{ errmsg: string }> {
    return specialUserOperations(email, "validation");
}

export async function recoverAccount(
    userid: string,
    key: string,
    password: string,
): Promise<boolean> {
    return unwrapEmptyResponse(
        await postUsersByUserIdRecovery({
            path: { userId: userid },
            body: {
                key,
                password,
            },
        }),
    );
}

export async function validateEmail(userid: string, key: string): Promise<boolean> {
    return unwrapEmptyResponse(
        await postUsersByUserIdEmail({
            path: { userId: userid },
            body: {
                key,
            },
        }),
    );
}

export async function changeUserPassword(
    user: User,
    form: { current: string; password: string; passwordconfirm: string },
): Promise<boolean> {
    return unwrapEmptyResponse(
        await postUsersByUserIdNewPassword({
            path: { userId: user.id },
            body: form,
        }),
    );
}

export async function deleteMyUser(user: User): Promise<boolean> {
    return unwrapEmptyResponse(
        await deleteUsersByUserId({
            path: { userId: user.id },
        }),
    );
}

export async function deleteUserAccount(user: User, password: string): Promise<boolean> {
    return unwrapEmptyResponse(
        await postUsersByUserIdDelete({
            path: { userId: user.id },
            body: {
                current: password,
            },
        }),
    );
}

export async function saveAccountSettings(
    user: User,
    settings: UserSettings,
): Promise<UserSettings> {
    return unwrapSdkResponse(
        await postUsersByUserIdSettings({
            path: { userId: user.id },
            body: settings,
        }),
    ) as UserSettings;
}

// forgetOfflineData drops what the service worker kept for offline use, which
// belongs to the session being closed.
export async function forgetOfflineData(): Promise<void> {
    if (typeof caches === "undefined") return;

    await purgeApiCaches(caches).catch((err) =>
        console.error("Unable to purge the API cache:", err),
    );
}

// cleanUserSession drops what the browser kept of the session being opened or
// closed, what the service worker kept for offline use included. The service
// worker purges it as well on login and logout, but only when it handles the
// request.
export async function cleanUserSession(): Promise<void> {
    for (const k of Object.keys(sessionStorage)) {
        if (k.indexOf("newprovider-") == 0) {
            sessionStorage.removeItem(k);
        }
    }
    localStorage.removeItem("collapsedGroups");

    await forgetOfflineData();
}

export async function exportUserData(user: User): Promise<{ text: string; errors: string[] }> {
    const res = await fetch(`/api/users/${user.id}/export.json`, { credentials: "include" });
    if (!res.ok) {
        const body = await res.json().catch(() => ({}));
        throw new ApiError(body.errmsg ?? "Export failed", res.status);
    }
    const text = await res.text();
    // The export is streamed, so the status is always 200: partial failures are
    // only reported in the document's trailing "Errors" field.
    let errors: string[] = [];
    try {
        const parsed = JSON.parse(text) as { Errors?: string[] | null };
        errors = parsed.Errors ?? [];
    } catch {
        // A stream broken mid-way leaves an invalid document.
        errors = ["The export was interrupted and is incomplete."];
    }
    return { text, errors };
}

export async function isAuthUser(user: User): Promise<boolean> {
    try {
        return unwrapEmptyResponse(
            await getUsersByUserIdIsAuthUser({
                path: { userId: user.id },
            }),
        );
    } catch {
        return false;
    }
}

export async function getUser(id: string): Promise<User> {
    return unwrapSdkResponse(
        await getUsersByUserId({
            path: { userId: id },
        }),
    ) as User;
}
