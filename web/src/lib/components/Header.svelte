<!--
     This file is part of the happyDomain (R) project.
     Copyright (c) 2022-2024 happyDomain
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
    import { goto } from "$app/navigation";
    import { authLinks } from "$links";
    import { page } from "$app/state";
    import type { ClassValue } from "svelte/elements";

    import {
        Button,
        Dropdown,
        DropdownItem,
        DropdownMenu,
        DropdownToggle,
        Icon,
        Navbar,
        NavbarBrand,
        Nav,
    } from "@sveltestrap/sveltestrap";

    import { logout as APILogout, cleanUserSession, forgetOfflineData } from "$lib/api/user";
    import HelpButton from "$lib/components/Help.svelte";
    import { appConfig } from "$lib/stores/config";
    import { openReportModal } from "$lib/stores/report";
    import type { User } from "$lib/model/user";
    import { userSession, refreshUserSession } from "$lib/stores/usersession";
    import { showError } from "$lib/stores/errors";
    import { t, locales, locale } from "$lib/translations";

    interface Props {
        class?: ClassValue;
    }

    let { class: className }: Props = $props();

    function logout() {
        APILogout().then(
            async () => {
                await cleanUserSession();
                // Logged out, whatever the refresh below says: when it cannot
                // reach the server, a session kept here would send the login
                // page back to the interface. Without authentication, the
                // refresh brings the default user back.
                userSession.set({} as User);
                refreshUserSession().then(
                    () => {},
                    () => {
                        goto(authLinks().login());
                    },
                );
            },
            (error) => {
                // The server keeps the session, but this device forgets
                // what it had kept of it. The work in progress stays.
                forgetOfflineData();
                showError(error, { title: $t("errors.logout") });
            },
        );
    }
</script>

<Navbar class={[className, "py-2"]} id="nav" container expand="xs" style="z-index: 100">
    <NavbarBrand
        href="/"
        class="me-3"
        style="padding: 0;"
        target={$userSession.id ? undefined : "_self"}
    >
        <img src="/img/happyDomain-mark.svg" alt="HappyDomain" height="26" class="d-sm-none" />
        <img src="/img/happyDomain.svg" alt="HappyDomain" height="25" class="d-none d-sm-block" />
    </NavbarBrand>
    <Nav class="ms-auto align-items-center gap-2" navbar>
        <HelpButton size="sm" color="link" class="btn-nav-tool" title={$t("common.help")}>
            <span class="d-none d-sm-inline ms-1">{$t("menu.help")}</span>
        </HelpButton>
        {#if $userSession.id}
            <Dropdown nav inNavbar>
                <DropdownToggle color="link" size="sm" caret class="btn-nav-tool py-1">
                    <Icon name="person-circle" />
                    {#if $userSession.email !== "_no_auth"}
                        <span class="d-inline d-sm-none">
                            {$userSession.email.split("@")[0]}
                        </span>
                    {/if}
                    <span class="d-none d-sm-inline">
                        {#if $userSession.email !== "_no_auth"}
                            {$userSession.email}
                        {:else}
                            {$t("menu.quick-menu")}
                        {/if}
                    </span>
                </DropdownToggle>
                <DropdownMenu end>
                    <DropdownItem
                        active={page.route && page.route.id == "/domains"}
                        href="/domains/"
                    >
                        <Icon name="globe2" class="me-2" />
                        {$t("menu.my-domains")}
                    </DropdownItem>
                    <DropdownItem
                        active={page.route && page.route.id?.startsWith("/dashboard")}
                        href="/dashboard/"
                    >
                        <Icon name="grid-1x2" class="me-2" />
                        {$t("menu.dashboard")}
                    </DropdownItem>
                    <DropdownItem
                        active={page.route && page.route.id == "/providers"}
                        href="/providers/"
                    >
                        <Icon name="hdd-network" class="me-2" />
                        {$t("menu.my-providers")}
                    </DropdownItem>
                    <DropdownItem
                        active={page.route && page.route.id == "/watchlist"}
                        href="/watchlist"
                    >
                        <Icon name="clock-history" class="me-2" />
                        {$t("menu.watchlist")}
                    </DropdownItem>
                    <DropdownItem
                        active={page.route && page.route.id?.startsWith("/templates")}
                        href="/templates"
                    >
                        <Icon name="files" class="me-2" />
                        {$t("menu.zone-templates")}
                    </DropdownItem>
                    <DropdownItem divider />
                    <DropdownItem
                        active={page.route && page.route.id == "/providers/features"}
                        href="/providers/features"
                    >
                        <Icon name="buildings" class="me-2" />
                        {$t("menu.provider-features")}
                    </DropdownItem>
                    <DropdownItem
                        active={page.route && page.route.id == "/resolver/[[domain]]"}
                        href="/resolver"
                    >
                        <Icon name="search" class="me-2" />
                        {$t("menu.dns-resolver")}
                    </DropdownItem>
                    <DropdownItem
                        active={page.route && page.route.id == "/whois/[[domain]]"}
                        href="/whois"
                    >
                        <Icon name="info-circle" class="me-2" />
                        {$t("menu.whois")}
                    </DropdownItem>
                    <DropdownItem
                        active={page.route &&
                            (page.route.id == "/checkers" ||
                                page.route.id?.startsWith("/checkers/"))}
                        href="/checkers"
                    >
                        <Icon name="activity" class="me-2" />
                        {$t("menu.checkers")}
                    </DropdownItem>
                    <DropdownItem divider />
                    <DropdownItem active={page.route && page.route.id == "/me"} href="/me">
                        <Icon name="gear" class="me-2" />
                        {$t("menu.my-account")}
                    </DropdownItem>
                    <DropdownItem on:click={() => openReportModal()}>
                        <Icon name="bug" class="me-2" />
                        {$t("menu.report-problem")}
                    </DropdownItem>
                    {#if $userSession.email !== "_no_auth"}
                        <DropdownItem divider />
                        <DropdownItem on:click={logout}>
                            <Icon name="box-arrow-right" class="me-2" />
                            {$t("menu.logout")}
                        </DropdownItem>
                    {/if}
                </DropdownMenu>
            </Dropdown>
        {:else}
            <Button class="btn-sm btn-nav-tool me-md-2" color="link" href="/resolver">
                <Icon name="search" aria-hidden="true" />
                <span class="d-none d-sm-inline ms-1">{$t("menu.dns-resolver")}</span>
            </Button>

            {#if !$appConfig.disable_registration}
                <Button
                    class="d-none d-md-inline-block btn-sm"
                    outline={!page.route || page.route.id != "/register"}
                    color="dark"
                    href="/register"
                >
                    <Icon name="person-plus-fill" aria-hidden="true" />
                    <span class="ms-1">{$t("menu.signup")}</span>
                </Button>
            {/if}
            <Button
                class="d-none d-md-inline-block btn-sm"
                outline={!page.route || page.route.id != "/login"}
                color="primary"
                href="/login"
            >
                <Icon name="person-check-fill" aria-hidden="true" />
                <span class="ms-1">{$t("menu.signin")}</span>
            </Button>
            <Dropdown nav inNavbar>
                <DropdownToggle color="link" size="sm" caret class="btn-nav-tool text-uppercase">
                    {$locale}
                </DropdownToggle>
                <DropdownMenu end>
                    {#each $locales as lang}
                        <DropdownItem active={$locale == lang} on:click={() => ($locale = lang)}>
                            {$t(`locales.${lang}`)}
                        </DropdownItem>
                    {/each}
                </DropdownMenu>
            </Dropdown>
        {/if}
    </Nav>
</Navbar>

<style>
    /* Keep btn-sm height so the navbar does not grow, but give labels room. */
    :global(#nav .btn-sm:not(.btn-icon)) {
        padding-inline: 0.75rem;
    }
    :global(#nav .btn-link) {
        text-decoration: none;
    }
    /* Utility links (resolver) read like nav items, not like hyperlinks. */
    :global(#nav .btn-nav-tool) {
        color: var(--hd-fg-2);
        font-weight: 600;
    }
    :global(#nav .btn-nav-tool:hover),
    :global(#nav .btn-nav-tool:focus-visible),
    :global(#nav .btn-nav-tool.show) {
        color: var(--bs-body-color);
        background-color: rgba(0, 0, 0, 0.05);
    }
</style>
