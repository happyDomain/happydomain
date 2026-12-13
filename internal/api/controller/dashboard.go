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

package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"git.happydns.org/happyDomain/internal/api/middleware"
	"git.happydns.org/happyDomain/model"
)

type DashboardController struct {
	dashboardUC happydns.DashboardUsecase
}

func NewDashboardController(dashboardUC happydns.DashboardUsecase) *DashboardController {
	return &DashboardController{dashboardUC: dashboardUC}
}

// ListDashboardServices lists the services of the given types across all the
// domains of the user.
//
//	@Summary	List services across domains
//	@Schemes
//	@Description	For every domain of the user, list the services of the given types found in its last published zone, with the latest result of each checker that ran on them.
//	@Tags			dashboard
//	@Accept			json
//	@Produce		json
//	@Param			type	query	[]string	true	"Service types to list"	collectionFormat(multi)
//	@Security		securitydefinitions.basic
//	@Success		200	{array}		happydns.DashboardDomain
//	@Failure		400	{object}	happydns.ErrorResponse	"No service type given"
//	@Failure		401	{object}	happydns.ErrorResponse	"Authentication failure"
//	@Failure		500	{object}	happydns.ErrorResponse	"Unable to list the services"
//	@Router			/dashboard/services [get]
func (dc *DashboardController) ListDashboardServices(c *gin.Context) {
	user := middleware.MyUser(c)
	if user == nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"errmsg": "User not defined"})
		return
	}

	types := c.QueryArray("type")
	if len(types) == 0 {
		c.AbortWithStatusJSON(http.StatusBadRequest, happydns.ErrorResponse{Message: "At least one service type is expected."})
		return
	}

	domains, err := dc.dashboardUC.ListServices(user, types)
	if err != nil {
		middleware.ErrorResponse(c, http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, domains)
}
