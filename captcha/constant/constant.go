package constant

type CapType string

const (
	GetCaptchaUrl      = "/api/v1/common/smart-captcha"
	ValidateCaptchaUrl = "/api/v1/common/smart-captcha/validate"

	NoticeEmail CapType = "notice-email" //邮件验证码
	NoticePhone CapType = "notice-phone" //短信验证码
	SliderImage CapType = "slider-image" //滑块验证码
	CharImage   CapType = "char-image"   //普通字符验证码

)

type CodeType int32

const (
	Digit         CodeType = iota //数字
	Alphabet                      //字母
	AlphabetDigit                 //字母和数字
	Customer                      //自定义

	AlphabetString      = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	AlphabetDigitString = "abcdefghijklmnopqrstuvwxyz0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
)

//Header 请求头相关常量
const (
	Header           = ""
	HeaderClientCode = "wx-client-code"
	HeaderSmartToken = "wx-smart-token"
)
