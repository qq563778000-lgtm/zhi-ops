package migration

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/model"
	"github.com/qq563778000-lgtm/zhi-ops/agent/constant"
	"github.com/qq563778000-lgtm/zhi-ops/agent/init/migration/migrations"
	"gorm.io/gorm"
)

func TestAddJavaAndHostNginxOpsMigration(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.Setting{}); err != nil {
		t.Fatalf("failed to automigrate setting: %v", err)
	}
	m := gormigrate.New(db, gormigrate.DefaultOptions, []*gormigrate.Migration{
		migrations.AddJavaAndHostNginxOps,
	})
	if err := m.Migrate(); err != nil {
		t.Fatalf("migration failed: %v", err)
	}
	if !db.Migrator().HasTable(&model.JavaEnv{}) {
		t.Fatalf("expected java_envs table to exist")
	}
	if !db.Migrator().HasTable(&model.JavaApp{}) {
		t.Fatalf("expected java_apps table to exist")
	}
	var svcSetting model.Setting
	if err := db.Where("`key` = ?", constant.HostNginxServiceNameKey).First(&svcSetting).Error; err != nil {
		t.Fatalf("expected HostNginxServiceName setting row: %v", err)
	}
	if svcSetting.Value != "nginx" {
		t.Fatalf("expected default HostNginxServiceName = nginx, got %q", svcSetting.Value)
	}
}
