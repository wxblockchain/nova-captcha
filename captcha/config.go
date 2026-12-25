package captcha

import (
	"context"
	"embed"
	"github.com/china-wanxiang-blockchain/nova-cache/cache/ratelimit"
	"github.com/china-wanxiang-blockchain/nova-captcha/captcha/constant"
	"github.com/china-wanxiang-blockchain/nova-captcha/captcha/model"
	"github.com/china-wanxiang-blockchain/nova-common/env"
	"github.com/china-wanxiang-blockchain/nova-common/errcode"
	"github.com/gin-gonic/gin"
	"time"
)

type NoticeFunc func(ctx context.Context, req model.NoticeReq) *errcode.BizErr

//GinContextProcessor gin的上下文处理
type GinContextProcessor func(ctx *gin.Context) map[string]any

type TokenConfig interface {

	//GetGinContextProcessor 获取gin的上下文处理器
	GetGinContextProcessor() GinContextProcessor
}

type Config struct {
	Env               env.Env            `mapstructure:"env"`                 //环境配置
	EnableTokenLimit  bool               `mapstructure:"enable_token_limit"`  //Token开启限流
	TokenSecret       string             `mapstructure:"token_secret"`        //HS256 要求密钥长度至少 32 位, 推荐使用64位提升安全性
	CharImageConfig   *CharImageConfig   `mapstructure:"char_image_config"`   //图形验证码配置
	SliderConfig      *SliderConfig      `mapstructure:"slider_config"`       //滑块验证码配置
	NoticePhoneConfig *NoticePhoneConfig `mapstructure:"notice_phone_config"` //手机通知验证码
	NoticeEmailConfig *NoticeEmailConfig `mapstructure:"notice_email_config"` //邮箱通知验证码
	BackgroundLoader  BackgroundLoader   //背景图加载器 返回的格式background
}

type TokenSecureConfig struct {
	//限流配置
	RateLimit     ratelimit.Config `mapstructure:"rate_limit"`      //限流配置
	EnableIpCheck bool             `mapstructure:"enable_ip_check"` // 开启ip检查
}

type SecureConfig struct {
	//限流配置
	RateLimit      ratelimit.Config `mapstructure:"rate_limit"`      //限流配置
	EnableIpCheck  bool             `mapstructure:"enable_ip_check"` // 开启ip检查
	MaxAttempts    int              `mapstructure:"max_attempts"`    // 最大尝试次数
	FreezeDuration time.Duration    `mapstructure:"freeze_duration"` // 冻结时长, 单位秒, 默认30分钟
	Expiry         time.Duration    `mapstructure:"expiry"`          // 过期时间, 单位秒, 默认2分钟
}

type CharImageConfig struct {
	SecureConfig        SecureConfig        `mapstructure:"secure_config"` //安全配置
	Width               int                 `mapstructure:"width"`         //图片宽度
	Height              int                 `mapstructure:"height"`        //图片高度
	Length              int                 `mapstructure:"length"`        //字符数
	FontSize            int                 `mapstructure:"font_size"`     //字体大小
	Disturb             bool                `mapstructure:"disturb"`       //开启干扰
	CodeType            constant.CodeType   `mapstructure:"code_type"`     //验证码字符类型 数字，字母, 字母数字, 自定义
	GinContextProcessor GinContextProcessor //gin上下文处理
}

func (c *CharImageConfig) GetGinContextProcessor() GinContextProcessor {
	return c.GinContextProcessor
}

type SliderConfig struct {
	SecureConfig        SecureConfig             `mapstructure:"secure_config"` //去哪去哪配置
	Tolerance           int32                    `mapstructure:"tolerance"`     //误差, 像素
	UseDefault          bool                     `mapstructure:"use_default"`   //使用默认背景图
	Offset              int32                    `mapstructure:"offset"`        //拼图出现的位置偏移, 不配置默认20
	SliderLoader        func() (embed.FS, error) //返回FS用于加载滑块
	GinContextProcessor GinContextProcessor      //gin上下文处理
}

func (c *SliderConfig) GetGinContextProcessor() GinContextProcessor {
	return c.GinContextProcessor
}

type NoticeEmailConfig struct {
	SecureConfig        SecureConfig        `mapstructure:"secure_config"` //安全配置
	MockCode            string              `mapstructure:"mock_code"`     //非生产mock代码
	DoubleCheck         bool                `mapstructure:"double_check"`  //双重验证
	Length              int                 `mapstructure:"length"`        //字符数
	CodeType            constant.CodeType   `mapstructure:"code_type"`     //验证码字符类型 数字，字母, 字母数字, 自定义
	NoticeFunc          NoticeFunc          //通知函数
	GinContextProcessor GinContextProcessor //gin上下文处理
}

func (c *NoticeEmailConfig) GetGinContextProcessor() GinContextProcessor {
	return c.GinContextProcessor
}

type NoticePhoneConfig struct {
	SecureConfig        SecureConfig        `mapstructure:"secure_config"` //安全配置
	MockCode            string              `mapstructure:"mock_code"`     //非生产mock
	DoubleCheck         bool                `mapstructure:"double_check"`  //双重验证
	Length              int                 `mapstructure:"length"`        //字符数
	CodeType            constant.CodeType   `mapstructure:"code_type"`     //验证码字符类型 数字，字母, 字母数字, 自定义
	NoticeFunc          NoticeFunc          //通知函数
	GinContextProcessor GinContextProcessor //gin上下文处理
}

func (c *NoticePhoneConfig) GetGinContextProcessor() GinContextProcessor {
	return c.GinContextProcessor
}
