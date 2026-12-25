package captcha

import (
	"context"
	"errors"
	"github.com/china-wanxiang-blockchain/nova-captcha/captcha/constant"
	"github.com/golang-jwt/jwt/v5"
	"time"
)

type generateSmartTokenReq struct {
	CapType    constant.CapType `json:"cap_type"`    //验证码类型
	UseCase    string           `json:"use_case"`    //使用场景
	ClientCode string           `json:"client_code"` //客户端编码
	Target     string           `json:"target"`      //保护目标
}

type validateSmartTokenReq struct {
	CapType    constant.CapType `json:"cap_type"`
	UseCase    string           `json:"use_case"`
	ClientCode string           `json:"client_code"`
	Token      string           `json:"token"`
	Target     string           `json:"target"` //保护目标
	ClientIp   string           `json:"-"`      //客户端ip
}

type SmartCaptchaClaim struct {
	CapType    constant.CapType `json:"cap_type"`    //验证码类型
	UseCase    string           `json:"use_case"`    //使用场景
	ClientCode string           `json:"client_code"` //客户端编码
	Target     string           `json:"target"`      //保护目标
	jwt.RegisteredClaims
}

func generateSmartToken(ctx context.Context, secret string, req *generateSmartTokenReq, expiry time.Duration) (token, tokenId string, err error) {
	tokenId = generateId()
	claims := &SmartCaptchaClaim{
		CapType:    req.CapType,
		UseCase:    req.UseCase,
		ClientCode: req.ClientCode,
		Target:     req.Target,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        tokenId,
		},
	}

	jwtClaims := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, err = jwtClaims.SignedString([]byte(secret))
	if err != nil {
		return "", "", err
	}
	return
}

// 验证码token是否正确
func validateSmartToken(ctx context.Context, secret string, req *validateSmartTokenReq) (bool, *SmartCaptchaClaim, error) {
	claim := &SmartCaptchaClaim{}
	claims, err := jwt.ParseWithClaims(req.Token, claim, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenMalformed) {
			return false, nil, CheckRequestLimitErr
		}
		if errors.Is(err, jwt.ErrSignatureInvalid) {
			return false, nil, TokenSignatureInvalidErr
		}
		if errors.Is(err, jwt.ErrTokenExpired) {
			return false, nil, CodeExpiredErr
		}
		return false, nil, err
	}

	if !claims.Valid {
		Default.log.Error("invalid token")
		return false, nil, nil
	}
	if claim.ClientCode != req.ClientCode {
		Default.log.WithFields(map[string]interface{}{
			"client_code":         claim.Target,
			"request_client_code": req.Target,
		}).Error("client_code mismatch")
		return false, nil, nil
	}
	if claim.UseCase != req.UseCase {
		Default.log.WithFields(map[string]interface{}{
			"use_case":         claim.UseCase,
			"request_use_case": req.UseCase,
		}).Error("use_case mismatch")
		return false, nil, nil
	}
	if claim.Target != req.Target {
		Default.log.WithFields(map[string]interface{}{
			"target":         claim.Target,
			"request_target": req.Target,
		}).Error("target mismatch")
		return false, nil, nil
	}

	return true, claim, nil
}
