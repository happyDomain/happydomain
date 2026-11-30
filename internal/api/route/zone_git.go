// This file is part of the happyDomain (R) project.
// Copyright (c) 2020-2026 happyDomain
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
	"github.com/gin-gonic/gin"

	"git.happydns.org/happyDomain/internal/api/controller"
	"git.happydns.org/happyDomain/internal/api/middleware"
	"git.happydns.org/happyDomain/internal/usecase/zonegit"
	"git.happydns.org/happyDomain/model"
)

// DeclareZoneGitRoutes serves the history of each domain as a read-only git
// repository, at /api/git/<domain>.git, where <domain> is the domain name
// or, when the account holds it twice, its identifier.
func DeclareZoneGitRoutes(cfg *happydns.Options, router *gin.RouterGroup, dep Dependencies) {
	gitRoutes := router.Group("/api/git/:domain")

	if cfg.NoAuth {
		gitRoutes.Use(middleware.NoAuthMiddleware(dep.Authentication))
	} else {
		gitRoutes.Use(middleware.JwtAuthMiddleware(dep.Authentication, cfg.JWTSigningMethod, cfg.JWTSecretKey))
		gitRoutes.Use(middleware.SessionMiddleware(dep.Authentication))
	}
	gitRoutes.Use(middleware.GitAuthRequired())
	gitRoutes.Use(middleware.GitRepositoryName())
	gitRoutes.Use(middleware.DomainHandler(dep.Domain, true))

	zgc := controller.NewZoneGitController(zonegit.NewUsecase(dep.Zone, dep.User))
	gitRoutes.GET("/info/refs", zgc.InfoRefs)
	gitRoutes.POST("/git-upload-pack", zgc.UploadPack)
}
