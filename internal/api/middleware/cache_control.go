// This file is part of the happyDomain (R) project.
// Copyright (c) 2026 happyDomain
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
	"time"

	"github.com/gin-gonic/gin"
)

// NoStore forbids any cache to keep the response: the default of the whole
// API, whose answers are personal data.
//
// Do not loosen it to let the web interface work offline: a `private` answer
// lands in the HTTP cache of the browser whenever the service worker does not
// handle the request (hard reload, first visit, no service worker), and no
// logout can purge that cache. The service worker keeps what it needs in its
// own cache, which it purges, choosing the routes from its own list in
// web/src/lib/offline-cache.ts, whatever this header says.
func NoStore() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Next()
	}
}

// ServePublicData writes data and lets any cache keep it for maxAge, so that
// the browser does not ask for it again, with or without the service worker.
// Only for what is the same for every user, such as icons. Set with the
// successful answer alone, so that an error is never kept; it overrides
// NoStore.
func ServePublicData(c *gin.Context, maxAge time.Duration, contentType string, data []byte) {
	setPublicCache(c, maxAge)
	c.Data(http.StatusOK, contentType, data)
}

func setPublicCache(c *gin.Context, maxAge time.Duration) {
	c.Header("Cache-Control", fmt.Sprintf("public, max-age=%d", int(maxAge.Seconds())))
}
