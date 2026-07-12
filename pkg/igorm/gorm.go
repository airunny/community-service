package igorm

import (
	"context"
	"crypto/tls"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/go-kratos/kratos/v2/log" // nolint
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
	"gorm.io/gorm/schema" // nolint
)

type Config struct {
	Domain      string        `json:"domain" yaml:"domain"`
	Port        int           `json:"port" yaml:"port"`
	Database    string        `json:"database" yaml:"database"`
	User        string        `json:"user" yaml:"user"`
	Password    string        `json:"password" yaml:"password"`
	LogLevel    int           `json:"log_level" yaml:"logLevel"`
	MaxOpen     int           `json:"max_open" yaml:"maxOpen"`
	MaxIdle     int           `json:"max_idle" yaml:"maxIdle"`
	MaxLifeTime time.Duration `json:"max_life_time" yaml:"maxLifeTime"`
	QueryFields bool          `json:"query_fields" yaml:"queryFields"`
	CaPath      string        `json:"ca_path" yaml:"caPath"`
	TLSConfig   *tls.Config   `json:"tls_config" yaml:"tlsConfig"`
	Source      string        `json:"source" yaml:"source"`
	Trace       bool          `json:"trace" yaml:"trace"`
}

func NewGORM(c *Config, log log.Logger) (*gorm.DB, io.Closer, error) {
	var (
		err    error
		source = c.Source
	)

	if source == "" {
		return nil, nil, fmt.Errorf("empty db source")
	}

	db, err := gorm.Open(mysql.Open(source), &gorm.Config{
		Logger:                                   newLogger(log, gormlogger.LogLevel(c.LogLevel)),
		SkipDefaultTransaction:                   true,
		QueryFields:                              c.QueryFields,
		PrepareStmt:                              false,
		DisableForeignKeyConstraintWhenMigrating: true,
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
		},
	})
	if err != nil {
		return nil, nil, err
	}

	if c.Trace {
		err = db.Callback().Create().Before("gorm:create").Register("create", Before)
		if err != nil {
			return nil, nil, err
		}
		err = db.Callback().Delete().Before("gorm:delete").Register("delete", Before)
		if err != nil {
			return nil, nil, err
		}
		err = db.Callback().Update().Before("gorm:update").Register("update", Before)
		if err != nil {
			return nil, nil, err
		}
		err = db.Callback().Query().Before("gorm:query").Register("query", Before)
		if err != nil {
			return nil, nil, err
		}
		err = db.Callback().Row().Before("gorm:row").Register("row", Before)
		if err != nil {
			return nil, nil, err
		}
		err = db.Callback().Create().After("gorm:create").Register("create_after", After)
		if err != nil {
			return nil, nil, err
		}
		err = db.Callback().Delete().After("gorm:delete").Register("delete_after", After)
		if err != nil {
			return nil, nil, err
		}
		err = db.Callback().Delete().After("gorm:update").Register("update_after", After)
		if err != nil {
			return nil, nil, err
		}
		err = db.Callback().Query().After("gorm:query").Register("query_after", After)
		if err != nil {
			return nil, nil, err
		}
		err = db.Callback().Row().After("gorm:row").Register("raw_after", After)
		if err != nil {
			return nil, nil, err
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	sqldb, err := db.DB()
	if err != nil {
		return nil, nil, err
	}

	err = sqldb.PingContext(ctx)
	if err != nil {
		return nil, nil, err
	}

	if c.MaxOpen <= 0 {
		c.MaxOpen = 100
	}

	if c.MaxIdle <= 0 {
		c.MaxIdle = 10
	}

	sqldb.SetMaxOpenConns(c.MaxOpen)
	sqldb.SetMaxIdleConns(c.MaxIdle)
	sqldb.SetConnMaxLifetime(c.MaxLifeTime)
	return db, sqldb, nil
}

type CustomValue[T any] struct {
	V T `json:"v"`
}

func (s *CustomValue[T]) Value() (driver.Value, error) {
	return GormCustomValue(s)
}

func (s *CustomValue[T]) Scan(value interface{}) error {
	return GormCustomScan(s, value)
}

func GormCustomValue(in interface{}) (driver.Value, error) {
	if in == nil {
		return "", nil
	}

	str, _ := json.Marshal(in)
	return string(str), nil
}

func GormCustomScan(target, value interface{}) error {
	if target == nil || value == nil {
		// target = reflect.New(typeFromModel(target)).Interface()
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		if len(v) > 0 {
			bytes = make([]byte, len(v))
			copy(bytes, v)
		}
	case string:
		bytes = []byte(v)
	default:
		bytes = []byte("{}")
	}

	if len(bytes) <= 0 {
		bytes = []byte("{}")
	}
	return json.Unmarshal(bytes, target)
}
