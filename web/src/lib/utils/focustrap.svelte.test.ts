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

import { afterEach, describe, expect, it, vi } from "vitest";
import { trapFocus } from "./focustrap";

let release: (() => void) | undefined;
afterEach(() => {
    release?.();
    document.body.replaceChildren();
    vi.restoreAllMocks();
});

function dialog() {
    document.body.innerHTML =
        '<button id="open">Open</button><div id="dialog"><h2 class="modal-title">Settings</h2><input id="field"></div>';
    return document.getElementById("dialog")!;
}

describe("late dialog focus management", () => {
    it("announces the dialog when focus is still outside it", () => {
        const container = dialog();
        document.getElementById("open")!.focus();
        release = trapFocus(container, "example-dialog");
        expect(document.activeElement).toBe(container);
        expect(container).toHaveAttribute("aria-modal", "true");
        expect(container).toHaveAttribute("aria-labelledby", "example-dialog-title");
    });

    it("preserves a field the user focused before the portal was detected", () => {
        const container = dialog();
        const field = document.getElementById("field") as HTMLInputElement;
        field.value = "partially typed";
        field.focus();
        field.setSelectionRange(4, 4);
        release = trapFocus(container, "example-dialog");
        expect(document.activeElement).toBe(field);
        expect(field.value).toBe("partially typed");
        expect(field.selectionStart).toBe(4);
    });

    it("still keeps Tab in the dialog and releases its handler on close", () => {
        const container = dialog();
        release = trapFocus(container, "example-dialog");
        const event = new KeyboardEvent("keydown", { key: "Tab", bubbles: true, cancelable: true });
        document.dispatchEvent(event);
        expect(event.defaultPrevented).toBe(true);
        release();
        release = undefined;
        const after = new KeyboardEvent("keydown", { key: "Tab", bubbles: true, cancelable: true });
        document.dispatchEvent(after);
        expect(after.defaultPrevented).toBe(false);
    });
});
