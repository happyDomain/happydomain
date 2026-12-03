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

package controller

import (
	"github.com/gin-gonic/gin"

	apicontroller "git.happydns.org/happyDomain/internal/api/controller"
	happydns "git.happydns.org/happyDomain/model"
)

// ServiceController serves the services of a zone to the administrator, through
// the controller of the user API: the admin routes only locate the subdomain
// of the service beforehand (middleware.ServiceSubdomainHandler). Its methods
// only carry the documentation of the admin API, which swag reads from this
// package alone.
type ServiceController struct {
	*apicontroller.ServiceController
}

func NewServiceController(zoneServiceUC happydns.ZoneServiceUsecase) *ServiceController {
	return &ServiceController{
		apicontroller.NewServiceController(zoneServiceUC),
	}
}

// DeleteZoneService removes a service from the given zone.
//
//	@Summary		Delete a service from zone
//	@Schemes
//	@Description	Remove the specified service from the zone.
//	@Tags			zones
//	@Accept			json
//	@Produce		json
//	@Param			uid			path		string	false	"User ID or email"
//	@Param			pid			path		string	false	"Provider identifier"
//	@Param			domain		path		string	true	"Domain identifier"
//	@Param			zoneid		path		string	true	"Zone identifier"
//	@Param			serviceid	path		string	true	"Service identifier"
//	@Success		200			{object}	happydns.Zone
//	@Failure		404			{object}	happydns.ErrorResponse	"Service or zone not found"
//	@Failure		500			{object}	happydns.ErrorResponse	"Unable to remove service"
//	@Router			/domains/{domain}/zones/{zoneid}/services/{serviceid} [delete]
//	@Router			/users/{uid}/domains/{domain}/zones/{zoneid}/services/{serviceid} [delete]
//	@Router			/users/{uid}/providers/{pid}/domains/{domain}/zones/{zoneid}/services/{serviceid} [delete]
func (sc *ServiceController) DeleteZoneService(c *gin.Context) {
	sc.ServiceController.DeleteZoneService(c)
}

// GetZoneService retrieves a specific service from the zone.
//
//	@Summary		Get service information
//	@Schemes
//	@Description	Retrieve the specified service from the zone.
//	@Tags			zones
//	@Accept			json
//	@Produce		json
//	@Param			uid			path		string	false	"User ID or email"
//	@Param			pid			path		string	false	"Provider identifier"
//	@Param			domain		path		string	true	"Domain identifier"
//	@Param			zoneid		path		string	true	"Zone identifier"
//	@Param			serviceid	path		string	true	"Service identifier"
//	@Success		200			{object}	happydns.Service
//	@Failure		404			{object}	happydns.ErrorResponse	"Service or zone not found"
//	@Router			/domains/{domain}/zones/{zoneid}/services/{serviceid} [get]
//	@Router			/users/{uid}/domains/{domain}/zones/{zoneid}/services/{serviceid} [get]
//	@Router			/users/{uid}/providers/{pid}/domains/{domain}/zones/{zoneid}/services/{serviceid} [get]
func (sc *ServiceController) GetZoneService(c *gin.Context) {
	sc.ServiceController.GetZoneService(c)
}

// UpdateZoneService updates an existing service in the zone.
//
//	@Summary		Update a service
//	@Schemes
//	@Description	Update the configuration of an existing service in the zone.
//	@Tags			zones
//	@Accept			json
//	@Produce		json
//	@Param			uid			path		string					false	"User ID or email"
//	@Param			pid			path		string					false	"Provider identifier"
//	@Param			domain		path		string					true	"Domain identifier"
//	@Param			zoneid		path		string					true	"Zone identifier"
//	@Param			serviceid	path		string					true	"Service identifier"
//	@Param			body		body		happydns.Service	true	"Updated service object"
//	@Success		200			{object}	happydns.Zone
//	@Failure		400			{object}	happydns.ErrorResponse	"Invalid input or service ID mismatch"
//	@Failure		404			{object}	happydns.ErrorResponse	"Service or zone not found"
//	@Failure		500			{object}	happydns.ErrorResponse	"Unable to update service"
//	@Router			/domains/{domain}/zones/{zoneid}/services/{serviceid} [put]
//	@Router			/users/{uid}/domains/{domain}/zones/{zoneid}/services/{serviceid} [put]
//	@Router			/users/{uid}/providers/{pid}/domains/{domain}/zones/{zoneid}/services/{serviceid} [put]
func (sc *ServiceController) UpdateZoneService(c *gin.Context) {
	sc.ServiceController.UpdateZoneService(c)
}
