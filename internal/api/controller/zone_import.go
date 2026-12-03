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

// ZoneImportController imports a template, a zone file or the zone of
// another domain into the zone of a domain.
type ZoneImportController struct {
	zoneImportService   happydns.ZoneImportUsecase
	zoneTemplateService happydns.ZoneTemplateUsecase
	domainService       happydns.DomainUsecase
	zoneService         happydns.ZoneUsecase
}

func NewZoneImportController(zoneImportService happydns.ZoneImportUsecase, zoneTemplateService happydns.ZoneTemplateUsecase, domainService happydns.DomainUsecase, zoneService happydns.ZoneUsecase) *ZoneImportController {
	return &ZoneImportController{
		zoneImportService:   zoneImportService,
		zoneTemplateService: zoneTemplateService,
		domainService:       domainService,
		zoneService:         zoneService,
	}
}

// user is the user logged in; it answers the request itself when there is
// none.
func (ic *ZoneImportController) user(c *gin.Context) (*happydns.User, bool) {
	return requireUser(c, true)
}

// ApplyZoneTemplate applies a template to the zone of a domain.
//
//	@Summary	Apply a zone template
//	@Schemes
//	@Description	Apply a template to the zone being edited of a domain, merging its services with those of the zone or overwriting them, as a new revision of the zone. The origin of the zone (SOA and NS records) is kept, unless the template has its own. The zone being edited is kept in the history: a draft is committed first.
//	@Tags			zones
//	@Accept			json
//	@Produce		json
//	@Security		securitydefinitions.basic
//	@Param			domainId	path		string							true	"Domain identifier"
//	@Param			body		body		happydns.ApplyZoneTemplateForm	true	"Template to apply, and how"
//	@Success		200			{object}	happydns.Zone	"The new revision of the zone"
//	@Failure		400			{object}	happydns.ErrorResponse	"Invalid input"
//	@Failure		401			{object}	happydns.ErrorResponse	"Authentication failure"
//	@Failure		404			{object}	happydns.ErrorResponse	"Domain or template not found"
//	@Router			/domains/{domainId}/apply_template [post]
func (ic *ZoneImportController) ApplyZoneTemplate(c *gin.Context) {
	user, ok := ic.user(c)
	if !ok {
		return
	}
	domain := c.MustGet("domain").(*happydns.Domain)

	var form happydns.ApplyZoneTemplateForm
	if err := c.ShouldBindJSON(&form); err != nil {
		middleware.ErrorResponse(c, http.StatusBadRequest, err)
		return
	}

	template, err := ic.zoneTemplateService.GetZoneTemplate(user, form.TemplateId)
	if err != nil {
		middleware.ErrorResponse(c, http.StatusBadRequest, err)
		return
	}

	zone, err := ic.zoneImportService.ApplyZoneTemplate(user, domain, template, form.Mode)
	if err != nil {
		middleware.ErrorResponse(c, http.StatusBadRequest, err)
		return
	}

	c.JSON(http.StatusOK, zone)
}

// ApplyZone applies a zone of another domain of the user to the zone of a
// domain.
//
//	@Summary	Apply the zone of another domain
//	@Schemes
//	@Description	Apply the services of a zone of another domain of the user, but for its origin (SOA and NS records), to the zone being edited of a domain, merging them with those of the zone or overwriting them, as a new revision of the zone. The origin of the zone is kept. The zone being edited is kept in the history: a draft is committed first.
//	@Tags			zones
//	@Accept			json
//	@Produce		json
//	@Security		securitydefinitions.basic
//	@Param			domainId	path		string						true	"Domain identifier"
//	@Param			body		body		happydns.ApplyOtherZoneForm	true	"Zone to apply, and how"
//	@Success		200			{object}	happydns.Zone	"The new revision of the zone"
//	@Failure		400			{object}	happydns.ErrorResponse	"Invalid input"
//	@Failure		401			{object}	happydns.ErrorResponse	"Authentication failure"
//	@Failure		404			{object}	happydns.ErrorResponse	"Domain or zone not found"
//	@Router			/domains/{domainId}/apply_zone [post]
func (ic *ZoneImportController) ApplyZone(c *gin.Context) {
	user, ok := ic.user(c)
	if !ok {
		return
	}
	domain := c.MustGet("domain").(*happydns.Domain)

	var form happydns.ApplyOtherZoneForm
	if err := c.ShouldBindJSON(&form); err != nil {
		middleware.ErrorResponse(c, http.StatusBadRequest, err)
		return
	}

	sourceDomain, source, err := zoneOf(ic.domainService, ic.zoneService, user, form.DomainId, nil)
	if err != nil {
		middleware.ErrorResponse(c, http.StatusBadRequest, err)
		return
	}

	zone, err := ic.zoneImportService.ApplyZone(user, domain, sourceDomain, source, form.Mode)
	if err != nil {
		middleware.ErrorResponse(c, http.StatusBadRequest, err)
		return
	}

	c.JSON(http.StatusOK, zone)
}

// ApplyZoneFile imports a zone file into the zone of a domain.
//
//	@Summary	Import a zone file
//	@Schemes
//	@Description	Import the services of a BIND-style zone file into the zone being edited of a domain, merging them with those of the zone or overwriting them, as a new revision of the zone: the first one of a domain without zone. Its origin (SOA and NS records), if any, replaces the one of the zone; merged, its NS records join those of the zone. The zone being edited is kept in the history: a draft is committed first.
//	@Tags			zones
//	@Accept			multipart/form-data
//	@Produce		json
//	@Security		securitydefinitions.basic
//	@Param			domainId	path		string	true	"Domain identifier"
//	@Param			zone		formData	file	false	"Zone file to import"
//	@Param			text		formData	string	false	"Zone text to import, in place of a file"
//	@Param			mode		formData	string	false	"How to import it; overwrite when not told"	Enums(merge, overwrite)
//	@Success		200			{object}	happydns.Zone	"The new revision of the zone"
//	@Failure		400			{object}	happydns.ErrorResponse	"Invalid input or unable to read the zone file"
//	@Failure		401			{object}	happydns.ErrorResponse	"Authentication failure"
//	@Failure		404			{object}	happydns.ErrorResponse	"Domain not found"
//	@Failure		413			{object}	happydns.ErrorResponse	"Zone file too large"
//	@Router			/domains/{domainId}/zone [post]
func (ic *ZoneImportController) ApplyZoneFile(c *gin.Context) {
	user, ok := ic.user(c)
	if !ok {
		return
	}
	domain := c.MustGet("domain").(*happydns.Domain)

	fd, name, ok := zoneFileFromForm(c)
	if !ok {
		return
	}
	defer fd.Close()

	// Overwriting is what importing a zone file did before a way was told:
	// a client restoring its zone file still gets the zone it sends.
	mode := happydns.ImportMode(c.PostForm("mode"))
	if mode == "" {
		mode = happydns.ImportOverwrite
	}
	zone, err := ic.zoneImportService.ApplyZoneFile(user, domain, fd, name, mode)
	if err != nil {
		middleware.ErrorResponse(c, http.StatusBadRequest, err)
		return
	}

	c.JSON(http.StatusOK, zone)
}
