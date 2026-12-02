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

package happydns

import (
	"errors"
	"net/http"
)

var (
	ErrAuthUserNotFound               = errors.New("auth user not found")
	ErrCheckPlanNotFound              = errors.New("check plan not found")
	ErrCheckShareNotFound             = errors.New("check share not found")
	ErrCheckEvaluationNotFound        = errors.New("check evaluation not found")
	ErrCheckerNotFound                = errors.New("checker not found")
	ErrDomainNotFound                 = errors.New("domain not found")
	ErrDomainLogNotFound              = errors.New("domain log not found")
	ErrDomainWatchNotFound            = errors.New("domain watch not found")
	ErrExecutionNotFound              = errors.New("execution not found")
	ErrNotificationChannelNotFound    = errors.New("notification channel not found")
	ErrNotificationPreferenceNotFound = errors.New("notification preference not found")
	ErrNotificationStateNotFound      = errors.New("notification state not found")
	ErrProviderNotFound               = errors.New("provider not found")
	ErrSessionNotFound                = errors.New("session not found")
	ErrSafeNotFound                   = errors.New("safe not found")
	ErrKeystoreLocked                 = errors.New("keystore locked")
	ErrSnapshotNotFound               = errors.New("snapshot not found")
	ErrUserNotFound                   = errors.New("user not found")
	ErrUserAlreadyExist               = errors.New("user already exists")
	ErrZoneNotFound                   = errors.New("zone not found")
	ErrZoneTemplateNotFound           = errors.New("zone template not found")
	ErrNotFound                       = errors.New("not found")
)

const TryAgainErr = "Sorry, we are currently unable to sent email validation link. Please try again later."

type ErrorResponse struct {
	// Message describe the error to display to the user.
	Message string `json:"errmsg"`

	// Link is a link that can help the user to fix the error.
	Link string `json:"href,omitempty"`

	// Locked names the keystore to unlock before trying again.
	Locked *KeystoreLock `json:"locked,omitempty"`
}

type HTTPError interface {
	ToErrorResponse() ErrorResponse
	HTTPStatus() int
}

type CustomError struct {
	Err      error
	UserLink string
	Status   int
}

func (err CustomError) Error() string {
	return err.Err.Error()
}

func (err CustomError) ToErrorResponse() ErrorResponse {
	return ErrorResponse{
		Message: err.Err.Error(),
		Link:    err.UserLink,
	}
}

func (err CustomError) HTTPStatus() int {
	return err.Status
}

type ForbiddenError struct {
	Msg string
}

func (err ForbiddenError) Error() string {
	return err.Msg
}

func (err ForbiddenError) ToErrorResponse() ErrorResponse {
	return ErrorResponse{
		Message: err.Msg,
	}
}

func (err ForbiddenError) HTTPStatus() int {
	return http.StatusForbidden
}

type InternalError struct {
	Err         error
	UserMessage string
	UserLink    string
}

func (err InternalError) Error() string {
	return err.Err.Error()
}

func (err InternalError) ToErrorResponse() ErrorResponse {
	if err.UserMessage == "" {
		return ErrorResponse{
			Message: err.Err.Error(),
			Link:    err.UserLink,
		}
	}

	return ErrorResponse{
		Message: err.UserMessage,
		Link:    err.UserLink,
	}
}

func (err InternalError) HTTPStatus() int {
	return http.StatusInternalServerError
}

type NotFoundError struct {
	Msg string
}

func (err NotFoundError) Error() string {
	return err.Msg
}

func (err NotFoundError) ToErrorResponse() ErrorResponse {
	return ErrorResponse{
		Message: err.Msg,
	}
}

func (err NotFoundError) HTTPStatus() int {
	return http.StatusNotFound
}

type ValidationError struct {
	Msg string
}

func (err ValidationError) Error() string {
	return err.Msg
}

func (err ValidationError) ToErrorResponse() ErrorResponse {
	return ErrorResponse{
		Message: err.Msg,
	}
}

func (err ValidationError) HTTPStatus() int {
	return http.StatusBadRequest
}

// KeystoreLock tells which keystore has to be unlocked, and with what.
type KeystoreLock struct {
	// Ref names the keystore, see POST /keystores/{ref}/unlock.
	Ref  string `json:"ref"`
	Kind string `json:"kind"`
	Name string `json:"name,omitempty"`

	// Form describes what unlocks it, such as a passphrase.
	Form []Field `json:"form"`
}

// KeystoreLockedError is returned when a secret is sealed in a keystore that
// opens only with what its owner gives, and they have not unlocked it during
// this session.
type KeystoreLockedError struct {
	KeystoreLock
}

func (err KeystoreLockedError) Error() string {
	return "keystore " + err.Ref + " is locked: unlock it to go on"
}

func (err KeystoreLockedError) Is(target error) bool {
	return target == ErrKeystoreLocked
}

func (err KeystoreLockedError) ToErrorResponse() ErrorResponse {
	lock := err.KeystoreLock
	return ErrorResponse{
		Message: err.Error(),
		Locked:  &lock,
	}
}

func (err KeystoreLockedError) HTTPStatus() int {
	return http.StatusLocked
}
