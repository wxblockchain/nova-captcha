package captcha

import (
	"errors"
	"github.com/china-wanxiang-blockchain/nova-captcha/captcha/constant"
	"github.com/china-wanxiang-blockchain/nova-captcha/captcha/model"
	"github.com/china-wanxiang-blockchain/nova-common/errcode"
	"github.com/china-wanxiang-blockchain/nova-common/logger"
	"github.com/china-wanxiang-blockchain/nova-common/model/resp"
	"github.com/gin-gonic/gin"
	"golang.org/x/net/context"
	"strings"
)

var log logger.Logger

//RegisterApi 注册api
func RegisterApi(r *gin.RouterGroup, logger logger.Logger) {
	log = logger

	r.POST(constant.GetCaptchaUrl, GetCaptcha)

	r.POST(constant.ValidateCaptchaUrl, ValidateCaptcha)
}

//GetCaptcha 获取验证码
func GetCaptcha(c *gin.Context) {
	var baseReq model.GetCaptchaReq

	if err := c.ShouldBindBodyWithJSON(&baseReq); err != nil {
		log.WithError(err).Error("invalid request")
		resp.BadRequest(c, err)
		return
	}
	clientCode := c.GetHeader(constant.HeaderClientCode)
	if strings.TrimSpace(clientCode) == "" {
		resp.BadRequest(c, ClientCodeMissingErr)
		return
	}

	baseReq.ClientCode = clientCode

	var res any
	var genErr *errcode.BizErr

	//获取gin上下文处理
	fn := Default.GetGinProcessor(c.Request.Context(), baseReq.CaptchaType)
	m := map[string]any{}
	if fn != nil {
		m = fn(c)
	}

	ctx := c.Request.Context()
	ctx = context.WithValue(ctx, "ctxMap", m)

	clientIp := c.ClientIP()
	switch baseReq.CaptchaType {
	case constant.NoticeEmail:
		var req model.GetNoticeEmailCaptchaReq
		if err := c.ShouldBindBodyWithJSON(&req); err != nil {
			log.WithError(err).Error("invalid request")
			resp.BadRequest(c, err)
			return
		}
		req.ClientCode = clientCode
		cfg := Default.cfg.NoticeEmailConfig
		//开启了双重验证
		if cfg != nil && cfg.DoubleCheck {
			if !ValidateSmartToken(c, req.Email, req.UseCase) {
				return
			}
		}
		if cfg != nil && cfg.SecureConfig.EnableIpCheck {
			req.ClientIp = clientIp
		}
		res, genErr = Default.GenerateCaptcha(ctx, &req)
	case constant.NoticePhone:
		var req model.GetNoticePhoneCaptchaReq
		if err := c.ShouldBindBodyWithJSON(&req); err != nil {
			log.WithError(err).Error("invalid request")
			resp.BadRequest(c, err)
			return
		}

		cfg := Default.cfg.NoticePhoneConfig
		if cfg != nil && cfg.DoubleCheck {
			if !ValidateSmartToken(c, req.Phone, req.UseCase) {
				return
			}
		}
		req.ClientCode = clientCode
		if cfg != nil && cfg.SecureConfig.EnableIpCheck {
			req.ClientIp = clientIp
		}
		res, genErr = Default.GenerateCaptcha(ctx, &req)
	case constant.SliderImage:
		var req model.GetSliderCaptchaReq
		if err := c.ShouldBindBodyWithJSON(&req); err != nil {
			log.WithError(err).Error("invalid request")
			resp.BadRequest(c, err)
			return
		}
		cfg := Default.cfg.SliderConfig
		req.ClientCode = clientCode
		if cfg != nil && cfg.SecureConfig.EnableIpCheck {
			req.ClientIp = clientIp
		}
		res, genErr = Default.GenerateCaptcha(ctx, &req)
	case constant.CharImage:
		var req model.GetCharCaptchaReq
		if err := c.ShouldBindBodyWithJSON(&req); err != nil {
			log.WithError(err).Error("invalid request")
			resp.BadRequest(c, err)
			return
		}
		req.ClientCode = clientCode
		cfg := Default.cfg.CharImageConfig
		if cfg != nil && cfg.SecureConfig.EnableIpCheck {
			req.ClientIp = clientIp
		}
		res, genErr = Default.GenerateCaptcha(ctx, &req)
	default:
		baseReq.ClientCode = clientCode
		res, genErr = Default.GenerateCaptcha(ctx, &baseReq)
	}

	if genErr != nil {
		log.WithError(genErr).Error("generate captcha failed")
		resp.Fail(c, genErr)
		return
	}

	resp.Success(c, res)
}

//ValidateCaptcha 验证码验证码
func ValidateCaptcha(c *gin.Context) {
	var err error
	var baseReq model.ValidateCaptchaReq
	if err := c.ShouldBindBodyWithJSON(&baseReq); err != nil {
		log.WithError(err).Error("invalid request")
		resp.BadRequest(c, err)
		return
	}

	clientCode := c.GetHeader(constant.HeaderClientCode)
	if strings.TrimSpace(clientCode) == "" {
		resp.BadRequest(c, ClientCodeMissingErr)
		return
	}
	baseReq.ClientCode = clientCode

	var res any

	ctx := c.Request.Context()
	clientIp := c.ClientIP()

	switch baseReq.CaptchaType {
	case constant.NoticeEmail:
		var req model.ValidateNoticeEmailCaptchaReq
		if err := c.ShouldBindBodyWithJSON(&req); err != nil {
			log.WithError(err).Error("invalid request")
			resp.BadRequest(c, err)
			return
		}
		req.ClientCode = clientCode
		cfg := Default.cfg.NoticeEmailConfig
		if cfg != nil && cfg.SecureConfig.EnableIpCheck {
			req.ClientIp = clientIp
		}
		res, err = Default.ValidateCaptcha(ctx, &req)
	case constant.NoticePhone:
		var req model.ValidateNoticePhoneCaptchaReq
		if err := c.ShouldBindBodyWithJSON(&req); err != nil {
			log.WithError(err).Error("invalid request")
			resp.BadRequest(c, err)
			return
		}
		req.ClientCode = clientCode
		cfg := Default.cfg.NoticePhoneConfig
		if cfg != nil && cfg.SecureConfig.EnableIpCheck {
			req.ClientIp = clientIp
		}
		res, err = Default.ValidateCaptcha(ctx, &req)
	case constant.SliderImage:
		var req model.ValidateSliderImageCaptchaReq
		if err := c.ShouldBindBodyWithJSON(&req); err != nil {
			log.WithError(err).Error("invalid request")
			resp.BadRequest(c, err)
			return
		}
		req.ClientCode = clientCode
		cfg := Default.cfg.SliderConfig
		if cfg != nil && cfg.SecureConfig.EnableIpCheck {
			req.ClientIp = clientIp
		}
		res, err = Default.ValidateCaptcha(ctx, &req)
	case constant.CharImage:
		var req model.ValidateCharImageCaptchaReq
		if err := c.ShouldBindBodyWithJSON(&req); err != nil {
			log.WithError(err).Error("invalid request")
			resp.BadRequest(c, err)
			return
		}
		req.ClientCode = clientCode
		cfg := Default.cfg.CharImageConfig
		if cfg != nil && cfg.SecureConfig.EnableIpCheck {
			req.ClientIp = clientIp
		}
		res, err = Default.ValidateCaptcha(ctx, &req)
	default:
		resp.BadRequest(c, InvalidValidateCaptchaErr)
		return
	}
	if err != nil {
		if errors.Is(err, InvalidCaptchaCodeErr) {
			resp.Fail(c, errcode.NewWithErr(errcode.InvalidCaptchaErr, err))
			return
		}
		if errors.Is(err, CodeExpiredErr) {
			resp.Fail(c, errcode.NewWithErr(errcode.CaptchaExpiredErr, err))
			return
		}
		if errors.Is(err, ErrRequestLimit) {
			resp.Fail(c, errcode.NewWithErr(errcode.RequestLimitErr, err))
			return
		}
		log.WithError(err).Error("validate captcha failed")
		resp.Fail(c, errcode.NewWithErr(errcode.ValidateCaptchaErr, err))
		return
	}
	resp.Success(c, res)
}
