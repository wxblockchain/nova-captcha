package captcha

import (
	"errors"
)

var (
	InvalidCaptchaConfigErr = errors.New("invalid captcha config")
	InvalidCaptchaCacheErr  = errors.New("invalid captcha cache")
	InvalidCaptchaLogErr    = errors.New("invalid captcha log")

	WeakSecretKeyErr = errors.New("weak secret key, must be greater than 32")

	UnsupportedCaptchaTypeErr = errors.New("unsupported captcha type")

	InvalidValidateCaptchaErr = errors.New("invalid validate captcha request")

	ClientCodeMissingErr = errors.New("client code missing")

	UnsupportedCodeTypeErr = errors.New("unsupported code type")

	InvalidCaptchaCodeErr = errors.New("invalid captcha code")
	CodeExpiredErr        = errors.New("captcha code expired")
	ErrRequestLimit       = errors.New("request limit exceeded")

	//CheckRequestLimitErr 需要检查是否超过限流
	CheckRequestLimitErr = errors.New("need check request limit")

	TokenSignatureInvalidErr = errors.New("token signature is invalid")
)
