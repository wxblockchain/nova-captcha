package captcha

import (
	"bytes"
	"context"
	"image"
	"testing"

	"github.com/china-wanxiang-blockchain/nova-cache/cache"
	"github.com/china-wanxiang-blockchain/nova-captcha/captcha/constant"
	"github.com/china-wanxiang-blockchain/nova-captcha/captcha/model"
	"github.com/china-wanxiang-blockchain/nova-common/env"
	"github.com/china-wanxiang-blockchain/nova-common/logger"
	"github.com/china-wanxiang-blockchain/nova-common/tea"
	"github.com/disintegration/imaging"
)

func TestSliderPath(t *testing.T) {
	v := tea.PathJoin("name", "slider", "p")
	t.Log("path:", v)
}

func TestSlider(t *testing.T) {
	loadBackground(nil)
	log := logger.NewLogrus("debug", true, true)
	advanceCache, err := cache.New("test", "test", &cache.Config{
		Mode: cache.Local,
	}, log)
	if err != nil {
		t.Fatal(err)
		return
	}
	captcha, err := newSliderCaptcha(&SliderConfig{}, env.LOCAL, advanceCache, log)
	if err != nil {
		t.Fatal(err)
		return
	}

	res, err := captcha.GenerateCaptcha(context.Background(), model.GetSliderCaptchaReq{
		Width: 320,
		GetCaptchaReq: model.GetCaptchaReq{
			UseCase:     "test",               //业务场景
			CaptchaType: constant.SliderImage, //验证码类型
			ClientCode:  "123456",
		},
	})
	if err != nil {
		t.Fatal(err)
		return
	}
	t.Log(res)
}

func TestSlider1(t *testing.T) {
	sl, err := material.ReadFile("material/slider/slider.png")
	if err != nil {
		t.Fatal(err)
		return
	}
	slImage, _, err := image.Decode(bytes.NewBuffer(sl))
	if err != nil {
		t.Fatal(err)
		return
	}
	resize := imaging.Resize(slImage, 100, 360, imaging.Lanczos)
	uri, err := ImageToBase64DataURI(resize)
	if err != nil {
		t.Fatal(err)
		return
	}
	err = imaging.Save(resize, "./test.png")
	if err != nil {
		t.Fatal(err)
	}
	t.Log(uri)
}
