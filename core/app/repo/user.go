package repo

import (
	"github.com/qq563778000-lgtm/zhi-ops/core/app/model"
	"github.com/qq563778000-lgtm/zhi-ops/core/global"
)

type UserRepo struct{}

type IUserRepo interface {
	Page(page, size int, opts ...global.DBOption) (int64, []model.User, error)
	GetByID(id uint) (model.User, error)
	GetByUsername(username string) (model.User, error)
	Create(user *model.User) error
	Update(id uint, vars map[string]interface{}) error
	Delete(ids []uint) error

	ListSSOProviders() ([]model.SSOProvider, error)
	GetSSOProvider(provider string) (model.SSOProvider, error)
	SaveSSOProvider(item *model.SSOProvider) error
}

func NewIUserRepo() IUserRepo {
	return &UserRepo{}
}

func (r *UserRepo) Page(page, size int, opts ...global.DBOption) (int64, []model.User, error) {
	var list []model.User
	db := global.DB.Model(&model.User{})
	for _, opt := range opts {
		db = opt(db)
	}
	var count int64
	if err := db.Count(&count).Error; err != nil {
		return 0, nil, err
	}
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}
	err := db.Order("id asc").Limit(size).Offset(size * (page - 1)).Find(&list).Error
	return count, list, err
}

func (r *UserRepo) GetByID(id uint) (model.User, error) {
	var u model.User
	err := global.DB.Where("id = ?", id).First(&u).Error
	return u, err
}

func (r *UserRepo) GetByUsername(username string) (model.User, error) {
	var u model.User
	err := global.DB.Where("username = ?", username).First(&u).Error
	return u, err
}

func (r *UserRepo) Create(user *model.User) error {
	return global.DB.Create(user).Error
}

func (r *UserRepo) Update(id uint, vars map[string]interface{}) error {
	return global.DB.Model(&model.User{}).Where("id = ?", id).Updates(vars).Error
}

func (r *UserRepo) Delete(ids []uint) error {
	if len(ids) == 0 {
		return nil
	}
	return global.DB.Where("id IN ?", ids).Delete(&model.User{}).Error
}

func (r *UserRepo) ListSSOProviders() ([]model.SSOProvider, error) {
	var list []model.SSOProvider
	err := global.DB.Order("id asc").Find(&list).Error
	return list, err
}

func (r *UserRepo) GetSSOProvider(provider string) (model.SSOProvider, error) {
	var item model.SSOProvider
	err := global.DB.Where("provider = ?", provider).First(&item).Error
	return item, err
}

func (r *UserRepo) SaveSSOProvider(item *model.SSOProvider) error {
	var existing model.SSOProvider
	if err := global.DB.Where("provider = ?", item.Provider).First(&existing).Error; err == nil && existing.ID != 0 {
		item.ID = existing.ID
		item.CreatedAt = existing.CreatedAt
		return global.DB.Save(item).Error
	}
	return global.DB.Create(item).Error
}
