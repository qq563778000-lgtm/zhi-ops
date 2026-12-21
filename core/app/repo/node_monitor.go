package repo

import (
	"time"

	"github.com/qq563778000-lgtm/zhi-ops/core/app/model"
	"github.com/qq563778000-lgtm/zhi-ops/core/global"
)

type NodeMonitorRepo struct{}

type INodeMonitorRepo interface {
	CreateMetrics(items []model.NodeMetric) error
	ListMetrics(nodeName string, since time.Time, limit int) ([]model.NodeMetric, error)
	PruneMetricsBefore(cutoff time.Time) (int64, error)

	ListChannels() ([]model.NodeAlertChannel, error)
	ListEnabledChannels() ([]model.NodeAlertChannel, error)
	GetChannelByID(id uint) (model.NodeAlertChannel, error)
	GetChannelByName(name string) (model.NodeAlertChannel, error)
	CreateChannel(ch *model.NodeAlertChannel) error
	UpdateChannel(id uint, vars map[string]interface{}) error
	DeleteChannels(ids []uint) error

	CreateEvent(ev *model.NodeAlertEvent) error
	UpdateEvent(id uint, vars map[string]interface{}) error
	FindOpenEvent(nodeName, eventType string) (model.NodeAlertEvent, error)
	PageEvents(page, size int, nodeName, status, eventType string) (int64, []model.NodeAlertEvent, error)
	CountActiveEvents() (int64, error)
	AckEvents(ids []uint) error
	CleanResolvedEventsBefore(cutoff time.Time) (int64, error)
	CleanAllEvents() error
}

func NewINodeMonitorRepo() INodeMonitorRepo {
	return &NodeMonitorRepo{}
}

func (r *NodeMonitorRepo) CreateMetrics(items []model.NodeMetric) error {
	if len(items) == 0 {
		return nil
	}
	return global.DB.Create(&items).Error
}

func (r *NodeMonitorRepo) ListMetrics(nodeName string, since time.Time, limit int) ([]model.NodeMetric, error) {
	var list []model.NodeMetric
	db := global.DB.Model(&model.NodeMetric{}).Where("sampled_at >= ?", since)
	if nodeName != "" && nodeName != "__cluster__" {
		db = db.Where("node_name = ?", nodeName)
	}
	db = db.Order("sampled_at asc")
	if limit > 0 {
		db = db.Limit(limit)
	}
	err := db.Find(&list).Error
	return list, err
}

func (r *NodeMonitorRepo) PruneMetricsBefore(cutoff time.Time) (int64, error) {
	res := global.DB.Where("sampled_at < ?", cutoff).Delete(&model.NodeMetric{})
	return res.RowsAffected, res.Error
}

func (r *NodeMonitorRepo) ListChannels() ([]model.NodeAlertChannel, error) {
	var list []model.NodeAlertChannel
	err := global.DB.Order("id asc").Find(&list).Error
	return list, err
}

func (r *NodeMonitorRepo) ListEnabledChannels() ([]model.NodeAlertChannel, error) {
	var list []model.NodeAlertChannel
	err := global.DB.Where("enabled = ?", true).Order("id asc").Find(&list).Error
	return list, err
}

func (r *NodeMonitorRepo) GetChannelByID(id uint) (model.NodeAlertChannel, error) {
	var item model.NodeAlertChannel
	err := global.DB.Where("id = ?", id).First(&item).Error
	return item, err
}

func (r *NodeMonitorRepo) GetChannelByName(name string) (model.NodeAlertChannel, error) {
	var item model.NodeAlertChannel
	err := global.DB.Where("name = ?", name).First(&item).Error
	return item, err
}

func (r *NodeMonitorRepo) CreateChannel(ch *model.NodeAlertChannel) error {
	return global.DB.Create(ch).Error
}

func (r *NodeMonitorRepo) UpdateChannel(id uint, vars map[string]interface{}) error {
	return global.DB.Model(&model.NodeAlertChannel{}).Where("id = ?", id).Updates(vars).Error
}

func (r *NodeMonitorRepo) DeleteChannels(ids []uint) error {
	if len(ids) == 0 {
		return nil
	}
	return global.DB.Where("id IN ?", ids).Delete(&model.NodeAlertChannel{}).Error
}

func (r *NodeMonitorRepo) CreateEvent(ev *model.NodeAlertEvent) error {
	return global.DB.Create(ev).Error
}

func (r *NodeMonitorRepo) UpdateEvent(id uint, vars map[string]interface{}) error {
	return global.DB.Model(&model.NodeAlertEvent{}).Where("id = ?", id).Updates(vars).Error
}

func (r *NodeMonitorRepo) FindOpenEvent(nodeName, eventType string) (model.NodeAlertEvent, error) {
	var item model.NodeAlertEvent
	err := global.DB.Where("node_name = ? AND event_type = ? AND status = ?", nodeName, eventType, "firing").
		Order("id desc").First(&item).Error
	return item, err
}

func (r *NodeMonitorRepo) PageEvents(page, size int, nodeName, status, eventType string) (int64, []model.NodeAlertEvent, error) {
	var list []model.NodeAlertEvent
	db := global.DB.Model(&model.NodeAlertEvent{})
	if nodeName != "" {
		db = db.Where("node_name = ?", nodeName)
	}
	if status != "" {
		db = db.Where("status = ?", status)
	}
	if eventType != "" {
		db = db.Where("event_type = ?", eventType)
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
	err := db.Order("fired_at desc, id desc").Limit(size).Offset(size * (page - 1)).Find(&list).Error
	return count, list, err
}

func (r *NodeMonitorRepo) CountActiveEvents() (int64, error) {
	var count int64
	err := global.DB.Model(&model.NodeAlertEvent{}).Where("status = ? AND acknowledged = ?", "firing", false).Count(&count).Error
	return count, err
}

func (r *NodeMonitorRepo) AckEvents(ids []uint) error {
	db := global.DB.Model(&model.NodeAlertEvent{})
	if len(ids) > 0 {
		db = db.Where("id IN ?", ids)
	} else {
		db = db.Where("acknowledged = ?", false)
	}
	return db.Update("acknowledged", true).Error
}

func (r *NodeMonitorRepo) CleanResolvedEventsBefore(cutoff time.Time) (int64, error) {
	res := global.DB.Where("status = ? AND fired_at < ?", "resolved", cutoff).Delete(&model.NodeAlertEvent{})
	return res.RowsAffected, res.Error
}

func (r *NodeMonitorRepo) CleanAllEvents() error {
	return global.DB.Where("1 = 1").Delete(&model.NodeAlertEvent{}).Error
}
