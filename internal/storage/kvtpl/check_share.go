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

package database

import (
	"errors"

	"git.happydns.org/happyDomain/model"
)

// A check share is stored under its secret identifier; a second key, indexed
// by execution, holds that identifier so that sharing the same execution
// twice hands out the same link.
const (
	checkSharePrimaryPrefix = "checkshare|"
	checkShareExecPrefix    = "checkshare-exec|"
)

func checkSharePrimaryKey(id happydns.Identifier) string {
	return checkSharePrimaryPrefix + id.String()
}

func checkShareExecKey(execId happydns.Identifier) string {
	return checkShareExecPrefix + execId.String()
}

func (s *KVStorage) ListAllCheckShares() (happydns.Iterator[happydns.CheckShare], error) {
	iter := s.db.Search(checkSharePrimaryPrefix)
	return NewKVIterator[happydns.CheckShare](s.db, iter), nil
}

func (s *KVStorage) GetCheckShare(id happydns.Identifier) (*happydns.CheckShare, error) {
	share := &happydns.CheckShare{}
	err := s.db.Get(checkSharePrimaryKey(id), share)
	if errors.Is(err, happydns.ErrNotFound) {
		return nil, happydns.ErrCheckShareNotFound
	}
	if err != nil {
		return nil, err
	}
	return share, nil
}

func (s *KVStorage) GetCheckShareByExecution(execId happydns.Identifier) (*happydns.CheckShare, error) {
	var id happydns.Identifier
	err := s.db.Get(checkShareExecKey(execId), &id)
	if errors.Is(err, happydns.ErrNotFound) {
		return nil, happydns.ErrCheckShareNotFound
	}
	if err != nil {
		return nil, err
	}
	return s.GetCheckShare(id)
}

// CreateCheckShare stores a share whose Id the caller already generated.
func (s *KVStorage) CreateCheckShare(share *happydns.CheckShare) error {
	if share.Id.IsEmpty() {
		return errors.New("a check share needs its identifier")
	}

	batch := s.db.NewBatch()
	if err := batch.Put(checkSharePrimaryKey(share.Id), share); err != nil {
		return err
	}
	if err := batch.Put(checkShareExecKey(share.ExecutionId), share.Id); err != nil {
		return err
	}
	return batch.Commit()
}

func (s *KVStorage) DeleteCheckShare(id happydns.Identifier) error {
	share, err := s.GetCheckShare(id)
	if err != nil {
		return err
	}

	batch := s.db.NewBatch()
	// The execution index may already point to a newer share of the same
	// execution: only drop it when it still designates this one.
	var indexed happydns.Identifier
	if err := s.db.Get(checkShareExecKey(share.ExecutionId), &indexed); err == nil && indexed.Equals(id) {
		batch.Delete(checkShareExecKey(share.ExecutionId))
	}
	batch.Delete(checkSharePrimaryKey(id))
	return batch.Commit()
}
