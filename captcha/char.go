package captcha

import (
	"context"
	"fmt"
	"github.com/china-wanxiang-blockchain/nova-cache/cache"
	"github.com/china-wanxiang-blockchain/nova-captcha/captcha/constant"
	"github.com/china-wanxiang-blockchain/nova-captcha/captcha/model"
	"github.com/china-wanxiang-blockchain/nova-common/env"
	"github.com/china-wanxiang-blockchain/nova-common/errcode"
	"github.com/china-wanxiang-blockchain/nova-common/logger"
	"github.com/mojocn/base64Captcha"
)

type charCaptcha struct {
	cfg     *CharImageConfig
	cache   cache.AdvanceCache
	log     logger.Logger
	env     env.Env //环境
	captcha *base64Captcha.Captcha
}

type charCacheValue struct {
	ClientCode string `json:"client_code"` //客户端编码
	Code       string `json:"code"`        //验证码
	UseCase    string `json:"use_case"`    //使用场景
	Target     string `json:"target"`      //绑定目标
}

func newCharCaptcha(cfg *CharImageConfig, env env.Env, cache cache.AdvanceCache, logger logger.Logger) (smartCaptcha, error) {
	cfg.Length = zeroDefaultInt(cfg.Length, 5)
	cfg.Width = max(cfg.Width, 150)
	cfg.Height = max(cfg.Height, 80)
	cfg.FontSize = max(cfg.FontSize, 14)

	securityDefault(&cfg.SecureConfig)

	var driver base64Captcha.Driver
	switch cfg.CodeType {
	case constant.Digit:
		driver = base64Captcha.NewDriverDigit(cfg.Height, cfg.Width, cfg.Length, 0.7, 80)
	case constant.Alphabet:
		driver = base64Captcha.NewDriverString(cfg.Height, cfg.Width, 3,
			base64Captcha.OptionShowHollowLine, cfg.Length, constant.AlphabetString,
			nil, nil, nil)
	case constant.AlphabetDigit:
		driver = base64Captcha.NewDriverString(cfg.Height, cfg.Width, 3,
			base64Captcha.OptionShowHollowLine, cfg.Length, constant.AlphabetString,
			nil, nil, nil)
	default:
		driver = base64Captcha.NewDriverDigit(cfg.Height, cfg.Width, cfg.Length, 0.7, 80)
	}

	captcha := base64Captcha.NewCaptcha(driver, &NoOpStore{})

	return &charCaptcha{
		cfg:     cfg,
		cache:   cache,
		log:     logger,
		env:     env,
		captcha: captcha,
	}, nil
}

// GenerateCaptcha 生成验证码
// 参数
//   ctx - 上下文
//   req - request
// 返回
//   any - 验证码信息
//   error - 生成失败时返回
func (c *charCaptcha) GenerateCaptcha(ctx context.Context, req any) (any, *errcode.BizErr) {
	if captchaReq, ok := req.(*model.GetCharCaptchaReq); !ok {
		return nil, errcode.New(errcode.InvalidRequestErr)
	} else {
		_, s, answer, err := c.captcha.Generate()
		if err != nil {
			c.log.WithError(err).Error("generate captcha failed")
			return nil, errcode.NewInternalError(err)
		}
		captchaNo := generateId()

		err = c.cache.Set(ctx, fmt.Sprintf(constant.CodeKey, captchaReq.CaptchaType, captchaNo), &charCacheValue{
			Code:       answer,
			ClientCode: captchaReq.ClientCode,
			UseCase:    captchaReq.UseCase,
			Target:     captchaReq.Target,
		}, c.cfg.SecureConfig.Expiry)

		if err != nil {
			c.log.WithError(err).Error("set captcha failed")
			return nil, errcode.NewInternalError(err)
		}

		resp := &model.CharImageCaptchaResp{
			GeneralCaptchaResp: model.GeneralCaptchaResp{
				UseCase:     captchaReq.UseCase,
				CaptchaType: captchaReq.CaptchaType,
				CaptchaNo:   captchaNo,
			},
			CaptchaImage: s,
		}

		if env.IsDebugEnv(c.env) {
			resp.Code = answer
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
func (c *charCaptcha) Validate(ctx context.Context, req any) (pass bool, target string, err error) {
	if captchaReq, ok := req.(*model.ValidateCharImageCaptchaReq); !ok {
		return false, "", InvalidValidateCaptchaErr
	} else {
		var cacheValue charCacheValue
		err := c.cache.Get(ctx, fmt.Sprintf(constant.CodeKey, captchaReq.CaptchaType, captchaReq.CaptchaNo), &cacheValue)
		if err != nil {
			c.log.WithError(err).Error("get captcha cache failed")
			return false, "", err
		}
		if captchaReq.Code != cacheValue.Code ||
			captchaReq.ClientCode != cacheValue.ClientCode ||
			captchaReq.UseCase != cacheValue.UseCase {
			return false, "", nil
		}
		return true, cacheValue.Target, nil
	}
}

//GetSecurityConfig 过期时间
// 参数
//   ctx - 上下文
// 返回
//   SecureConfig 安全配置
func (c *charCaptcha) GetSecurityConfig(ctx context.Context) SecureConfig {
	return c.cfg.SecureConfig
}
