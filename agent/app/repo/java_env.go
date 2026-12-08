package repo

import (
	"context"

	"github.com/qq563778000-lgtm/zhi-ops/agent/app/model"
)

type JavaEnvRepo struct{}

type IJavaEnvRepo interface {
	List(opts ...DBOption) ([]model.JavaEnv, error)
	GetFirst(opts ...DBOption) (*model.JavaEnv, error)
	Create(ctx context.Context, env *model.JavaEnv) error
	Save(ctx context.Context, env *model.JavaEnv) error
	DeleteBy(opts ...DBOption) error
	ClearDefault(ctx context.Context) error
}

func NewIJavaEnvRepo() IJavaEnvRepo {
	return &JavaEnvRepo{}
}

func (r *JavaEnvRepo) List(opts ...DBOption) ([]model.JavaEnv, error) {
	var list []model.JavaEnv
	err := getDb(opts...).Order("is_default desc, major_version desc, id asc").Find(&list).Error
	return list, err
}

func (r *JavaEnvRepo) GetFirst(opts ...DBOption) (*model.JavaEnv, error) {
	var item model.JavaEnv
	if err := getDb(opts...).First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *JavaEnvRepo) Create(ctx context.Context, env *model.JavaEnv) error {
	return getTx(ctx).Create(env).Error
}

func (r *JavaEnvRepo) Save(ctx context.Context, env *model.JavaEnv) error {
	return getTx(ctx).Save(env).Error
}

func (r *JavaEnvRepo) DeleteBy(opts ...DBOption) error {
	return getDb(opts...).Delete(&model.JavaEnv{}).Error
}

func (r *JavaEnvRepo) ClearDefault(ctx context.Context) error {
	return getTx(ctx).Model(&model.JavaEnv{}).Where("is_default = ?", true).Update("is_default", false).Error
}
