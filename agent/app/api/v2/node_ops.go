package v2

import (
	"github.com/gin-gonic/gin"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/api/v2/helper"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/dto"
)

func (b *BaseApi) GetAgentUpgradeStatus(c *gin.Context) {
	res, err := nodeOpsService.GetUpgradeStatus()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) TriggerAgentDirectUpgrade(c *gin.Context) {
	var req dto.AgentDirectUpgradeReq
	if err := helper.CheckBind(&req, c); err != nil {
		return
	}
	if err := nodeOpsService.TriggerDirectUpgrade(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) UploadAndUpgradeAgent(c *gin.Context) {
	version := c.GetHeader("X-ZhiOps-Version")
	sha256Hex := c.GetHeader("X-ZhiOps-Sha256")
	filename := c.GetHeader("X-ZhiOps-Filename")
	if err := nodeOpsService.UploadAndUpgrade(c.Request.Body, version, sha256Hex, filename); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) RollbackAgentUpgrade(c *gin.Context) {
	var req dto.AgentRollbackReq
	_ = c.ShouldBindJSON(&req)
	if err := nodeOpsService.RollbackUpgrade(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) ExecNodeCommand(c *gin.Context) {
	var req dto.AgentNodeExecReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	res, err := nodeOpsService.ExecCommand(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}
