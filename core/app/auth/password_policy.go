package auth

import (
	"errors"
	"strconv"
	"time"

	"github.com/qq563778000-lgtm/zhi-ops/core/app/repo"
	"github.com/qq563778000-lgtm/zhi-ops/core/buserr"
	"github.com/qq563778000-lgtm/zhi-ops/core/constant"
	"github.com/qq563778000-lgtm/zhi-ops/core/utils/common"
	"github.com/gin-gonic/gin"
)

type PasswordExpirationProvider interface {
	ShouldCheckPasswordExpiration(*gin.Context) (bool, error)
	LoadPasswordExpirationTime(*gin.Context) (string, error)
}

func IsPasswordExpired(c *gin.Context, provider PasswordExpirationProvider) (bool, error) {
	daysText, err := repo.NewISettingRepo().GetValueByKey("ExpirationDays")
	if err != nil {
		return false, err
	}
	days, err := strconv.Atoi(daysText)
	if err != nil || days < 0 {
		return false, errors.New("invalid password expiration policy")
	}
	if days == 0 {
		return false, nil
	}
	if provider == nil {
		return false, errors.New("password expiration provider unavailable")
	}
	check, err := provider.ShouldCheckPasswordExpiration(c)
	if err != nil || !check {
		return false, err
	}
	deadline, err := provider.LoadPasswordExpirationTime(c)
	if err != nil {
		return false, err
	}
	expiresAt, err := time.ParseInLocation(constant.DateTimeLayout, deadline, common.LoadExpiredLocation())
	if err != nil {
		return false, err
	}
	return !time.Now().Before(expiresAt), nil
}

func RequireUnexpiredPassword(c *gin.Context, provider PasswordExpirationProvider) error {
	expired, err := IsPasswordExpired(c, provider)
	if err != nil {
		return err
	}
	if expired {
		return buserr.New("ErrPasswordExpired")
	}
	return nil
}
