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

import { client } from "$lib/api-admin/client.gen";
import { getCheckersByCheckerIdOptions } from "$lib/api-admin";
import { getCheckersByCheckerId, putCheckersByCheckerIdOptions } from "$lib/api-base";

// The definition and replacement routes share their wire format with the user
// API, but all administrative requests must use the admin-authenticated client.
export const getChecker = (checkerId: string) =>
    getCheckersByCheckerId({ client, path: { checkerId } });

// Unlike the user API's positional list, the admin route returns a flat map.
export const getCheckerOptions = (checkerId: string) =>
    getCheckersByCheckerIdOptions({ path: { checkerId } });

export const replaceCheckerOptions = (checkerId: string, options: Record<string, unknown>) =>
    putCheckersByCheckerIdOptions({ client, path: { checkerId }, body: options });
