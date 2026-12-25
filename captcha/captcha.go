package captcha

import (
	"context"
	"errors"
	"fmt"
	"github.com/china-wanxiang-blockchain/nova-cache/cache"
	"github.com/china-wanxiang-blockchain/nova-captcha/captcha/constant"
	"github.com/china-wanxiang-blockchain/nova-captcha/captcha/model"
	"github.com/china-wanxiang-blockchain/nova-common/errcode"
	"github.com/china-wanxiang-blockchain/nova-common/logger"
	"time"
)

type ISmartCaptcha interface {

	// GenerateCaptcha 生成验证码
	// 参数
	//   ctx - 上下文
	//   req - request
	// 返回
	//   any - 验证码信息
	//   error - 生成失败时返回
	GenerateCaptcha(ctx context.Context, req model.CaptchaReq) (any, *errcode.BizErr)

	// ValidateCaptcha 验证验证码
	// 参数
	//   ctx - 上下文
	//   req - request
	// 返回
	//   any - 验证token信息
	//   any - 验证码信息
	ValidateCaptcha(ctx context.Context, req model.BaseValidateReq) (*model.ValidateCaptchaResp, error)
}

type smartCaptcha interface {
	// GenerateCaptcha 生成验证码
	// 参数
	//   ctx - 上下文
	//   req - request
	// 返回
	//   any - 验证码信息
	//   error - 生成失败时返回
	GenerateCaptcha(ctx context.Context, req any) (any, *errcode.BizErr)

	// Validate 验证验证码
	// 参数
	//   ctx - 上下文
	//   req - request
	// 返回
	//   pass:bool - 验证码是否通过验证
	//   target:string - 用于绑定token
	//   error:error -  验证失败时返回
	Validate(ctx context.Context, req any) (pass bool, target string, err error)

	//GetSecurityConfig 过期时间
	// 参数
	//   ctx - 上下文
	// 返回
	//   SecureConfig 安全配置
	GetSecurityConfig(ctx context.Context) SecureConfig
}

type captchaHolder struct {
	log          logger.Logger
	processorMap map[constant.CapType]smartCaptcha
	configMap    map[constant.CapType]TokenConfig
	cfg          *Config
	cache        cache.AdvanceCache
}

// New 创建
func New(cfg *Config, cache cache.AdvanceCache, logger logger.Logger) (ISmartCaptcha, error) {
	//配置检查
	if cfg == nil {
		return nil, InvalidCaptchaConfigErr
	}
	if cache == nil {
		return nil, InvalidCaptchaCacheErr
	}
	if logger == nil {
		return nil, InvalidCaptchaLogErr
	}
	logger.Infof(">>>captcha config: %+v", cfg)
	//保证安全性，jwt token的秘钥要大于32位
	if len(cfg.TokenSecret) < 32 {
		return nil, WeakSecretKeyErr
	}
	processorMap := map[constant.CapType]smartCaptcha{}
	configMap := map[constant.CapType]TokenConfig{}
	if cfg.NoticeEmailConfig != nil {
		logger.Infof(">>>notice email config: %+v", cfg.NoticeEmailConfig)
		captcha, err := newEmailCaptcha(cfg.NoticeEmailConfig, cfg.Env, cache, logger)
		if err != nil {
			logger.WithError(err).Error("create email captcha failed")
			return nil, err
		}
		processorMap[constant.NoticeEmail] = captcha
		configMap[constant.NoticeEmail] = cfg.NoticeEmailConfig
	}

	if cfg.NoticePhoneConfig != nil {
		logger.Infof(">>>captcha notice config: %+v", cfg.NoticePhoneConfig)
		captcha, err := newPhoneCaptcha(cfg.NoticePhoneConfig, cfg.Env, cache, logger)
		if err != nil {
			logger.WithError(err).Error("create phone captcha failed")
			return nil, err
		}
		processorMap[constant.NoticePhone] = captcha
		configMap[constant.NoticePhone] = cfg.NoticePhoneConfig
	}

	if cfg.CharImageConfig != nil {
		logger.Infof(">>>captcha char image: %+v", cfg.CharImageConfig)
		captcha, err := newCharCaptcha(cfg.CharImageConfig, cfg.Env, cache, logger)
		if err != nil {
			logger.WithError(err).Error("create char captcha failed")
			return nil, err
		}
		processorMap[constant.CharImage] = captcha
		configMap[constant.CharImage] = cfg.CharImageConfig
	}

	if cfg.SliderConfig != nil {
		logger.Infof(">>>captcha slider: %+v", cfg.SliderConfig)
		captcha, err := newSliderCaptcha(cfg.SliderConfig, cfg.Env, cache, logger)
		if err != nil {
			logger.WithError(err).Error("create slider captcha failed")
			return nil, err
		}
		processorMap[constant.SliderImage] = captcha
		configMap[constant.SliderImage] = cfg.SliderConfig
	}

	err := loadBackground(cfg.BackgroundLoader)
	if err != nil {
		logger.WithError(err).Error("load background failed")
		return nil, err
	}

	return &captchaHolder{
		log:          logger,
		processorMap: processorMap,
		configMap:    configMap,
		cfg:          cfg,
		cache:        cache,
	}, nil
}

// GenerateCaptcha 生成验证码
// 参数
//
//	ctx - 上下文
//	req - request
//
// 返回
//
//	any - 验证码信息
//	error - 生成失败时返回
func (h *captchaHolder) GenerateCaptcha(ctx context.Context, req model.CaptchaReq) (any, *errcode.BizErr) {
	captchaReq := req.GetBaseCaptchaReq()
	if processor, ok := h.processorMap[captchaReq.CaptchaType]; ok {
		config := processor.GetSecurityConfig(ctx)

		limitKey := captchaReq.ClientCode
		if captchaReq.ClientIp != "" && config.EnableIpCheck {
			//开启ip check
			limitKey = captchaReq.ClientIp
		}

		//大于0时表示开启限流
		if config.RateLimit.RequestedTokens > 0 {
			key := fmt.Sprintf("%s_%s", captchaReq.CaptchaType, limitKey)
			allow, err := h.cache.Allow(ctx, key, &config.RateLimit)
			if err != nil {
				return nil, errcode.NewInternalError(err)
			}
			if !allow {
				return nil, errcode.New(errcode.RequestLimitErr)
			}
		}
		return processor.GenerateCaptcha(ctx, req)
	}

	return nil, errcode.New(errcode.UnsupportedTypeErr)
}

// ValidateCaptcha 验证验证码
// 参数
//
//	ctx - 上下文
//	req - request
//
// 返回
//
//	ValidateCaptchaResp - 验证token信息
//	error - 验证码信息
//	  InvalidValidateCaptchaErr - 非法的验证请求
//	  InvalidCaptchaCodeErr - 错误的验证码
//	  UnsupportedCaptchaTypeErr - 不支持的验证码类型
func (h *captchaHolder) ValidateCaptcha(ctx context.Context, req model.BaseValidateReq) (*model.ValidateCaptchaResp, error) {

	baseReq := req.GetBaseValidateReq()

	if processor, ok := h.processorMap[baseReq.CaptchaType]; ok {

		cfg := processor.GetSecurityConfig(ctx)
		lockKey := baseReq.ClientCode
		if baseReq.ClientIp != "" {
			lockKey = baseReq.ClientIp
		}

		//1. 验证是否锁定
		var lock string
		err := h.cache.Get(ctx, fmt.Sprintf(constant.LockKey, lockKey), &lock)
		if err != nil {
			if !errors.Is(err, cache.ErrEntryNotFound) {
				// 其他错误，返回
				return nil, err
			}
		} else {
			// 已被锁定，返回错误
			return nil, ErrRequestLimit
		}

		//2. 执行验证
		pass, target, err := processor.Validate(ctx, req)
		if err != nil {
			if errors.Is(err, cache.ErrEntryNotFound) {
				return nil, CodeExpiredErr
			}
			return nil, err
		}
		if !pass {
			attemptCnt, err := h.cache.Incr(ctx, fmt.Sprintf(constant.AttemptsKey, lockKey))
			if err != nil {
				return nil, err
			}
			if attemptCnt > int64(cfg.MaxAttempts) {
				// 超过最大尝试次数，锁定
				err := h.cache.Set(ctx, fmt.Sprintf(constant.LockKey, lockKey), "1", cfg.FreezeDuration)
				if err != nil {
					return nil, err
				}
			} else {
				_ = h.cache.Expire(ctx, fmt.Sprintf(constant.LockKey, lockKey), cfg.FreezeDuration)
			}
			//验证不通过返回错误验证码
			return nil, InvalidCaptchaCodeErr
		}

		// 3. 验证通过删除缓存
		_ = h.cache.Del(ctx, fmt.Sprintf(constant.CodeKey, baseReq.CaptchaType, baseReq.CaptchaNo))

		//验证通过后，生成token
		token, tokenId, err := generateSmartToken(ctx, h.cfg.TokenSecret, &generateSmartTokenReq{
			CapType:    baseReq.CaptchaType,
			UseCase:    baseReq.UseCase,
			ClientCode: baseReq.ClientCode,
			Target:     target,
		}, cfg.Expiry)

		err = h.cache.Set(ctx, fmt.Sprintf(constant.TokenKey, baseReq.CaptchaType, tokenId), "1", cfg.Expiry+time.Second)
		if err != nil {
			//缓存token
			return nil, err
		}

		return &model.ValidateCaptchaResp{
			CaptchaType: baseReq.CaptchaType,
			UseCase:     baseReq.UseCase,
			Token:       token,
		}, nil
	}

	return nil, UnsupportedCaptchaTypeErr
}

// GetGinProcessor 获取gin的上下文处理
// 参数
//
//	ctx - 上下文
//	capType - 验证码类型
func (h *captchaHolder) GetGinProcessor(ctx context.Context, capType constant.CapType) GinContextProcessor {
	if cfg, ok := h.configMap[capType]; ok {
		return cfg.GetGinContextProcessor()
	}
	return nil
}
