package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/model"
	"github.com/qq563778000-lgtm/zhi-ops/agent/constant"
	"gorm.io/gorm"
)

var AddJavaAndHostNginxOps = &gormigrate.Migration{
	ID: "20261208-add-java-and-host-nginx-ops",
	Migrate: func(tx *gorm.DB) error {
		if err := tx.AutoMigrate(&model.JavaEnv{}, &model.JavaApp{}); err != nil {
			return err
		}
		defaults := []model.Setting{
			{Key: constant.HostNginxBinaryPathKey, Value: ""},
			{Key: constant.HostNginxConfPathKey, Value: ""},
			{Key: constant.HostNginxConfDDirKey, Value: ""},
			{Key: constant.HostNginxLogDirKey, Value: ""},
			{Key: constant.HostNginxServiceNameKey, Value: "nginx"},
			{Key: constant.HostNginxPidPathKey, Value: ""},
			{Key: constant.HostNginxStatusURLKey, Value: ""},
		}
		for _, item := range defaults {
			if err := tx.Where("`key` = ?", item.Key).FirstOrCreate(&item).Error; err != nil {
				return err
			}
		}
		return nil
	},
}

var AddJavaAppAdoptionColumns = &gormigrate.Migration{
	ID: "20261209-add-java-app-adoption",
	Migrate: func(tx *gorm.DB) error {
		return tx.AutoMigrate(&model.JavaApp{})
	},
}
