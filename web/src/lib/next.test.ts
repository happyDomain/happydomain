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

import { describe, expect, it } from "vitest";

import { safeNext } from "./next";

const at = (search: string) => safeNext(new URL("http://localhost/login" + search));

describe("safeNext", () => {
    it("keeps a path of this site", () => {
        expect(at("?next=%2Fdomains%2Fexample.com")).toBe("/domains/example.com");
    });

    it("keeps the query of the destination", () => {
        expect(at("?next=" + encodeURIComponent("/domains?a=1&b=2"))).toBe("/domains?a=1&b=2");
    });

    it("ignores a missing or empty parameter", () => {
        expect(at("")).toBeNull();
        expect(at("?next=")).toBeNull();
    });

    it("refuses anything leading to another origin", () => {
        expect(at("?next=%2F%2Fevil.example.net")).toBeNull();
        expect(at("?next=%2F%5Cevil.example.net")).toBeNull();
        expect(at("?next=https%3A%2F%2Fevil.example.net")).toBeNull();
        expect(at("?next=javascript%3Aalert(1)")).toBeNull();
    });

    it("refuses another origin hidden by characters the URL parser drops", () => {
        expect(at("?next=%2F%09%2Fevil.example.net")).toBeNull();
        expect(at("?next=%2F%0A%2Fevil.example.net")).toBeNull();
        expect(at("?next=%2F%0D%5Cevil.example.net")).toBeNull();
    });
});
