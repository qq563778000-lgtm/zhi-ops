package v2

import (
	"github.com/gin-gonic/gin"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/api/v2/helper"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/dto"
)

func (b *BaseApi) GetEcosystemCatalog(c *gin.Context) {
	force := c.Query("sync") == "1" || c.Query("sync") == "true"
	res, err := ecosystemService.GetCatalog(force)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, res)
}

func (b *BaseApi) SaveEcosystemCustomSuite(c *gin.Context) {
	var req dto.EcosystemSuiteDTO
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := ecosystemService.SaveCustomSuite(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) DeleteEcosystemCustomSuite(c *gin.Context) {
	var req dto.EcosystemDeleteKeyReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := ecosystemService.DeleteCustomSuite(req.Key); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) SaveEcosystemRemoteSource(c *gin.Context) {
	var req dto.EcosystemSourceDTO
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := ecosystemService.SaveRemoteSource(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

func (b *BaseApi) DeleteEcosystemRemoteSource(c *gin.Context) {
	var req dto.EcosystemDeleteKeyReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := ecosystemService.DeleteRemoteSource(req.Key); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}
