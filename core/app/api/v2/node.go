package v2

import (
	"github.com/qq563778000-lgtm/zhi-ops/core/app/api/v2/helper"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/dto"
	"github.com/gin-gonic/gin"
)

func (b *BaseApi) SearchNodes(c *gin.Context) {
	var req dto.NodeSearch
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	total, list, err := nodeService.Search(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, dto.PageResult{
		Items: list,
		Total: total,
	})
}

func (b *BaseApi) ListNodeOptions(c *gin.Context) {
	var req dto.NodeListReq
	_ = c.ShouldBindJSON(&req)
	list, err := nodeService.ListOptions(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, list)
}

func (b *BaseApi) ListSimpleNodes(c *gin.Context) {
	list, err := nodeService.ListSimpleAll()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, list)
}

func (b *BaseApi) CreateNode(c *gin.Context) {
	var req dto.NodeCreate
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	res, err := nodeService.Create(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) UpdateNode(c *gin.Context) {
	var req dto.NodeUpdate
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := nodeService.Update(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) DeleteNodes(c *gin.Context) {
	var req dto.NodeIDsReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := nodeService.Delete(req.IDs); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) ToggleNodeFavorite(c *gin.Context) {
	var req dto.NodeFavoriteReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := nodeService.ToggleFavorite(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) TestNodeConnection(c *gin.Context) {
	var req dto.NodeTestReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	res, err := nodeService.Test(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) CheckNodesHealth(c *gin.Context) {
	var req dto.NodeIDsReq
	_ = c.ShouldBindJSON(&req)
	res, err := nodeService.CheckHealth(req.IDs)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) GetNodeInstallScript(c *gin.Context) {
	var req dto.NodeInstallScriptReq
	_ = c.ShouldBindJSON(&req)
	res, err := nodeService.GenerateInstallScript(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}
