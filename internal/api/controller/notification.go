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
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"git.happydns.org/happyDomain/internal/api/middleware"
	notifPkg "git.happydns.org/happyDomain/internal/notifier"
	"git.happydns.org/happyDomain/internal/secret"
	notifUC "git.happydns.org/happyDomain/internal/usecase/notification"
	"git.happydns.org/happyDomain/model"
)

// Bounds the persisted annotation to prevent state bloat.
const maxAnnotationLength = 1024

// Storage errors may contain keys/internals; never echo them back.
func internalError(c *gin.Context, err error) {
	log.Printf("notification controller: %v", err)
	c.AbortWithStatusJSON(http.StatusInternalServerError, happydns.ErrorResponse{
		Message: "internal server error",
	})
}

// notificationError answers what a notification usecase failed with. Only
// errors the owner can fix are detailed: the others may name a safe, so they
// go to the logs only.
func notificationError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, happydns.ErrNotificationChannelNotFound), errors.Is(err, happydns.ErrNotificationPreferenceNotFound):
		middleware.ErrorResponse(c, http.StatusNotFound, err)
	// Before ErrChannelSecretsUnavailable, which also matches it: this one
	// is the user's to fix.
	case errors.Is(err, secret.ErrRedactedSecret):
		c.AbortWithStatusJSON(http.StatusBadRequest, happydns.ErrorResponse{
			Message: "a secret of this channel was sent as the placeholder, with no stored value to stand for: enter it again",
		})
	// Before ErrChannelSecretsUnavailable too, which wraps it when the
	// keystore of a stored secret is locked: answered 423 with its form.
	case errors.Is(err, happydns.ErrKeystoreLocked):
		middleware.ErrorResponse(c, http.StatusBadRequest, err)
	case errors.Is(err, notifPkg.ErrChannelSecretsUnavailable):
		internalError(c, err)
	case keystoreChosen(err), secret.IsReferenceError(err):
		middleware.ErrorResponse(c, http.StatusBadRequest, err)
	// Before HTTPError, which it implements: its message may name a safe.
	case errors.As(err, new(happydns.InternalError)):
		internalError(c, err)
	// The errors that carry their own status and message for the user.
	case errors.As(err, new(happydns.HTTPError)):
		middleware.ErrorResponse(c, http.StatusBadRequest, err)
	default:
		internalError(c, err)
	}
}

type NotificationController struct {
	dispatcher *notifUC.Dispatcher
	channels   *notifUC.ChannelUsecase
	prefs      *notifUC.PreferenceUsecase
	history    *notifUC.HistoryUsecase
}

func NewNotificationController(
	dispatcher *notifUC.Dispatcher,
	channels *notifUC.ChannelUsecase,
	prefs *notifUC.PreferenceUsecase,
	history *notifUC.HistoryUsecase,
) *NotificationController {
	return &NotificationController{
		dispatcher: dispatcher,
		channels:   channels,
		prefs:      prefs,
		history:    history,
	}
}

// @Summary	List supported notification channel types
// @Tags		notifications
// @Produce	json
// @Success	200	{array}	string
// @Router		/notifications/channel-types [get]
func (nc *NotificationController) ListChannelTypes(c *gin.Context) {
	c.JSON(http.StatusOK, nc.channels.ChannelTypes())
}

// @Summary	List notification channels
// @Tags		notifications
// @Produce	json
// @Success	200	{array}		happydns.NotificationChannel
// @Router		/notifications/channels [get]
func (nc *NotificationController) ListChannels(c *gin.Context) {
	channels, err := nc.channels.ListChannels(middleware.MyUser(c))
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, channels)
}

// @Summary	Create a notification channel
// @Tags		notifications
// @Accept		json
// @Produce	json
// @Param		body	body		happydns.NotificationChannel	true	"Channel configuration"
// @Param		keystore	query	string	false	"Keystore the secrets of the object go to, moving those stored elsewhere: see /keystores"
// @Success	201		{object}	happydns.NotificationChannel
// @Router		/notifications/channels [post]
func (nc *NotificationController) CreateChannel(c *gin.Context) {
	var ch happydns.NotificationChannel
	if err := c.ShouldBindJSON(&ch); err != nil {
		middleware.ErrorResponse(c, http.StatusBadRequest, err)
		return
	}

	created, err := nc.channels.CreateChannel(c.Request.Context(), middleware.MyUser(c), &ch)
	if err != nil {
		notificationError(c, err)
		return
	}
	c.JSON(http.StatusCreated, created)
}

// @Summary	Get a notification channel
// @Tags		notifications
// @Produce	json
// @Param		channelId	path		string	true	"Channel ID"
// @Success	200			{object}	happydns.NotificationChannel
// @Router		/notifications/channels/{channelId} [get]
func (nc *NotificationController) GetChannel(c *gin.Context) {
	ch, err := nc.channels.ShowChannel(middleware.MyUser(c), middleware.MyNotificationChannelId(c))
	if err != nil {
		notificationError(c, err)
		return
	}
	c.JSON(http.StatusOK, ch)
}

// Absent body fields are preserved so omitting one (e.g. "enabled") doesn't silently zero it.
//
//	@Summary	Update a notification channel
//	@Tags		notifications
//	@Accept		json
//	@Produce	json
//	@Param		channelId	path		string							true	"Channel ID"
//	@Param		body		body		happydns.NotificationChannel	true	"Channel configuration"
//	@Param		keystore	query	string	false	"Keystore the secrets of the object go to, moving those stored elsewhere: see /keystores"
//	@Success	200			{object}	happydns.NotificationChannel
//	@Failure	400			{object}	happydns.ErrorResponse	"Type of the channel changed"
//	@Router		/notifications/channels/{channelId} [put]
func (nc *NotificationController) UpdateChannel(c *gin.Context) {
	// Read before the usecase takes the channel lock: a slow client must not
	// hold it.
	body, err := c.GetRawData()
	if err != nil {
		middleware.ErrorResponse(c, http.StatusBadRequest, err)
		return
	}

	// Bound onto the stored channel, so fields absent from the body are kept.
	var bindErr error
	updated, err := nc.channels.UpdateChannel(c.Request.Context(), middleware.MyUser(c), middleware.MyNotificationChannelId(c), func(ch *happydns.NotificationChannel) error {
		bindErr = binding.JSON.BindBody(body, ch)
		return bindErr
	})
	if bindErr != nil {
		middleware.ErrorResponse(c, http.StatusBadRequest, bindErr)
		return
	}
	if err != nil {
		notificationError(c, err)
		return
	}
	c.JSON(http.StatusOK, updated)
}

// @Summary	Delete a notification channel
// @Tags		notifications
// @Param		channelId	path	string	true	"Channel ID"
// @Success	204
// @Failure	409	{object}	happydns.ErrorResponse	"Channel used by a notification preference"
// @Router		/notifications/channels/{channelId} [delete]
func (nc *NotificationController) DeleteChannel(c *gin.Context) {
	if err := nc.channels.DeleteChannel(middleware.MyUser(c), middleware.MyNotificationChannelId(c)); err != nil {
		notificationError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// @Summary	Send a test notification
// @Tags		notifications
// @Param		channelId	path	string	true	"Channel ID"
// @Success	200	{object}	map[string]string
// @Router		/notifications/channels/{channelId}/test [post]
func (nc *NotificationController) TestChannel(c *gin.Context) {
	user := middleware.MyUser(c)
	ch, err := nc.channels.GetChannel(user, middleware.MyNotificationChannelId(c))
	if err != nil {
		notificationError(c, err)
		return
	}

	if err := nc.dispatcher.SendTestNotification(c.Request.Context(), ch, user); err != nil {
		if errors.Is(err, notifPkg.ErrChannelTypeDisabled) {
			middleware.ErrorResponse(c, http.StatusForbidden, err)
			return
		}
		internalError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Test notification sent"})
}

// @Summary	List notification preferences
// @Tags		notifications
// @Produce	json
// @Success	200	{array}		happydns.NotificationPreference
// @Router		/notifications/preferences [get]
func (nc *NotificationController) ListPreferences(c *gin.Context) {
	prefs, err := nc.prefs.ListPreferences(middleware.MyUser(c))
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, prefs)
}

// @Summary	Create a notification preference
// @Tags		notifications
// @Accept		json
// @Produce	json
// @Param		body	body		happydns.NotificationPreference	true	"Preference configuration"
// @Success	201		{object}	happydns.NotificationPreference
// @Failure	400		{object}	happydns.ErrorResponse	"Unknown channel listed"
// @Router		/notifications/preferences [post]
func (nc *NotificationController) CreatePreference(c *gin.Context) {
	var pref happydns.NotificationPreference
	if err := c.ShouldBindJSON(&pref); err != nil {
		middleware.ErrorResponse(c, http.StatusBadRequest, err)
		return
	}

	created, err := nc.prefs.CreatePreference(middleware.MyUser(c), &pref)
	if err != nil {
		notificationError(c, err)
		return
	}
	c.JSON(http.StatusCreated, created)
}

// @Summary	Get a notification preference
// @Tags		notifications
// @Produce	json
// @Param		prefId	path		string	true	"Preference ID"
// @Success	200		{object}	happydns.NotificationPreference
// @Router		/notifications/preferences/{prefId} [get]
func (nc *NotificationController) GetPreference(c *gin.Context) {
	pref, err := nc.prefs.GetPreference(middleware.MyUser(c), middleware.MyNotificationPreferenceId(c))
	if err != nil {
		notificationError(c, err)
		return
	}
	c.JSON(http.StatusOK, pref)
}

// Absent body fields preserved (see UpdateChannel).
//
//	@Summary	Update a notification preference
//	@Tags		notifications
//	@Accept		json
//	@Produce	json
//	@Param		prefId	path		string								true	"Preference ID"
//	@Param		body	body		happydns.NotificationPreference		true	"Preference configuration"
//	@Success	200		{object}	happydns.NotificationPreference
//	@Failure	400		{object}	happydns.ErrorResponse	"Unknown channel listed"
//	@Router		/notifications/preferences/{prefId} [put]
func (nc *NotificationController) UpdatePreference(c *gin.Context) {
	// Read up front, as in UpdateChannel.
	body, err := c.GetRawData()
	if err != nil {
		middleware.ErrorResponse(c, http.StatusBadRequest, err)
		return
	}

	var bindErr error
	updated, err := nc.prefs.UpdatePreference(middleware.MyUser(c), middleware.MyNotificationPreferenceId(c), func(pref *happydns.NotificationPreference) error {
		bindErr = binding.JSON.BindBody(body, pref)
		return bindErr
	})
	if bindErr != nil {
		middleware.ErrorResponse(c, http.StatusBadRequest, bindErr)
		return
	}
	if err != nil {
		notificationError(c, err)
		return
	}
	c.JSON(http.StatusOK, updated)
}

// @Summary	Delete a notification preference
// @Tags		notifications
// @Param		prefId	path	string	true	"Preference ID"
// @Success	204
// @Router		/notifications/preferences/{prefId} [delete]
func (nc *NotificationController) DeletePreference(c *gin.Context) {
	if err := nc.prefs.DeletePreference(middleware.MyUser(c), middleware.MyNotificationPreferenceId(c)); err != nil {
		notificationError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// @Summary	List notification history
// @Tags		notifications
// @Produce	json
// @Param		limit	query		int		false	"Maximum number of records (capped at 500)"	default(50)
// @Success	200		{array}		happydns.NotificationRecord
// @Router		/notifications/history [get]
func (nc *NotificationController) ListHistory(c *gin.Context) {
	// Malformed, it is no limit: the default one applies.
	// On overflow, Atoi returns its bound with the error.
	limit, err := strconv.Atoi(c.Query("limit"))
	if err != nil {
		limit = 0
	}

	records, err := nc.history.ListHistory(middleware.MyUser(c), limit)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, records)
}

// @Summary	Acknowledge a checker issue
// @Tags		checkers
// @Accept		json
// @Produce	json
// @Param		domain		path		string							true	"Domain identifier"
// @Param		checkerId	path		string							true	"Checker ID"
// @Param		body		body		happydns.AcknowledgeRequest		true	"Acknowledgement"
// @Success	200			{object}	happydns.NotificationState
// @Router		/domains/{domain}/checkers/{checkerId}/acknowledge [post]
func (nc *NotificationController) AcknowledgeIssue(c *gin.Context) {
	user := middleware.MyUser(c)
	target := targetFromContext(c)
	checkerID := c.Param("checkerId")

	var req happydns.AcknowledgeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Body is optional for acknowledgement.
		req = happydns.AcknowledgeRequest{}
	}
	if len(req.Annotation) > maxAnnotationLength {
		req.Annotation = req.Annotation[:maxAnnotationLength]
	}

	if err := nc.dispatcher.AcknowledgeIssue(user.Id, checkerID, target, user.Email, req.Annotation); err != nil {
		if errors.Is(err, happydns.ErrNotificationStateNotFound) {
			middleware.ErrorResponse(c, http.StatusNotFound, err)
			return
		}
		internalError(c, err)
		return
	}

	state, err := nc.dispatcher.GetState(user.Id, checkerID, target)
	if err != nil {
		internalError(c, err)
		return
	}

	c.JSON(http.StatusOK, state)
}

// @Summary	Clear acknowledgement
// @Tags		checkers
// @Produce	json
// @Param		domain		path		string	true	"Domain identifier"
// @Param		checkerId	path		string	true	"Checker ID"
// @Success	200			{object}	happydns.NotificationState
// @Router		/domains/{domain}/checkers/{checkerId}/acknowledge [delete]
func (nc *NotificationController) ClearAcknowledgement(c *gin.Context) {
	user := middleware.MyUser(c)
	target := targetFromContext(c)
	checkerID := c.Param("checkerId")

	if err := nc.dispatcher.ClearAcknowledgement(user.Id, checkerID, target); err != nil {
		if errors.Is(err, happydns.ErrNotificationStateNotFound) {
			middleware.ErrorResponse(c, http.StatusNotFound, err)
			return
		}
		internalError(c, err)
		return
	}

	state, err := nc.dispatcher.GetState(user.Id, checkerID, target)
	if err != nil {
		internalError(c, err)
		return
	}

	c.JSON(http.StatusOK, state)
}
