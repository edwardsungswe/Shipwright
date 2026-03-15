package container

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/edwardsung/shipwright/api/types"
	bolt "go.etcd.io/bbolt"
)

var containerBucket = []byte("containers")

// Store provides BoltDB-backed container metadata storage.
type Store struct {
	db *bolt.DB
}

// NewStore creates a new container metadata store.
func NewStore(db *bolt.DB) (*Store, error) {
	err := db.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists(containerBucket)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("init container bucket: %w", err)
	}
	return &Store{db: db}, nil
}

// Put saves or updates a container record.
func (s *Store) Put(info *types.ContainerInfo) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(containerBucket)
		data, err := json.Marshal(info)
		if err != nil {
			return err
		}
		return b.Put([]byte(info.ID), data)
	})
}

// Get retrieves a container by full or prefix ID, or by name.
func (s *Store) Get(idOrName string) (*types.ContainerInfo, error) {
	var info *types.ContainerInfo
	err := s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(containerBucket)

		// Try exact ID match first.
		data := b.Get([]byte(idOrName))
		if data != nil {
			info = &types.ContainerInfo{}
			return json.Unmarshal(data, info)
		}

		// Try prefix match or name match.
		var match *types.ContainerInfo
		var matchCount int
		c := b.Cursor()
		for k, v := c.First(); k != nil; k, v = c.Next() {
			var ci types.ContainerInfo
			if err := json.Unmarshal(v, &ci); err != nil {
				continue
			}
			if ci.Name == idOrName || (len(idOrName) >= 4 && strings.HasPrefix(ci.ID, idOrName)) {
				match = &ci
				matchCount++
			}
		}

		if matchCount == 0 {
			return fmt.Errorf("container not found: %s", idOrName)
		}
		if matchCount > 1 {
			return fmt.Errorf("ambiguous container reference: %s matches %d containers", idOrName, matchCount)
		}
		info = match
		return nil
	})
	return info, err
}

// List returns all containers, optionally filtered by state.
func (s *Store) List(all bool) ([]types.ContainerInfo, error) {
	var containers []types.ContainerInfo
	err := s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(containerBucket)
		return b.ForEach(func(k, v []byte) error {
			var ci types.ContainerInfo
			if err := json.Unmarshal(v, &ci); err != nil {
				return nil // skip corrupted entries
			}
			if all || ci.State == "running" {
				containers = append(containers, ci)
			}
			return nil
		})
	})
	return containers, err
}

// Delete removes a container record.
func (s *Store) Delete(id string) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		return tx.Bucket(containerBucket).Delete([]byte(id))
	})
}

// UpdateState updates just the state field of a container.
func (s *Store) UpdateState(id, state string) error {
	info, err := s.Get(id)
	if err != nil {
		return err
	}
	info.State = state
	return s.Put(info)
}
