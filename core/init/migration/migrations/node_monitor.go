package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/model"
	"gorm.io/gorm"
)

var AddNodeMonitorAndAlertTables = &gormigrate.Migration{
	ID: "20261221-add-node-monitor-alert",
	Migrate: func(tx *gorm.DB) error {
		return tx.AutoMigrate(
			&model.NodeMetric{},
			&model.NodeAlertChannel{},
			&model.NodeAlertEvent{},
		)
	},
}
