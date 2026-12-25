package captcha

import (
	"errors"
	"fmt"
	"github.com/china-wanxiang-blockchain/nova-cache/cache"
	"github.com/china-wanxiang-blockchain/nova-cache/cache/ratelimit"
	"github.com/china-wanxiang-blockchain/nova-captcha/captcha/constant"
	"github.com/china-wanxiang-blockchain/nova-common/errcode"
	"github.com/china-wanxiang-blockchain/nova-common/model/resp"
	"github.com/gin-gonic/gin"
	"time"
)

var (
	rateLimitCfg = &ratelimit.Config{
		ReplenishRate:   1,
		BurstCapacity:   60,
		RequestedTokens: 60,
	}
)

// ValidateSmartToken 验证验证码
// 参数
//
//	c - gin上下文
//	target - token绑定的目标, target 需要和生成验证码时的target保持一致
//	useCase - 项目自定义的业务场景
//
// 返回
//
//	bool - 是否验证通过
func ValidateSmartToken(c *gin.Context, target, useCase string) bool {
	token := c.GetHeader(constant.HeaderSmartToken)
	clientCode := c.GetHeader(constant.HeaderClientCode)
	//token为空时
	if token == "" {
		resp.Fail(c, errcode.New(errcode.RequiredErr))
		return false
	}
	secret := Default.cfg.TokenSecret
	ctx := c.Request.Context()

	attemptKey := fmt.Sprintf(constant.TokenAttemptsKey, c.ClientIP())
	//限流检查
	if checkLimit(c, attemptKey) {
		return false
	}
	pass, claim, err := validateSmartToken(ctx, secret, &validateSmartTokenReq{
		Token:      token,
		UseCase:    useCase,
		Target:     target,
		ClientCode: clientCode,
		ClientIp:   c.ClientIP(),
	})
	if err != nil {
		Default.log.WithError(err).Error("validate token failed")
		if errors.Is(err, CheckRequestLimitErr) {
			_, _ = Default.cache.Incr(ctx, attemptKey)
			_ = Default.cache.Expire(ctx, attemptKey, time.Minute)
		}
		if errors.Is(err, CodeExpiredErr) {
			resp.Fail(c, errcode.New(errcode.SignatureExpired))
			return false
		}
		if errors.Is(err, TokenSignatureInvalidErr) {
			resp.Fail(c, errcode.New(errcode.InvalidSignature))
			return false
		}

		resp.Fail(c, errcode.New(errcode.MismatchErr))
		return false
	}
	if !pass {
		Default.log.Error("token mismatch")
		_, _ = Default.cache.Incr(ctx, attemptKey)
		_ = Default.cache.Expire(ctx, attemptKey, time.Minute)
		resp.Fail(c, errcode.New(errcode.MismatchErr))
		return false
	}

	var v string
	err = Default.cache.Get(ctx, fmt.Sprintf(constant.TokenKey, claim.CapType, claim.ID), &v)
	if err != nil {
		//token过期
		if errors.Is(err, cache.ErrEntryNotFound) {
			resp.Fail(c, errcode.New(errcode.TokenAlreadyUsedErr))
			return false
		}
		resp.Fail(c, errcode.NewInternalError(err))
		return false
	}

	//删除
	_ = Default.cache.Del(ctx, fmt.Sprintf(constant.TokenKey, claim.CapType, claim.ID))
	return true
}

// checkLimit 检查限流
func checkLimit(c *gin.Context, key string) bool {

	var cnt int64

	err := Default.cache.Get(c.Request.Context(), key, &cnt)
	if err != nil {
		if errors.Is(err, cache.ErrEntryNotFound) {
			return false
		}
		Default.log.WithError(err).Error("check limit failed")
	}

	//错误次数大于5 && 开启限流检查
	if cnt > 5 && Default.cfg.EnableTokenLimit {
		limitKey := fmt.Sprintf("validate_token_%s", c.ClientIP())
		allow, err := Default.cache.Allow(c.Request.Context(), limitKey, rateLimitCfg)
		if err != nil {
			Default.log.WithError(err).Error("check token limit failed")
			//内部错误时 暂时不触发限流
			return false
		}
		if !allow {
			Default.log.WithField("limit_key", limitKey).Warn("token limit")
			resp.Fail(c, errcode.New(errcode.RequestLimitErr))
			return true
		}
	}
	return false
}
