package captcha

import "time"

func securityDefault(cfg *SecureConfig) {
	cfg.FreezeDuration = zeroDefault(cfg.FreezeDuration*time.Second, time.Minute*30)
	cfg.Expiry = zeroDefault(cfg.Expiry*time.Second, time.Minute*2)
	cfg.MaxAttempts = zeroDefaultInt(cfg.MaxAttempts, 5)
}
