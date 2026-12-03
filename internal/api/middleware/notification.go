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

	"github.com/gin-gonic/gin"

	"git.happydns.org/happyDomain/model"
)

const (
	ctxKeyNotificationChannelId    = "notification_channel_id"
	ctxKeyNotificationPreferenceId = "notification_preference_id"
)

// notificationIdHandler parses the path parameter param into ctxKey. Whose
// record it names is checked by the usecases, which every endpoint goes
// through.
func notificationIdHandler(param, ctxKey, errmsg string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := happydns.NewIdentifierFromString(c.Param(param))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"errmsg": errmsg})
			return
		}

		c.Set(ctxKey, id)
		c.Next()
	}
}

func NotificationChannelHandler() gin.HandlerFunc {
	return notificationIdHandler("channelId", ctxKeyNotificationChannelId, "Invalid channel ID")
}

// Panics if middleware not installed: wiring bug, not runtime.
func MyNotificationChannelId(c *gin.Context) happydns.Identifier {
	return c.MustGet(ctxKeyNotificationChannelId).(happydns.Identifier)
}

func NotificationPreferenceHandler() gin.HandlerFunc {
	return notificationIdHandler("prefId", ctxKeyNotificationPreferenceId, "Invalid preference ID")
}

func MyNotificationPreferenceId(c *gin.Context) happydns.Identifier {
	return c.MustGet(ctxKeyNotificationPreferenceId).(happydns.Identifier)
}
