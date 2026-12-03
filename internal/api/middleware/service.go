// This file is part of the happyDomain (R) project.
// Copyright (c) 2020-2025 happyDomain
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

package middleware

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"git.happydns.org/happyDomain/model"
)

func ServiceIdHandler(suService happydns.ServiceUsecase) gin.HandlerFunc {
	return func(c *gin.Context) {
		serviceid, err := happydns.NewIdentifierFromString(c.Param("serviceid"))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"errmsg": fmt.Sprintf("Bad service identifier: %s", err.Error())})
			return
		}

		c.Set("serviceid", serviceid)

		c.Next()
	}
}

// ServiceSubdomainHandler finds, in the zone of the context, the subdomain of
// the service selected by ServiceIdHandler, for routes that do not carry it in
// their path, and keeps the service found in the context. It answers 404 when
// the zone holds no such service.
func ServiceSubdomainHandler(c *gin.Context) {
	zone := c.MustGet("zone").(*happydns.Zone)
	serviceid := c.MustGet("serviceid").(happydns.Identifier)

	subdomain, svc := zone.FindService(serviceid)
	if svc == nil {
		ErrorResponse(c, http.StatusNotFound, fmt.Errorf("Service not found"))
		return
	}

	c.Set("subdomain", subdomain)
	c.Set("service", svc)

	c.Next()
}
