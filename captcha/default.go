package captcha

import (
	"github.com/china-wanxiang-blockchain/nova-cache/cache"
	"github.com/china-wanxiang-blockchain/nova-common/logger"
)

var Default *captchaHolder

//InitDefault 初始化默认的验证码实现
func InitDefault(cfg *Config, cache cache.AdvanceCache, logger logger.Logger) (ISmartCaptcha, error) {
	captcha, err := New(cfg, cache, logger)
	if err != nil {
		return nil, err
	}
	Default = captcha.(*captchaHolder)
	return captcha, nil
}
