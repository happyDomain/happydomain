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

package route

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	ratelimit "github.com/JGLTechnologies/gin-rate-limit"

	"git.happydns.org/happyDomain/internal/api/controller"
	"git.happydns.org/happyDomain/internal/api/middleware"
	"git.happydns.org/happyDomain/internal/netguard"
	"git.happydns.org/happyDomain/internal/usecase"
	checkerUC "git.happydns.org/happyDomain/internal/usecase/checker"
	notifUC "git.happydns.org/happyDomain/internal/usecase/notification"
	happydns "git.happydns.org/happyDomain/model"
	"git.happydns.org/happyDomain/pkg/favicon"
)

// Dependencies holds all use cases required to register the public API routes.
// It is a plain struct - no methods, no interface - constructed once in app.go.
type Dependencies struct {
	Backup                happydns.BackupUsecase
	Authentication        happydns.AuthenticationUsecase
	AuthUser              happydns.AuthUserUsecase
	CaptchaVerifier       happydns.CaptchaVerifier
	Domain                happydns.DomainUsecase
	DomainInfo            happydns.DomainInfoUsecase
	DomainLog             happydns.DomainLogUsecase
	DomainWatch           happydns.DomainWatchUsecase
	EmailAutoconfig       happydns.EmailAutoconfigUsecase
	MTASTS                happydns.MTASTSUsecase
	BIMI                  happydns.BIMIUsecase
	FailureTracker        happydns.FailureTracker
	FaviconService        *favicon.FaviconService
	OutboundGuard         *netguard.Guard
	Provider              happydns.ProviderUsecase
	ProviderSettings      happydns.ProviderSettingsUsecase
	ProviderSpecs         happydns.ProviderSpecsUsecase
	RemoteZoneImporter    happydns.RemoteZoneImporterUsecase
	Resolver              happydns.ResolverUsecase
	Service               happydns.ServiceUsecase
	ServiceSpecs          happydns.ServiceSpecsUsecase
	Session               happydns.SessionUsecase
	User                  happydns.UserUsecase
	Zone                  happydns.ZoneUsecase
	ZoneCorrectionApplier happydns.ZoneCorrectionApplierUsecase
	ZoneImport            happydns.ZoneImportUsecase
	ZoneService           happydns.ZoneServiceUsecase
	ZoneTemplate          happydns.ZoneTemplateUsecase

	CheckerEngine       happydns.CheckerEngine
	CheckerOptionsUC    *checkerUC.CheckerOptionsUsecase
	CheckPlanUC         *checkerUC.CheckPlanUsecase
	CheckStatusUC       *checkerUC.CheckStatusUsecase
	PlannedExecutionsUC *checkerUC.PlannedExecutionsUsecase
	ManualTriggerUC     *checkerUC.ManualTriggerUsecase
	CheckShareUC        *checkerUC.CheckShareUsecase

	Keystores *usecase.KeystoreUsecase

	NotificationDispatcher *notifUC.Dispatcher
	NotificationChannelUC  *notifUC.ChannelUsecase
	NotificationPrefUC     *notifUC.PreferenceUsecase
	NotificationHistoryUC  *notifUC.HistoryUsecase
}

//	@title			happyDomain API
//	@version		0.1
//	@description	Finally a simple interface for domain names.

//	@contact.name	happyDomain team
//	@contact.email	contact+api@happydomain.org

//	@license.name	GNU Affero General Public License v3.0 or later
//	@license.url	https://spdx.org/licenses/AGPL-3.0-or-later.html

//	@host		localhost:8081
//	@BasePath	/api

//	@securityDefinitions.basic	BasicAuth

//	@securityDefinitions.apikey	ApiKeyAuth
//	@in							header
//	@name						Authorization
//	@description				Description for what is this security definition being used

// perClientRateLimiter builds a middleware allowing limit requests per minute
// and per client, for the unauthenticated endpoints that make happyDomain reach
// out to a destination the caller chose.
func perClientRateLimiter(limit uint) gin.HandlerFunc {
	store := ratelimit.InMemoryStore(&ratelimit.InMemoryOptions{
		Rate:  time.Minute,
		Limit: limit,
	})

	return ratelimit.RateLimiter(store, &ratelimit.Options{
		ErrorHandler: func(c *gin.Context, info ratelimit.Info) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, happydns.ErrorResponse{
				Message: "Too many requests. Please try again later.",
			})
		},
		KeyFunc: middleware.ClientKey,
	})
}

func DeclareRoutes(cfg *happydns.Options, router *gin.RouterGroup, dep Dependencies) {
	baseRoutes := router.Group("")

	declareRouteSwagger(cfg, baseRoutes)

	// Nothing of the API is kept by a cache unless a route says otherwise.
	apiRoutes := router.Group("/api", middleware.NoStore())

	lc := DeclareAuthenticationRoutes(
		cfg,
		baseRoutes,
		apiRoutes,
		dep.Authentication,
		dep.CaptchaVerifier,
		dep.FailureTracker,
	)
	if dep.Keystores != nil {
		lc.WithKeystores(dep.Keystores)
	}
	auc := DeclareAuthUserRoutes(apiRoutes, dep.AuthUser, lc)

	// The registration data lookups query the registries: the WHOIS page and
	// the watchlist share a single per-client budget.
	lookupRL := perClientRateLimiter(10)
	DeclareDomainInfoRoutes(apiRoutes.Group("/domaininfo/:domain", lookupRL), dep.DomainInfo)
	DeclareFaviconRoutes(apiRoutes.Group("/favicon", perClientRateLimiter(60)), dep.FaviconService)

	// The endpoints serving content for the domains happyDomain hosts are
	// public and unauthenticated, so they share a single per-client budget.
	hostingRL := perClientRateLimiter(30)
	DeclareEmailAutoconfigRoutes(baseRoutes, hostingRL, dep.EmailAutoconfig)
	DeclareMTASTSRoutes(baseRoutes, hostingRL, dep.MTASTS)
	DeclareBIMIRoutes(baseRoutes, hostingRL, dep.BIMI)
	DeclareCaddyRoutes(apiRoutes, hostingRL, dep.EmailAutoconfig, dep.MTASTS, dep.BIMI)

	DeclareProviderSpecsRoutes(apiRoutes, dep.ProviderSpecs)
	DeclareRegistrationRoutes(apiRoutes, dep.AuthUser, dep.CaptchaVerifier)
	DeclareResolverRoutes(apiRoutes, dep.Resolver)
	DeclareServiceSpecsRoutes(apiRoutes, dep.ServiceSpecs)
	DeclareUserRecoveryRoutes(apiRoutes, dep.AuthUser, auc)
	DeclareVersionRoutes(apiRoutes)

	// Below apiRoutes, so that it shares its no-store.
	apiAuthRoutes := apiRoutes.Group("")

	if cfg.NoAuth {
		apiAuthRoutes.Use(middleware.NoAuthMiddleware(dep.Authentication))
	} else {
		apiAuthRoutes.Use(middleware.JwtAuthMiddleware(dep.Authentication, cfg.JWTSigningMethod, cfg.JWTSecretKey))
		apiAuthRoutes.Use(middleware.SessionMiddleware(dep.Authentication))
	}
	apiAuthRoutes.Use(middleware.AuthRequired())
	apiAuthRoutes.Use(middleware.KeystoreChoice())
	apiAuthRoutes.Use(middleware.UnlockScope())

	// Initialize checker controller if checker engine is available.
	var cc *controller.CheckerController
	if dep.CheckerEngine != nil {
		cc = DeclareCheckerRoutes(
			apiAuthRoutes,
			dep.CheckerEngine,
			dep.CheckerOptionsUC,
			dep.CheckPlanUC,
			dep.CheckStatusUC,
			dep.PlannedExecutionsUC,
			dep.ManualTriggerUC,
		)
		if dep.CheckShareUC != nil {
			cc.SetShareUsecase(dep.CheckShareUC)
			DeclareSharedCheckRoutes(apiRoutes, cc, perClientRateLimiter(60))
		}
	}

	// Initialize notification controller if dispatcher is available.
	var nc *controller.NotificationController
	if dep.NotificationDispatcher != nil {
		nc = DeclareNotificationRoutes(
			apiAuthRoutes,
			dep.NotificationDispatcher,
			dep.NotificationChannelUC,
			dep.NotificationPrefUC,
			dep.NotificationHistoryUC,
		)
	}

	DeclareAuthenticationCheckRoutes(apiAuthRoutes, lc)
	DeclareDomainRoutes(
		apiAuthRoutes,
		dep.Domain,
		dep.DomainLog,
		dep.RemoteZoneImporter,
		dep.Zone,
		dep.ZoneCorrectionApplier,
		dep.ZoneService,
		dep.Service,
		cc,
		dep.CheckStatusUC,
		dep.DomainInfo,
		nc,
		dep.OutboundGuard,
	)
	if dep.DomainWatch != nil {
		DeclareDomainWatchRoutes(apiAuthRoutes, lookupRL, dep.DomainWatch)
	}
	if dep.ZoneTemplate != nil {
		DeclareZoneTemplateRoutes(apiAuthRoutes, dep.ZoneTemplate, dep.Domain, dep.Zone)
	}
	if dep.ZoneImport != nil {
		DeclareZoneImportRoutes(apiAuthRoutes, dep.ZoneImport, dep.ZoneTemplate, dep.Domain, dep.Zone)
	}
	DeclareProviderRoutes(apiAuthRoutes, dep.Provider)
	DeclareProviderSettingsRoutes(apiAuthRoutes, dep.ProviderSettings, dep.Provider)
	DeclareRecordRoutes(apiAuthRoutes)
	DeclareResolverAuthRoutes(apiAuthRoutes, dep.Resolver)
	DeclareUsersRoutes(apiAuthRoutes, dep.User, dep.Backup, lc)
	DeclareSessionRoutes(apiAuthRoutes, dep.Session)
	if dep.Keystores != nil {
		DeclareKeystoreRoutes(apiAuthRoutes, dep.Keystores)
	}
}
