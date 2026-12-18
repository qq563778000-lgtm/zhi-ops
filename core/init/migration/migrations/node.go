package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/dto"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/model"
	"github.com/qq563778000-lgtm/zhi-ops/core/init/migration/helper"
	"gorm.io/gorm"
)

var AddNodeTable = &gormigrate.Migration{
	ID: "20261218-add-node-table",
	Migrate: func(tx *gorm.DB) error {
		if err := tx.AutoMigrate(&model.Node{}); err != nil {
			return err
		}

		var count int64
		if err := tx.Model(&model.Group{}).Where("type = ? AND is_default = ?", "node", true).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			if err := tx.Create(&model.Group{Name: "Default", Type: "node", IsDefault: true}).Error; err != nil {
				return err
			}
		}

		return helper.UpdateHideMenu(tx, func(menus []dto.ShowMenu) []dto.ShowMenu {
			return helper.UpsertMenuByLabel(menus, dto.ShowMenu{
				ID:       "15",
				Disabled: false,
				Title:    "menu.node",
				IsShow:   true,
				Label:    "Node-Menu",
				Path:     "/nodes",
				Sort:     150,
			}, "Home-Menu")
		})
	},
}
