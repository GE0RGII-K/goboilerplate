package storages

import (
	"gitlab.com/ptflp/goboilerplate/internal/db/adapter"
	"gitlab.com/ptflp/goboilerplate/internal/infrastructure/cache"
	vstorage "gitlab.com/ptflp/goboilerplate/internal/modules/auth/storage"
	ustorage "gitlab.com/ptflp/goboilerplate/internal/modules/user/storage"
)

type Storages struct {
	User   ustorage.Userer
	Verify vstorage.Verifier
}

func NewStorages(sqlAdapter *adapter.SQLAdapter, cache cache.Cache) *Storages {
	return &Storages{
		User:   ustorage.NewUserStorage(sqlAdapter, cache),
		Verify: vstorage.NewEmailVerify(sqlAdapter),
	}
}
