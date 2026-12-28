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
    import { locale, t } from "$lib/translations";
    import "../app.scss";
    import "bootstrap-icons/font/bootstrap-icons.css";
    import "@fontsource-variable/lexend";
    import "@fontsource-variable/roboto";
    import "@fontsource-variable/jetbrains-mono";
    import "@fontsource-variable/jetbrains-mono/wght-italic.css";

    import { page } from "$app/state";

    import {
        Badge,
        Collapse,
        Nav,
        Navbar,
        NavbarToggler,
        NavbarBrand,
        NavItem,
        NavLink,
    } from "@sveltestrap/sveltestrap";

    import ReportProblem from "$lib/components/modals/ReportProblem.svelte";
    import Toaster from "$lib/components/Toaster.svelte";
    import { registerReportModal } from "$lib/stores/report";
    import { toasts } from "$lib/stores/toasts";

    let {
        children,
    }: {
        children?: import("svelte").Snippet;
    } = $props();

    window.onunhandledrejection = (e) => {
        // Nothing caught this one: whatever it is, we didn't plan for it, so
        // let the administrator hand it over to us.
        toasts.addErrorToast({
            message: e.reason.message,
            timeout: 30000,
            reportable: true,
        });
    };

    let reportModal: ReportProblem | undefined = $state();

    $effect(() => {
        if (reportModal) registerReportModal((reported?: string) => reportModal?.open(reported));
    });

    $effect(() => {
        document.documentElement.lang = $locale;
    });

    let isOpen = $state(false);

    function handleUpdate(event: CustomEvent<boolean>) {
        isOpen = event.detail;
    }
</script>

<Navbar style="z-index: 100" container="md" expand="md">
    <NavbarBrand href="/" style="padding: 0; margin: -.5rem 1rem -.5rem 0;">
        <img src="/img/happyDomain-mark.svg" alt="HappyDomain" height="26" class="d-sm-none" />
        <img src="/img/happyDomain.svg" alt="HappyDomain" height="25" class="d-none d-sm-inline" />
        <Badge color="danger" class="d-none d-sm-inline">{$t("interface.admin")}</Badge>
    </NavbarBrand>
    <NavbarToggler on:click={() => (isOpen = !isOpen)} />
    <Collapse {isOpen} navbar expand="md" on:update={handleUpdate}>
        <Nav class="ms-auto align-items-center" navbar>
            <NavItem>
                <NavLink href="/" active={page && page.url.pathname == "/"}>{$t("interface.dashboard")}</NavLink>
            </NavItem>
            <NavItem>
                <NavLink
                    href="/auth_users"
                    active={page && page.url.pathname.startsWith("/auth_users")}>{$t("interface.auth")}</NavLink
                >
            </NavItem>
            <NavItem>
                <NavLink href="/users" active={page && page.url.pathname.startsWith("/users")}
                    >{$t("interface.users")}</NavLink
                >
            </NavItem>
            <NavItem>
                <NavLink href="/domains" active={page && page.url.pathname.startsWith("/domains")}
                    >{$t("interface.domains")}</NavLink
                >
            </NavItem>
            <NavItem>
                <NavLink
                    href="/providers"
                    active={page && page.url.pathname.startsWith("/providers")}>{$t("interface.providers")}</NavLink
                >
            </NavItem>
            <NavItem>
                <NavLink href="/secrets" active={page && page.url.pathname.startsWith("/secrets")}
                    >{$t("interface.secrets")}</NavLink
                >
            </NavItem>
            <NavItem>
                <NavLink href="/sessions" active={page && page.url.pathname.startsWith("/sessions")}
                    >{$t("interface.sessions")}</NavLink
                >
            </NavItem>
            <NavItem>
                <NavLink
                    href="/templates"
                    active={page && page.url.pathname.startsWith("/templates")}>{$t("interface.templates")}</NavLink
                >
            </NavItem>
            <NavItem>
                <NavLink href="/checkers" active={page && page.url.pathname.startsWith("/checkers")}
                    >{$t("interface.checkers")}</NavLink
                >
            </NavItem>
            <NavItem>
                <NavLink
                    href="/scheduler"
                    active={page && page.url.pathname.startsWith("/scheduler")}>{$t("interface.scheduler")}</NavLink
                >
            </NavItem>
        </Nav>
    </Collapse>
</Navbar>

<main class="flex-fill d-flex flex-column justify-content-center bg-body">
    {@render children?.()}
</main>

<Toaster />
<ReportProblem bind:this={reportModal} />
