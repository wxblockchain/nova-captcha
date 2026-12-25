# 验证码接入

通过 `captcha.Config` 配置验证码。调用 `captcha.InitDefault` 初始化默认实例后，可通过 `captcha.RegisterApi` 注册 Gin 路由。

- [配置字段](../captcha/config.go)
- [API 定义](../captcha/api.go)
- [滑块验证码示例](../captcha/slider_test.go)

为每个环境设置独立的 `token_secret`，长度至少为 32 字节。请勿将密钥写入源码。
