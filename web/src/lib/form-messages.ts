// This file is part of the happyDomain (R) project.
// Copyright (c) 2022-2024 happyDomain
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

import messages from "./form-messages.json";

type Translate = (key: string) => string;

/** Translate known form metadata without modifying field values or API payloads. */
export function formMessage(translate: Translate, text: string): string;
export function formMessage(translate: Translate, text: string | undefined): string | undefined;
export function formMessage(translate: Translate, text: string | undefined): string | undefined {
    if (!text) return text;
    const id = (messages as Record<string, string>)[text];
    if (!id) return text;
    const key = `form.${id}`;
    const translated = translate(key);
    return translated && translated !== key ? translated : text;
}
