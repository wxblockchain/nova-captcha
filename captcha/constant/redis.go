package constant

const (
	LockKey          = "smart-captcha:lock:%s"           //客户端锁定 绑定client code
	AttemptsKey      = "smart-captcha:attempts:code:%s"  //验证码尝试次数 绑定client code
	CodeKey          = "smart-captcha:code:%s:%s"        //验证码信息 绑定captcha_type captcha_no
	TokenKey         = "smart-captcha:token:%s:%s"       //验证码token
	TokenAttemptsKey = "smart-captcha:attempts:token:%s" //验证码token尝试次数 绑定client code
)
