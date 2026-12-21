package v2

import (
	"github.com/gin-gonic/gin"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/api/v2/helper"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/dto"
)

func (b *BaseApi) GetClusterOverview(c *gin.Context) {
	res, err := nodeMonitorService.GetOverview()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) GetNodeMetricHistory(c *gin.Context) {
	var req dto.NodeMetricHistoryReq
	_ = c.ShouldBindJSON(&req)
	res, err := nodeMonitorService.GetMetricHistory(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) TriggerNodeMonitorCollect(c *gin.Context) {
	res, err := nodeMonitorService.TriggerCollectNow()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) GetNodeMonitorConfig(c *gin.Context) {
	helper.SuccessWithData(c, nodeMonitorService.GetMonitorConfig())
}

func (b *BaseApi) UpdateNodeMonitorConfig(c *gin.Context) {
	var req dto.NodeMonitorConfig
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := nodeMonitorService.UpdateMonitorConfig(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) ListNodeAlertChannels(c *gin.Context) {
	list, err := nodeMonitorService.ListAlertChannels()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, list)
}

func (b *BaseApi) CreateNodeAlertChannel(c *gin.Context) {
	var req dto.NodeAlertChannelCreate
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	res, err := nodeMonitorService.CreateAlertChannel(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) UpdateNodeAlertChannel(c *gin.Context) {
	var req dto.NodeAlertChannelUpdate
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := nodeMonitorService.UpdateAlertChannel(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) DeleteNodeAlertChannels(c *gin.Context) {
	var req dto.NodeIDsReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := nodeMonitorService.DeleteAlertChannels(req.IDs); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) TestNodeAlertChannel(c *gin.Context) {
	var req dto.NodeAlertChannelTestReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := nodeMonitorService.TestAlertChannel(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) SearchNodeAlertEvents(c *gin.Context) {
	var req dto.NodeAlertEventSearch
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	total, items, err := nodeMonitorService.SearchAlertEvents(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, dto.PageResult{
		Items: items,
		Total: total,
	})
}

func (b *BaseApi) AckNodeAlertEvents(c *gin.Context) {
	var req dto.NodeIDsReq
	_ = c.ShouldBindJSON(&req)
	if err := nodeMonitorService.AckAlertEvents(req.IDs); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) CleanNodeAlertEvents(c *gin.Context) {
	if err := nodeMonitorService.CleanAlertEvents(); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}
