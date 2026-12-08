package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/dto"
	"github.com/qq563778000-lgtm/zhi-ops/core/init/migration/helper"
	"gorm.io/gorm"
)

var AddEcosystemMenu = &gormigrate.Migration{
	ID: "20261208-add-ecosystem-menu",
	Migrate: func(tx *gorm.DB) error {
		return helper.UpdateHideMenu(tx, func(menus []dto.ShowMenu) []dto.ShowMenu {
			return helper.UpsertMenuByLabel(menus, dto.ShowMenu{
				ID:       "14",
				Disabled: false,
				Title:    "menu.ecosystem",
				IsShow:   true,
				Label:    "Ecosystem-Menu",
				Path:     "/ecosystem",
				Sort:     250,
			}, "App-Menu")
		})
	},
}
