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

package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// GitAuthRequired is AuthRequired for git clients: they send credentials
// only once challenged, by a 401 carrying WWW-Authenticate. The rest of the
// API must not send that header, or browsers would prompt for credentials.
func GitAuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, ok := c.Get("LoggedUser"); !ok {
			c.Header("WWW-Authenticate", `Basic realm="happyDomain", charset="UTF-8"`)
			c.String(http.StatusUnauthorized, "Authentication required: give an API key of your account as the password.\n")
			c.Abort()
			return
		}

		c.Next()
	}
}

// GitRepositoryName strips the .git suffix from the domain parameter, so
// that a clone of <domain>.git lands in a directory named after the domain.
func GitRepositoryName() gin.HandlerFunc {
	return func(c *gin.Context) {
		for i, p := range c.Params {
			if p.Key == "domain" {
				c.Params[i].Value = strings.TrimSuffix(p.Value, ".git")
			}
		}

		c.Next()
	}
}
