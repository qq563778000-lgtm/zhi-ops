package repo

import (
	"context"

	"github.com/qq563778000-lgtm/zhi-ops/agent/app/model"
)

type JavaAppRepo struct{}

type IJavaAppRepo interface {
	Page(page, size int, opts ...DBOption) (int64, []model.JavaApp, error)
	List(opts ...DBOption) ([]model.JavaApp, error)
	GetFirst(opts ...DBOption) (*model.JavaApp, error)
	Create(ctx context.Context, app *model.JavaApp) error
	Save(ctx context.Context, app *model.JavaApp) error
	DeleteBy(opts ...DBOption) error
}

func NewIJavaAppRepo() IJavaAppRepo {
	return &JavaAppRepo{}
}

func (r *JavaAppRepo) Page(page, size int, opts ...DBOption) (int64, []model.JavaApp, error) {
	var apps []model.JavaApp
	db := getDb(opts...).Model(&model.JavaApp{})
	count := int64(0)
	db = db.Count(&count)
	err := db.Order("id desc").Limit(size).Offset(size * (page - 1)).Find(&apps).Error
	return count, apps, err
}

func (r *JavaAppRepo) List(opts ...DBOption) ([]model.JavaApp, error) {
	var apps []model.JavaApp
	err := getDb(opts...).Order("id desc").Find(&apps).Error
	return apps, err
}

func (r *JavaAppRepo) GetFirst(opts ...DBOption) (*model.JavaApp, error) {
	var item model.JavaApp
	if err := getDb(opts...).First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *JavaAppRepo) Create(ctx context.Context, app *model.JavaApp) error {
	return getTx(ctx).Create(app).Error
}

func (r *JavaAppRepo) Save(ctx context.Context, app *model.JavaApp) error {
	return getTx(ctx).Save(app).Error
}

func (r *JavaAppRepo) DeleteBy(opts ...DBOption) error {
	return getDb(opts...).Delete(&model.JavaApp{}).Error
}
