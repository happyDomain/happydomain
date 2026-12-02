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

package storage // import "git.happydns.org/happyDomain/internal/storage"

import (
	"git.happydns.org/happyDomain/internal/secret"
	"git.happydns.org/happyDomain/internal/usecase/authuser"
	"git.happydns.org/happyDomain/internal/usecase/checker"
	"git.happydns.org/happyDomain/internal/usecase/domain"
	"git.happydns.org/happyDomain/internal/usecase/domain_log"
	"git.happydns.org/happyDomain/internal/usecase/domainwatch"
	"git.happydns.org/happyDomain/internal/usecase/insight"
	"git.happydns.org/happyDomain/internal/usecase/notification"
	"git.happydns.org/happyDomain/internal/usecase/provider"
	"git.happydns.org/happyDomain/internal/usecase/session"
	"git.happydns.org/happyDomain/internal/usecase/user"
	"git.happydns.org/happyDomain/internal/usecase/zone"
	"git.happydns.org/happyDomain/internal/usecase/zonetemplate"
	"git.happydns.org/happyDomain/model"
)

type ProviderAndDomainStorage interface {
	provider.ProviderStorage
	domain.DomainStorage
}

type Storage interface {
	authuser.AuthUserStorage
	checker.CheckPlanStorage
	checker.CheckerOptionsStorage
	checker.CheckEvaluationStorage
	checker.CheckShareStorage
	checker.CheckerHistoryPurger
	checker.ExecutionStorage
	checker.DiscoveryEntryStorage
	checker.DiscoveryObservationStorage
	checker.ObservationCacheStorage
	checker.ObservationSnapshotStorage
	checker.SchedulerStateStorage
	domain.DomainStorage
	domainlog.DomainLogStorage
	domainwatch.DomainWatchStorage
	insight.InsightStorage
	notification.NotificationChannelStorage
	notification.NotificationPreferenceStorage
	notification.NotificationStateStorage
	notification.NotificationRecordStorage
	provider.ProviderStorage
	secret.CheckStorage
	secret.DefaultStorage
	secret.SafeStorage
	session.SessionStorage
	user.UserStorage
	zone.ZoneStorage
	zonetemplate.ZoneTemplateStorage

	// SchemaVersion returns the version of the migration currently in use.
	SchemaVersion() int

	// DoMigration is the first function called.
	MigrateSchema() error

	// Compact asks the backend to reclaim the space left by deleted keys.
	// It reports false when the backend has no such operation.
	Compact() (bool, error)

	// Close shutdown the connection with the database and releases all structure.
	Close() error
}

type Iterator interface {
	Release()
	Next() bool
	Valid() bool
	Key() string
	Value() any
	Err() error
}

type KVStorage interface {
	Close() error
	DecodeData(i any, v any) error
	Has(key string) (bool, error)
	Get(key string, v any) error
	Put(key string, v any) error
	FindIdentifierKey(prefix string) (key string, id happydns.Identifier, err error)
	Delete(key string) error
	Search(prefix string) Iterator

	// NewBatch returns a fresh Batch for atomic multi-key writes.
	NewBatch() Batch
}

// Batch buffers a set of Put/Delete operations and commits them in a single
// step. Backends that support transactional writes (LevelDB, PostgreSQL,
// in-memory) commit the whole batch atomically: either every operation is
// durable or none is. Backends without that guarantee (Oracle NoSQL) apply
// the operations sequentially and stop on the first error; callers there
// must assume partial progress is possible.
//
// A Batch is single-use: after Commit it must not be reused.
type Batch interface {
	// Put marshals v immediately and stages a write of key. Marshal errors
	// surface here rather than at Commit.
	Put(key string, v any) error

	// Delete stages a delete of key. Staging cannot fail.
	Delete(key string)

	// Commit flushes every staged op.
	Commit() error
}
