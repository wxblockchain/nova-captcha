package model

import "github.com/wxblockchain/nova-captcha/captcha/constant"

type NoticeReq struct {
	Target   string           //目标,手机号或者邮箱
	Code     string           //验证码
	UseCase  string           //使用场景
	CapType  constant.CapType //验证码类型
	ValueMap map[string]any
}
