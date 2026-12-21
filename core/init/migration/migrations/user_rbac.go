package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/model"
	"gorm.io/gorm"
)

var AddUserRBACAndSSOTables = &gormigrate.Migration{
	ID: "20261221-add-user-rbac-sso",
	Migrate: func(tx *gorm.DB) error {
		return tx.AutoMigrate(
			&model.User{},
			&model.SSOProvider{},
		)
	},
}
