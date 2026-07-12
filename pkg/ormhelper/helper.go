package ormhelper

import (
	"database/sql"
	"errors"

	cacheErr "git.kuainiujinke.com/ma/channel-service/pkg/cache/errors"
	innErr "git.kuainiujinke.com/ma/channel-service/pkg/errors"
	"github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/mongo"
	"gorm.io/gorm"
)

var (
	ErrNotFound     = innErr.ErrNotFound
	ErrDuplicateKey = innErr.ErrConflict
)

func WrapErr(err error) error {
	if err == nil {
		return nil
	}

	if IsDup(err) {
		return ErrDuplicateKey
	}

	if mongo.IsDuplicateKeyError(err) {
		return ErrDuplicateKey
	}

	switch {
	case errors.Is(err, sql.ErrNoRows),
		errors.Is(err, gorm.ErrRecordNotFound),
		errors.Is(err, mongo.ErrNoDocuments),
		errors.Is(err, mongo.ErrNilDocument),
		errors.Is(err, redis.Nil),
		errors.Is(err, cacheErr.ErrEmptyCache): // nolint
		return ErrNotFound
	}
	return err
}

func IsDup(err error) bool {
	var er *mysql.MySQLError
	if errors.As(err, &er) {
		return er.Number == 1062 // nolint
	}
	return false
}
