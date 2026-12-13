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
	"github.com/gin-gonic/gin"

	"git.happydns.org/happyDomain/internal/api/controller"
	"git.happydns.org/happyDomain/internal/api/middleware"
	checkerUC "git.happydns.org/happyDomain/internal/usecase/checker"
	happydns "git.happydns.org/happyDomain/model"
)

func DeclareZoneRoutes(
	router *gin.RouterGroup,
	zoneUC happydns.ZoneUsecase,
	domainUC happydns.DomainUsecase,
	zoneCorrApplier happydns.ZoneCorrectionApplierUsecase,
	zoneServiceUC happydns.ZoneServiceUsecase,
	serviceUC happydns.ServiceUsecase,
	cc *controller.CheckerController,
	nc *controller.NotificationController,
) {
	var checkStatusUC *checkerUC.CheckStatusUsecase
	if cc != nil {
		checkStatusUC = cc.StatusUC()
	}

	zc := controller.NewZoneController(
		zoneUC,
		zoneServiceUC,
		domainUC,
		zoneCorrApplier,
		checkStatusUC,
	)

	apiZonesRoutes := router.Group("/zone/:zoneid")
	apiZonesRoutes.Use(middleware.ZoneHandler(zoneUC))

	apiZonesRoutes.GET("", zc.GetZone)

	apiZonesRoutes.POST("/diff/:oldzoneid", zc.DiffZonesHandler, zc.DiffZones)
	apiZonesRoutes.POST("/diff/:oldzoneid/summary", zc.DiffZonesHandler, zc.DiffZonesSummary)
	apiZonesRoutes.GET("/export", zc.ExportZone)
	apiZonesRoutes.POST("/prepare_changes", zc.PrepareZoneCorrections)
	apiZonesRoutes.POST("/apply_changes", zc.ApplyZoneCorrections)

	apiZonesSubdomainRoutes := apiZonesRoutes.Group("/:subdomain")
	apiZonesSubdomainRoutes.Use(middleware.SubdomainHandler)
	apiZonesSubdomainRoutes.GET("", zc.GetZoneSubdomain)

	DeclareZoneServiceRoutes(
		apiZonesRoutes,
		apiZonesSubdomainRoutes,
		zc,
		zoneServiceUC,
		serviceUC,
		cc,
		nc,
	)

	apiZonesRoutes.POST("/records", zc.AddRecords)
	apiZonesRoutes.POST("/records/delete", zc.DeleteRecords)
	apiZonesRoutes.PATCH("/records", zc.UpdateRecord)
}
