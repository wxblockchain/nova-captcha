package captcha

import (
	"context"
	"github.com/china-wanxiang-blockchain/nova-cache/cache"
	"github.com/china-wanxiang-blockchain/nova-captcha/captcha/constant"
	"github.com/china-wanxiang-blockchain/nova-captcha/captcha/model"
	"github.com/china-wanxiang-blockchain/nova-common/env"
	"github.com/china-wanxiang-blockchain/nova-common/errcode"
	"github.com/china-wanxiang-blockchain/nova-common/logger"
)

type phoneCaptcha struct {
	cfg   *NoticePhoneConfig
	cache cache.AdvanceCache
	log   logger.Logger
	env   env.Env //环境
}

//newPhoneCaptcha 创建短信通知验证码
func newPhoneCaptcha(cfg *NoticePhoneConfig, env env.Env, cache cache.AdvanceCache, logger logger.Logger) (smartCaptcha, error) {
	cfg.Length = zeroDefaultInt(cfg.Length, 5)

	securityDefault(&cfg.SecureConfig)

	return &phoneCaptcha{
		cfg:   cfg,
		cache: cache,
		log:   logger,
		env:   env,
	}, nil
}

// GenerateCaptcha 生成验证码
// 参数
//   ctx - 上下文
//   req - request
// 返回
//   any - 验证码信息
//   error - 生成失败时返回
func (e *phoneCaptcha) GenerateCaptcha(ctx context.Context, req any) (any, *errcode.BizErr) {
	if captchaReq, ok := req.(model.GetNoticePhoneCaptchaReq); !ok {
		return nil, errcode.New(errcode.InvalidRequestErr)
	} else {
		captchaNo, code, err := generateNotice(ctx, &generateNoticeReq{
			Expiry:     e.cfg.SecureConfig.Expiry,
			Target:     captchaReq.Phone,
			ClientCode: captchaReq.ClientCode,
			UseCase:    captchaReq.UseCase,
			Length:     e.cfg.Length,
			CodeType:   e.cfg.CodeType,
			CapType:    constant.NoticePhone,
			Env:        e.env,
			MockCode:   e.cfg.MockCode,
		}, e.cache, e.cfg.NoticeFunc)
		if err != nil {
			return nil, err
		}
		resp := &model.GeneralCaptchaResp{
			CaptchaNo:   captchaNo,
			CaptchaType: captchaReq.CaptchaType,
			UseCase:     captchaReq.UseCase,
		}

		//调试环境 返回验证码 用于测试
		if env.IsDebugEnv(e.env) {
			resp.Code = code
		}
		return resp, nil
	}
}

// Validate 验证验证码
// 参数
//   ctx - 上下文
//   req - request
// 返回
//   pass:bool - 验证码是否通过验证
//   target:string - 用于绑定token
//   error:error -  验证失败时返回
func (e *phoneCaptcha) Validate(ctx context.Context, req any) (pass bool, target string, err error) {
	if captchaReq, ok := req.(*model.ValidateNoticePhoneCaptchaReq); !ok {
		return false, "", InvalidValidateCaptchaErr
	} else {
		target = captchaReq.Phone
		pass, err = validateCode(ctx, &validateCodeReq{
			Target:     captchaReq.Phone,
			UseCase:    captchaReq.UseCase,
			CapType:    captchaReq.CaptchaType,
			ClientCode: captchaReq.ClientCode,
			CaptchaNo:  captchaReq.CaptchaNo,
			Code:       captchaReq.Code,
		}, e.cache)
		return
	}
}

//GetSecurityConfig 过期时间
// 参数
//   ctx - 上下文
// 返回
//   SecureConfig 安全配置
func (e *phoneCaptcha) GetSecurityConfig(ctx context.Context) SecureConfig {
	return e.cfg.SecureConfig
}
