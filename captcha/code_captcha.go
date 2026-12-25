package captcha

import (
	"context"
	"crypto/rand"
	"fmt"
	"github.com/china-wanxiang-blockchain/nova-cache/cache"
	"github.com/china-wanxiang-blockchain/nova-common/env"
	"github.com/china-wanxiang-blockchain/nova-common/errcode"
	"io"
	mrand "math/rand"
	"strings"
	"time"

	"github.com/china-wanxiang-blockchain/nova-captcha/captcha/constant"
	"github.com/china-wanxiang-blockchain/nova-captcha/captcha/model"
)

type generateNoticeReq struct {
	Target     string            //手机号、邮箱
	UseCase    string            //使用场景
	CapType    constant.CapType  //验证码类型
	CodeType   constant.CodeType //验证码种类
	Length     int               //验证码长度
	Expiry     time.Duration     //过期时间
	ClientCode string            //客户端编码
	MockCode   string            //mock 验证码
	Env        env.Env           //环境
}

type validateCodeReq struct {
	Target     string
	UseCase    string
	CapType    constant.CapType
	ClientCode string
	CaptchaNo  string
	Code       string //用户输入的验证码
}

type codeCaptcha struct {
	ClientCode string `json:"client_code"` //客户端编码
	CaptchaNo  string `json:"captcha_no"`  //验证码编号
	Target     string `json:"target"`      //目标
	Code       string `json:"code"`        //验证码
	UseCase    string `json:"use_case"`    //使用场景
}

func validateCode(ctx context.Context, req *validateCodeReq, c cache.AdvanceCache) (bool, error) {
	key := fmt.Sprintf(constant.CodeKey, req.CapType, req.CaptchaNo)
	var cacheValue codeCaptcha
	err := c.Get(ctx, key, &cacheValue)
	if err != nil {
		return false, err
	}
	//验证码不匹配
	if !strings.EqualFold(cacheValue.Code, req.Code) ||
		cacheValue.UseCase != req.UseCase ||
		cacheValue.Target != req.Target ||
		cacheValue.ClientCode != req.ClientCode {
		return false, InvalidCaptchaCodeErr
	}

	return true, nil
}

//生成通知类验证码
func generateNotice(ctx context.Context, req *generateNoticeReq, cache cache.AdvanceCache,
	fn NoticeFunc) (captchaNo, code string, err *errcode.BizErr) {

	//
	switch req.CodeType {
	case constant.Digit:
		code1, rdErr := randomDigit(req.Length)
		if rdErr != nil {
			return "", "", errcode.NewInternalError(rdErr)
		}
		code = code1
	case constant.Alphabet:
		code = randText(req.Length, constant.AlphabetString)
	case constant.AlphabetDigit:
		code = randText(req.Length, constant.AlphabetDigitString)
	default:
		return "", "", errcode.New(errcode.InvalidCaptchaTypeErr)
	}

	//非生产环境，如果配置了mock code，发送mock code
	if env.IsDebugEnv(req.Env) && len(req.MockCode) > 0 {
		code = req.MockCode
	}

	m := ctx.Value("ctxMap").(map[string]any)
	err = fn(ctx, model.NoticeReq{
		CapType:  req.CapType,
		Code:     code,
		UseCase:  req.UseCase,
		Target:   req.Target,
		ValueMap: m,
	})

	if err != nil {
		return "", "", err
	}

	//生成验证码编号
	captchaNo = generateId()

	//通知类的验证码
	key := fmt.Sprintf(constant.CodeKey, req.CapType, captchaNo)

	cacheErr := cache.Set(ctx, key, &codeCaptcha{
		ClientCode: req.ClientCode,
		CaptchaNo:  captchaNo,
		Target:     req.Target,
		Code:       code,
		UseCase:    req.UseCase,
	}, req.Expiry)

	if cacheErr != nil {
		return "", "", errcode.NewWithErr(errcode.SystemError, cacheErr)
	}

	return
}

// parseDigitsToString parse randomDigits to normal string
func parseDigitsToString(bytes []byte) string {
	stringB := make([]byte, len(bytes))
	for idx, by := range bytes {
		stringB[idx] = by + '0'
	}
	return string(stringB)
}

func randomDigit(length int) (string, error) {
	b, err := randomBytesMod(length, 10)
	if err != nil {
		return "", err
	}
	return parseDigitsToString(b), nil
}

// randomBytesMod returns a byte slice of the given length, where each byte is
// a random number modulo mod.
func randomBytesMod(length int, mod byte) (b []byte, err error) {
	if length == 0 {
		return nil, nil
	}
	maxrb := 255 - byte(256%int(mod))
	b = make([]byte, length)
	i := 0
	for {
		r, err := randomBytes(length + (length / 4))
		if err != nil {
			return nil, err
		}
		for _, c := range r {
			if c > maxrb {
				// Skip this number to avoid modulo bias.
				continue
			}
			b[i] = c % mod
			i++
			if i == length {
				return b, nil
			}
		}
	}
}

// randomBytes returns a byte slice of the given length read from CSPRNG.
func randomBytes(length int) (b []byte, err error) {
	b = make([]byte, length)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		return nil, err
	}
	return
}

// randText creates random text of given size.
func randText(size int, sourceChars string) string {
	if sourceChars == "" || size == 0 {
		return ""
	}

	if size >= len(sourceChars) {
		sourceChars = strings.Repeat(sourceChars, size)
	}

	sourceRunes := []rune(sourceChars)
	sourceLength := len(sourceRunes)

	text := make([]rune, size)
	for i := range text {
		text[i] = sourceRunes[mrand.Intn(sourceLength)]
	}
	return string(text)
}
