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

// ZoneImportController applies the templates to the zones of the domains.
type ZoneImportController struct {
	zoneImportService happydns.ZoneImportUsecase
	domainService     happydns.DomainUsecase
	zoneService       happydns.ZoneUsecase
}

func NewZoneImportController(zoneImportService happydns.ZoneImportUsecase, domainService happydns.DomainUsecase, zoneService happydns.ZoneUsecase) *ZoneImportController {
	return &ZoneImportController{
		zoneImportService: zoneImportService,
		domainService:     domainService,
		zoneService:       zoneService,
	}
}

// user is the user logged in; it answers the request itself when there is
// none.
func (ic *ZoneImportController) user(c *gin.Context) (*happydns.User, bool) {
	return requireUser(c, true)
}

// ApplyZoneTemplate applies a template to a zone.
//
//	@Summary	Apply a zone template
//	@Schemes
//	@Description	Apply a template to a zone, merging its services with those of the zone or overwriting them. The origin of the zone (SOA and NS records) is kept, unless the template has its own. A published zone is not changed: an editable zone is derived from it first.
//	@Tags			zones
//	@Accept			json
//	@Produce		json
//	@Security		securitydefinitions.basic
//	@Param			domainId	path		string							true	"Domain identifier"
//	@Param			zoneId		path		string							true	"Zone identifier"
//	@Param			body		body		happydns.ApplyZoneTemplateForm	true	"Template to apply, and how"
//	@Success		200			{object}	happydns.Zone	"The zone changed"
//	@Failure		400			{object}	happydns.ErrorResponse	"Invalid input"
//	@Failure		401			{object}	happydns.ErrorResponse	"Authentication failure"
//	@Failure		404			{object}	happydns.ErrorResponse	"Domain, zone or template not found"
//	@Router			/domains/{domainId}/zone/{zoneId}/apply_template [post]
func (ic *ZoneImportController) ApplyZoneTemplate(c *gin.Context) {
	user, ok := ic.user(c)
	if !ok {
		return
	}
	domain := c.MustGet("domain").(*happydns.Domain)
	zone := c.MustGet("zone").(*happydns.Zone)

	var form happydns.ApplyZoneTemplateForm
	if err := c.ShouldBindJSON(&form); err != nil {
		middleware.ErrorResponse(c, http.StatusBadRequest, err)
		return
	}

	zone, err := ic.zoneImportService.ApplyZoneTemplate(user, domain, zone, form)
	if err != nil {
		middleware.ErrorResponse(c, http.StatusBadRequest, err)
		return
	}

	c.JSON(http.StatusOK, zone)
}
