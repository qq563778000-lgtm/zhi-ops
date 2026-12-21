package v2

import (
	"github.com/gin-gonic/gin"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/api/v2/helper"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/dto"
)

func (b *BaseApi) GetNodesUpgradeStatus(c *gin.Context) {
	if !requireUpgradeAdmin(c) {
		return
	}
	var req dto.NodeIDsReq
	_ = c.ShouldBindJSON(&req)
	res, err := nodeOpsService.GetNodesUpgradeStatus(req.IDs)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) BatchUpgradeNodes(c *gin.Context) {
	if !requireUpgradeAdmin(c) {
		return
	}
	var req dto.BatchUpgradeNodesReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	res, err := nodeOpsService.BatchUpgradeNodes(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) RollbackRemoteNode(c *gin.Context) {
	if !requireUpgradeAdmin(c) {
		return
	}
	var req dto.RemoteRollbackNodeReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := nodeOpsService.RollbackRemoteNode(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) BatchExecNodes(c *gin.Context) {
	if !requireUpgradeAdmin(c) {
		return
	}
	var req dto.BatchExecNodesReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	res, err := nodeOpsService.BatchExecNodes(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}
