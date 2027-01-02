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

import { describe, expect, it } from "vitest";
import { formMessage } from "./form-messages";

describe("form metadata translation", () => {
    it("translates known display metadata while preserving unknown values", () => {
        expect(formMessage((key) => key === "form.zone-transfer-only" ? "Iba prenos zóny" : key, "Zone transfer only")).toBe("Iba prenos zóny");
        expect(formMessage((key) => key, "Unrecognized extension field")).toBe("Unrecognized extension field");
        expect(formMessage((key) => key, undefined)).toBeUndefined();
    });
    it("retains the original metadata if its message is missing", () => {
        expect(formMessage((key) => key, "API Key")).toBe("API Key");
    });
});
