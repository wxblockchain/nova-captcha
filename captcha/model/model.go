package model

import "github.com/china-wanxiang-blockchain/nova-captcha/captcha/constant"

type CaptchaReq interface {
	//GetBaseCaptchaReq 查询基础请求
	GetBaseCaptchaReq() *GetCaptchaReq
}

type BaseValidateReq interface {

	//GetBaseValidateReq 获取基础验证请求
	GetBaseValidateReq() ValidateCaptchaReq
}

//GetCaptchaReq 获取验证码请求
type GetCaptchaReq struct {
	UseCase     string           `json:"use_case" binding:"required"`                                                             //业务场景
	CaptchaType constant.CapType `json:"captcha_type" binding:"required,oneof=notice-email notice-phone slider-image char-image"` //验证码类型
	ClientCode  string           `json:"-"`                                                                                       //客户端编码
	ClientIp    string           `json:"-"`                                                                                       //客户端ip
}

func (g *GetCaptchaReq) GetBaseCaptchaReq() *GetCaptchaReq {
	return g
}

type GetCharCaptchaReq struct {
	GetCaptchaReq
	Target string `json:"target" binding:"max=150"`
}

//GetNoticePhoneCaptchaReq 获取手机验证码请求
type GetNoticePhoneCaptchaReq struct {
	GetCaptchaReq
	Phone string `json:"phone"` //手机号
}

//GetNoticeEmailCaptchaReq 获取邮箱验证码请求
type GetNoticeEmailCaptchaReq struct {
	GetCaptchaReq
	Email string `json:"email"` //邮箱
}

type GetSliderCaptchaReq struct {
	GetCaptchaReq
	Width  float32 `json:"width"`                    //宽度
	Target string  `json:"target" binding:"max=150"` //保护目标
}

//SliderImageCaptchaResp 滑块验证码响应
type SliderImageCaptchaResp struct {
	CaptchaType           constant.CapType `json:"captcha_type"`            // 验证码类型 slide-image,char-image,click-char,notice-phone,notice-email
	CaptchaNo             string           `json:"captcha_no"`              // 验证码编号
	UseCase               string           `json:"use_case"`                // 业务类型 login, reset-password
	BackgroundImage       string           `json:"background_image"`        // 验证码背景图
	SlideImage            string           `json:"slide_image"`             // 滑块图
	BackgroundImageWidth  int32            `json:"background_image_width"`  // 背景图宽度
	BackgroundImageHeight int32            `json:"background_image_height"` // 背景图高度
	SlideImageWidth       int32            `json:"slide_image_width"`       // 滑块宽度
	Target                string           `json:"target"`                  //保护目标
	X                     int32            `json:"x" binding:"omitempty"`   // dev，it, uat 可以配置返回 用于测试
	Y                     int32            `json:"y" binding:"omitempty"`   // dev，it, uat 可以配置返回 用于测试
}

type CharImageCaptchaResp struct {
	GeneralCaptchaResp
	CaptchaImage string `json:"captcha_image"`
}

//GeneralCaptchaResp 通用code型响应
type GeneralCaptchaResp struct {
	CaptchaType constant.CapType `json:"captcha_type"`             // 验证码类型 slide-image,char-image,click-char,notice-phone,notice-email
	CaptchaNo   string           `json:"captcha_no"`               // 验证码编号
	UseCase     string           `json:"use_case"`                 // 业务类型 login, reset-password
	Code        string           `json:"code" binding:"omitempty"` // 验证码, 测试的时候返回
}

type ValidateCaptchaReq struct {
	CaptchaType constant.CapType `json:"captcha_type" binding:"required,oneof=notice-email notice-phone slider-image char-image"` //验证码类型 slider-image,char-image,click-char,notice
	CaptchaNo   string           `json:"captcha_no" binding:"required"`                                                           //验证码编号
	UseCase     string           `json:"use_case"`                                                                                //业务类型 login, reset-password
	ClientCode  string           `json:"-"`                                                                                       //客户端编码
	ClientIp    string           `json:"-"`                                                                                       //客户端ip
}

func (v *ValidateCaptchaReq) GetBaseValidateReq() ValidateCaptchaReq {
	return *v
}

//ValidateSliderImageCaptchaReq 滑块验证码验证请求
type ValidateSliderImageCaptchaReq struct {
	ValidateCaptchaReq
	X int32 `json:"x"`
}

//ValidateNoticePhoneCaptchaReq 短信通知验证码
type ValidateNoticePhoneCaptchaReq struct {
	ValidateCaptchaReq
	Phone string `json:"phone" binding:"max=20"`         //手机号
	Code  string `json:"code" binding:"required,max=15"` //验证码必填
}

//ValidateNoticeEmailCaptchaReq 邮件通知验证码
type ValidateNoticeEmailCaptchaReq struct {
	ValidateCaptchaReq
	Email string `json:"email" binding:"max=150"`        //邮箱
	Code  string `json:"code" binding:"required,max=15"` //验证码必填
}

//ValidateCharImageCaptchaReq 图形验证码验证请求
type ValidateCharImageCaptchaReq struct {
	ValidateCaptchaReq
	Code string `json:"code" binding:"required,max=15"`
}

type ValidateCaptchaResp struct {
	CaptchaType constant.CapType `json:"captcha_type"` //验证码类型 slide-image,char-image,click-char,notice
	UseCase     string           `json:"use_case"`     //业务类型 login, reset-password
	Token       string           `json:"token"`        //验证完后的token, 在业务接口或者通知类验证码接口携带
}
