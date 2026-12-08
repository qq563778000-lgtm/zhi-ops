package req_helper

import (
	"path/filepath"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/model"
	"github.com/qq563778000-lgtm/zhi-ops/agent/global"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func openRuntimeProxyTestDB(t *testing.T, name string) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), name)), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.Setting{}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	return db
}

func TestLoadRuntimeProxyURLCoreDBFallback(t *testing.T) {
	oldDB, oldCoreDB := global.DB, global.CoreDB
	t.Cleanup(func() {
		global.DB, global.CoreDB = oldDB, oldCoreDB
	})

	global.DB = openRuntimeProxyTestDB(t, "agent.db")
	global.CoreDB = openRuntimeProxyTestDB(t, "core.db")

	if err := global.CoreDB.Create(&[]model.Setting{
		{Key: "ProxyType", Value: "http"},
		{Key: "ProxyUrl", Value: "http://127.0.0.1"},
		{Key: "ProxyPort", Value: "7890"},
	}).Error; err != nil {
		t.Fatal(err)
	}

	got, err := LoadRuntimeProxyURL()
	if err != nil || got == nil || got.String() != "http://127.0.0.1:7890" {
		t.Fatalf("LoadRuntimeProxyURL CoreDB fallback = %v, %v; want http://127.0.0.1:7890", got, err)
	}
}
