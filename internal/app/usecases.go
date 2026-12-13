// This file is part of the happyDomain (R) project.
// Copyright (c) 2020-2024 happyDomain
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

package app

import (
	"context"
	"log"
	"strings"

	checkerPkg "git.happydns.org/happyDomain/internal/dnschecker"
	notifPkg "git.happydns.org/happyDomain/internal/notifier"
	"git.happydns.org/happyDomain/internal/secret"
	"git.happydns.org/happyDomain/internal/usecase"
	authuserUC "git.happydns.org/happyDomain/internal/usecase/authuser"
	backupUC "git.happydns.org/happyDomain/internal/usecase/backup"
	bimiUC "git.happydns.org/happyDomain/internal/usecase/bimi"
	checkerUC "git.happydns.org/happyDomain/internal/usecase/checker"
	dashboardUC "git.happydns.org/happyDomain/internal/usecase/dashboard"
	domainUC "git.happydns.org/happyDomain/internal/usecase/domain"
	domainlogUC "git.happydns.org/happyDomain/internal/usecase/domain_log"
	"git.happydns.org/happyDomain/internal/usecase/domainwatch"
	emailAutoconfigUC "git.happydns.org/happyDomain/internal/usecase/emailautoconfig"
	mtastsUC "git.happydns.org/happyDomain/internal/usecase/mtasts"
	notifUC "git.happydns.org/happyDomain/internal/usecase/notification"
	"git.happydns.org/happyDomain/internal/usecase/orchestrator"
	providerUC "git.happydns.org/happyDomain/internal/usecase/provider"
	serviceUC "git.happydns.org/happyDomain/internal/usecase/service"
	sessionUC "git.happydns.org/happyDomain/internal/usecase/session"
	userUC "git.happydns.org/happyDomain/internal/usecase/user"
	zoneUC "git.happydns.org/happyDomain/internal/usecase/zone"
	zoneServiceUC "git.happydns.org/happyDomain/internal/usecase/zone_service"
	"git.happydns.org/happyDomain/internal/usecase/zoneimport"
	"git.happydns.org/happyDomain/internal/usecase/zonetemplate"
	"git.happydns.org/happyDomain/model"
	"git.happydns.org/happyDomain/pkg/domaininfo"
	"git.happydns.org/happyDomain/pkg/favicon"
	"git.happydns.org/happyDomain/services/abstract"
)

// resolveHostingHost returns the FQDN the CNAMEs pointing at this instance
// should target: ServiceHostingHost, else the deprecated MailAutoconfigHost,
// else the host of ExternalURL.
func resolveHostingHost(cfg *happydns.Options) string {
	if cfg.ServiceHostingHost != "" {
		return cfg.ServiceHostingHost
	}
	if cfg.MailAutoconfigHost != "" {
		return cfg.MailAutoconfigHost
	}
	return cfg.ExternalURL.Hostname()
}

func (app *App) initUsecases() {
	sessionService := sessionUC.NewService(app.store)
	authUserService := authuserUC.NewAuthUserUsecases(
		app.cfg,
		app.mailer,
		app.store,
		sessionService,
	)
	domainLogService := domainlogUC.NewService(app.store)
	providerService := providerUC.NewRestrictedService(app.cfg, app.store, app.guards.Outbound, app.secrets)
	providerAdminService := providerUC.NewService(app.store, nil, app.guards.Outbound, app.cfg.DefaultResolvers, app.secrets)
	serviceService := serviceUC.NewServiceUsecases()
	zoneService := zoneUC.NewZoneUsecases(app.store, serviceService)

	app.initFaviconService()
	app.usecases.providerSpecs = usecase.NewProviderSpecsUsecase(app.faviconService)
	app.usecases.provider = providerService
	app.usecases.providerAdmin = providerAdminService
	app.usecases.providerSettings = usecase.NewProviderSettingsUsecase(app.cfg, app.usecases.provider)
	app.usecases.service = serviceService
	app.usecases.serviceSpecs = usecase.NewServiceSpecsUsecase()
	app.usecases.zone = zoneService
	app.usecases.domainInfo = usecase.NewDomainInfoUsecase(
		domaininfo.GetDomainRDAPInfo,
		domaininfo.GetDomainWhoisInfo,
	)
	app.usecases.domainLog = domainLogService

	abstract.SetServiceHostingHost(resolveHostingHost(app.cfg))
	app.usecases.emailAutoconfig = emailAutoconfigUC.NewUsecase(app.store, zoneService.GetZoneUC)
	app.usecases.mtasts = mtastsUC.NewUsecase(app.store, zoneService.GetZoneUC)
	app.usecases.bimi = bimiUC.NewUsecase(app.store, zoneService.GetZoneUC)

	domainService := domainUC.NewService(
		app.store,
		providerAdminService,
		zoneService.GetZoneUC,
		providerAdminService,
		domainLogService,
	)
	app.usecases.domain = domainService
	app.usecases.domainAdmin = domainService
	app.usecases.zoneService = zoneServiceUC.NewZoneServiceUsecases(
		domainService,
		zoneService.CreateZoneUC,
		serviceService.ValidateServiceUC,
		app.store,
		zoneService,
	)
	app.usecases.zoneTemplate = zonetemplate.NewService(
		app.store,
		serviceService.ValidateServiceUC,
		zoneService,
		app.cfg.ZoneTemplateMaxPerUser,
	)
	app.usecases.zoneImport = zoneimport.NewService(
		serviceService.ValidateServiceUC,
		domainService,
		app.store,
		zoneService.GetZoneUC,
		domainLogService,
	)

	userService := userUC.NewUserUsecases(
		app.store,
		app.newsletter,
		authUserService,
		sessionService,
		app.secrets,
	)
	app.usecases.user = userService
	app.usecases.userAdmin = userService
	// A user deleting their local account deletes the account itself, and
	// with it the keys of its secrets, not only its credentials.
	authUserService.SetOnDeleted(userService.DeleteUserByID)
	app.usecases.authentication = usecase.NewAuthenticationUsecase(app.cfg, app.store, app.usecases.user)
	app.usecases.authUser = authUserService
	app.usecases.authUserAdmin = authUserService
	app.usecases.resolver = usecase.NewResolverUsecase(app.cfg, app.guards.Resolver, app.guards.Outbound)
	app.usecases.session = sessionService

	app.usecases.orchestrator = orchestrator.NewOrchestrator(
		domainLogService,
		domainService,
		providerAdminService,
		zoneService.ListRecordsUC,
		providerAdminService,
		zoneService.CreateZoneUC,
		zoneService.GetZoneUC,
		providerAdminService,
		zoneService.UpdateZoneUC,
	)

	// Checker system.
	checkerPkg.SetHTTPTimeout(app.cfg.CheckerHTTPTimeout)
	app.usecases.checkerOptionsUC = checkerUC.NewCheckerOptionsUsecase(app.store, app.store).
		WithDiscoveryEntryStore(app.store).
		WithAdminOptions(app.cfg.CheckerAdminOptions).
		WithSecrets(app.secrets)
	app.usecases.checkerPlanUC = checkerUC.NewCheckPlanUsecase(app.store)
	app.usecases.checkerStatusUC = checkerUC.NewCheckStatusUsecase(app.store, app.store, app.store, app.store, app.usecases.checkerOptionsUC)
	app.usecases.checkerEngine = checkerUC.NewCheckerEngine(
		app.usecases.checkerOptionsUC,
		app.store,
		app.store,
		app.store,
		app.store,
		app.store,
		app.store,
	)
	// Build the user-level gate so paused or long-inactive users do not
	// get checked. The same user resolver is reused by the janitor for
	// per-user retention overrides.
	app.usecases.checkerUserGater = checkerUC.NewUserGater(app.store, app.cfg.CheckerInactivityPauseDays, app.cfg.CheckerMaxChecksPerDay)
	app.usecases.checkerScheduler = checkerUC.NewScheduler(
		app.usecases.checkerEngine,
		app.cfg.CheckerMaxConcurrency,
		app.store, app.store, app.store, app.store,
		app.usecases.checkerUserGater.AllowWithInterval,
		app.usecases.checkerUserGater.IncrementUsage,
	)
	app.usecases.checkerPlannedUC = checkerUC.NewPlannedExecutionsUsecase(app.usecases.checkerScheduler, app.usecases.checkerUserGater)
	app.usecases.checkerTriggerUC = checkerUC.NewManualTriggerUsecase(app.usecases.checkerEngine, app.usecases.checkerUserGater, app.cfg.CheckerCountManualTriggers)

	// Invalidate the scheduler's user gate cache whenever a user is updated
	// (e.g. login refreshing LastSeen, admin toggling SchedulingPaused).
	userService.SetOnUserChanged(func(id happydns.Identifier) {
		app.usecases.checkerUserGater.Invalidate(id.String())
	})

	// Retention janitor.
	app.usecases.checkerJanitor = checkerUC.NewJanitor(
		app.store,
		app.store,
		app.store,
		app.store,
		app.store,
		checkerUC.DefaultRetentionPolicy(app.cfg.CheckerRetentionDays),
		app.cfg.CheckerJanitorInterval,
	)

	// Wire scheduler notifications for incremental queue updates.
	domainService.SetSchedulerNotifier(app.usecases.checkerScheduler)
	app.usecases.orchestrator.SetSchedulerNotifier(app.usecases.checkerScheduler)

	// Notification system: dispatcher fans out checker results to user
	// channels (email/webhook/UnifiedPush) based on per-target preferences.
	baseURL := app.cfg.GetBaseURL()
	registry := notifPkg.NewRegistry(app.secrets)
	registry.Register(notifPkg.Adapt(notifPkg.NewEmailSender(app.mailer, baseURL), app.guards.Outbound))
	registry.Register(notifPkg.Adapt(notifPkg.NewWebhookSender(baseURL, app.guards.Outbound), app.guards.Outbound))
	registry.Register(notifPkg.Adapt(notifPkg.NewUnifiedPushSender(baseURL, app.guards.Outbound), app.guards.Outbound))
	if app.cfg.NotificationChannelTypes != nil {
		types := make([]happydns.NotificationChannelType, 0, len(app.cfg.NotificationChannelTypes))
		for _, t := range app.cfg.NotificationChannelTypes {
			types = append(types, happydns.NotificationChannelType(t))
		}
		registry.Restrict(types)
		log.Printf("Notification channel types enabled: %v", registry.Types())
	}
	app.usecases.notificationRegistry = registry
	app.usecases.notificationChannels = notifUC.NewChannelUsecase(app.store, app.store, registry)
	app.usecases.notificationPrefs = notifUC.NewPreferenceUsecase(app.store, app.store)
	app.usecases.notificationHistory = notifUC.NewHistoryUsecase(app.store)
	app.usecases.keystores = usecase.NewKeystoreUsecase(app.secrets, app.secretHolders()).
		WithLoginPasswords(authUserService)
	if app.cfg.EnableKeystoreExtraction {
		app.usecases.keystores.WithExtraction()
	}
	authUserService.SetOnPasswordChanged(app.usecases.keystores.PasswordChanged)
	app.usecases.backup = backupUC.NewUsecase(app.store, app.secrets, backupUC.WithChannelRedactor(registry))
	resolver := notifUC.NewResolver(app.store, app.store)
	pool := notifUC.NewPool(registry, app.store)
	tester := notifUC.NewTester(registry)
	stateLocker := notifUC.NewStateLocker()
	ack := notifUC.NewAckService(app.store, stateLocker)
	app.usecases.notificationDispatcher = notifUC.NewDispatcher(
		app.store,
		app.store,
		app.store,
		app.store,
		resolver,
		pool,
		tester,
		ack,
		stateLocker,
	)
	if cb, ok := app.usecases.checkerEngine.(checkerUC.ExecutionCallbackSetter); ok {
		cb.SetExecutionCallback(app.usecases.notificationDispatcher.OnExecutionComplete)
	}

	// Domain watchlist: follows domains users do not manage, through the
	// same lookup chain as the WHOIS page, and tells them of their phase
	// changes through their notification channels.
	domainWatch := domainwatch.NewService(
		app.store,
		app.store,
		func(ctx context.Context, name string) (*domaininfo.DomainInfo, error) {
			return app.usecases.domainInfo.GetDomainInfo(ctx, happydns.Origin(name))
		},
		app.usecases.notificationDispatcher,
		app.cfg.DomainWatchMaxPerUser,
	)
	app.usecases.domainWatch = domainWatch
	app.usecases.domainWatchWorker = domainwatch.NewWorker(domainWatch)

	app.usecases.dashboard = dashboardUC.NewUsecase(app.usecases.domain, app.usecases.zone, app.usecases.checkerStatusUC)
}

// initFaviconService builds the icon fetching chain from the configuration. As
// with the outbound allow-lists, an unusable list stops happyDomain here rather
// than turning into icons that silently never load.
func (app *App) initFaviconService() {
	faviconService, err := favicon.NewFaviconService(app.guards.Outbound.HTTPClient(favicon.FetchTimeout), app.cfg.FaviconSources)
	if err != nil {
		log.Fatalf("Invalid -favicon-source: %s", err)
	}

	app.faviconService = faviconService

	if faviconService == nil {
		log.Printf("Favicon sources: none (no icon will be fetched)")
	} else {
		log.Printf("Favicon sources: %s", strings.Join(faviconService.Sources(), ", "))
	}
}

// secretHolders returns the types of object holding secrets, by type.
func (app *App) secretHolders() map[string]usecase.SecretHolder {
	return map[string]usecase.SecretHolder{
		providerUC.SecretObjectType:       providerUC.NewService(app.store, nil, app.guards.Outbound, app.cfg.DefaultResolvers, app.secrets),
		notifPkg.SecretObjectType:         notifUC.NewChannelSecrets(app.store, app.usecases.notificationRegistry),
		checkerUC.OptionsSecretObjectType: checkerUC.NewCheckerOptionsSecrets(app.store, app.secrets),
		secret.SafeSecretObjectType:       app.secrets.SafeSecrets(),
	}
}
