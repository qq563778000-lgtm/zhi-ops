package repo

import (
	"github.com/qq563778000-lgtm/zhi-ops/core/app/model"
	"github.com/qq563778000-lgtm/zhi-ops/core/global"
	"gorm.io/gorm"
)

type NodeRepo struct{}

type INodeRepo interface {
	Page(page, size int, opts ...global.DBOption) (int64, []model.Node, error)
	GetList(opts ...global.DBOption) ([]model.Node, error)
	Get(opts ...global.DBOption) (model.Node, error)
	Create(node *model.Node) error
	Update(id uint, vars map[string]interface{}) error
	Delete(opts ...global.DBOption) error
	UpdateGroup(oldGroupID, newGroupID uint) error
}

func NewINodeRepo() INodeRepo {
	return &NodeRepo{}
}

func (r *NodeRepo) Page(page, size int, opts ...global.DBOption) (int64, []model.Node, error) {
	var list []model.Node
	db := global.DB.Model(&model.Node{})
	for _, opt := range opts {
		db = opt(db)
	}
	var count int64
	if err := db.Count(&count).Error; err != nil {
		return 0, nil, err
	}
	err := db.Limit(size).Offset(size * (page - 1)).Find(&list).Error
	return count, list, err
}

func (r *NodeRepo) GetList(opts ...global.DBOption) ([]model.Node, error) {
	var list []model.Node
	db := global.DB.Model(&model.Node{})
	for _, opt := range opts {
		db = opt(db)
	}
	err := db.Find(&list).Error
	return list, err
}

func (r *NodeRepo) Get(opts ...global.DBOption) (model.Node, error) {
	var item model.Node
	db := global.DB.Model(&model.Node{})
	for _, opt := range opts {
		db = opt(db)
	}
	err := db.First(&item).Error
	return item, err
}

func (r *NodeRepo) Create(node *model.Node) error {
	return global.DB.Create(node).Error
}

func (r *NodeRepo) Update(id uint, vars map[string]interface{}) error {
	return global.DB.Model(&model.Node{}).Where("id = ?", id).Updates(vars).Error
}

func (r *NodeRepo) Delete(opts ...global.DBOption) error {
	db := global.DB
	for _, opt := range opts {
		db = opt(db)
	}
	return db.Delete(&model.Node{}).Error
}

func (r *NodeRepo) UpdateGroup(oldGroupID, newGroupID uint) error {
	return global.DB.Model(&model.Node{}).Where("group_id = ?", oldGroupID).Update("group_id", newGroupID).Error
}

func WithNodeFavoriteDesc() global.DBOption {
	return func(g *gorm.DB) *gorm.DB {
		return g.Order("is_favorite desc, id asc")
	}
}
