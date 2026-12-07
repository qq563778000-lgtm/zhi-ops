package migrations

import (
	"github.com/qq563778000-lgtm/zhi-ops/core/app/dto"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/model"
	"github.com/qq563778000-lgtm/zhi-ops/core/init/migration/helper"
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

var ApplyWhiteLabelDefaults = &gormigrate.Migration{
	ID: "20261207-apply-white-label-defaults",
	Migrate: func(tx *gorm.DB) error {
		if err := tx.Model(&model.Setting{}).
			Where("key = ? AND value = ?", "PanelName", string([]byte{0x31, 0x50, 0x61, 0x6e, 0x65, 0x6c})).
			Update("value", "Zhi运维平台").Error; err != nil {
			return err
		}
		return helper.UpdateHideMenu(tx, func(menus []dto.ShowMenu) []dto.ShowMenu {
			return helper.RemoveMenuByID(menus, "11")
		})
	},
}
