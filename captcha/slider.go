package captcha

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"github.com/china-wanxiang-blockchain/nova-cache/cache"
	"github.com/china-wanxiang-blockchain/nova-captcha/captcha/constant"
	"github.com/china-wanxiang-blockchain/nova-captcha/captcha/model"
	"github.com/china-wanxiang-blockchain/nova-common/env"
	"github.com/china-wanxiang-blockchain/nova-common/errcode"
	"github.com/china-wanxiang-blockchain/nova-common/logger"
	"github.com/china-wanxiang-blockchain/nova-common/tea"
	"github.com/disintegration/imaging"
	"image"
	"math/rand"
)

type sliderCaptcha struct {
	config *SliderConfig
	cache  cache.AdvanceCache
	log    logger.Logger
	env    env.Env       //环境
	slider image.Image   //滑块背景
	suites []sliderSuite //滑块组
}

type sliderSuite struct {
	active   image.Image
	inactive image.Image
}

type sliderCacheValue struct {
	ClientCode string `json:"client_code"` //客户端编码
	CaptchaNo  string `json:"captcha_no"`  //验证码编号
	X          int    `json:"x"`           //坐标
	UseCase    string `json:"use_case"`    //使用场景
	Target     string `json:"target"`      //保护目标
}

func newSliderCaptcha(config *SliderConfig, env env.Env, novaCache cache.AdvanceCache, logger logger.Logger) (smartCaptcha, error) {
	suites, err := loadSliderMask(config.SliderLoader)
	if err != nil {
		logger.WithError(err).Error("load slider mask failed")
		return nil, err
	}

	s, err := loadSlider()
	if err != nil {
		logger.WithError(err).Error("load slider failed")
		return nil, err
	}

	securityDefault(&config.SecureConfig)

	config.Offset = max(config.Offset, 20)

	return &sliderCaptcha{
		config: config,
		cache:  novaCache,
		log:    logger,
		env:    env,
		suites: suites,
		slider: s,
	}, nil
}

func loadSlider() (image.Image, error) {
	file, err := material.ReadFile("material/slider/slider.png")
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(bytes.NewReader(file))
	return img, err
}

func loadSliderMask(loader func() (embed.FS, error)) ([]sliderSuite, error) {
	suites, err := loadSliderMaskFormFs(material)
	if err != nil {
		return nil, err
	}
	if loader == nil {
		return suites, nil
	}
	fs, err := loader()
	if err != nil {
		return nil, err
	}
	suites1, err := loadSliderMaskFormFs(fs)
	if err != nil {
		return nil, err
	}

	if len(suites1) == 0 {
		return suites, nil
	}
	return append(suites, suites1...), nil
}

//加载滑块图
func loadSliderMaskFormFs(fs embed.FS) ([]sliderSuite, error) {
	files, err := fs.ReadDir(".")
	if err != nil {
		return nil, err
	}

	//p := filepath.Join(files[0].Name(), "slider")
	p := tea.PathJoin(files[0].Name(), "slider")
	files, err = fs.ReadDir(p)
	if err != nil {
		return nil, err
	}
	var suites []sliderSuite
	for _, file := range files {
		if file.IsDir() {
			a, err := fs.ReadFile(tea.PathJoin(p, file.Name(), "active.png"))
			if err != nil {
				return nil, err
			}
			i, err := fs.ReadFile(tea.PathJoin(p, file.Name(), "inactive.png"))
			if err != nil {
				return nil, err
			}
			aImg, _, err := image.Decode(bytes.NewReader(a))
			if err != nil {
				return nil, err
			}
			iImg, _, err := image.Decode(bytes.NewReader(i))
			if err != nil {
				return nil, err
			}
			suites = append(suites, sliderSuite{
				active:   aImg,
				inactive: iImg,
			})
		}
	}
	return suites, nil
}

// GenerateCaptcha 生成验证码
// 参数
//   ctx - 上下文
//   req - request
// 返回
//   any - 验证码信息
//   error - 生成失败时返回
func (s *sliderCaptcha) GenerateCaptcha(ctx context.Context, req any) (any, *errcode.BizErr) {
	if captchaReq, ok := req.(*model.GetSliderCaptchaReq); !ok {
		s.log.Error("invalid request")
		return nil, errcode.New(errcode.InvalidRequestErr)
	} else {
		capType := captchaReq.CaptchaType
		captchaNo := generateId()
		//请求的宽度
		width := int32(captchaReq.Width)
		bg, sl, x, y, err := s.generateImage(ctx, int(width))
		if err != nil {
			s.log.WithError(err).Error("generate image failed")
			return nil, errcode.NewInternalError(err)
		}
		w := bg.Bounds().Dx()
		h := bg.Bounds().Dy()
		//背景图转
		bgBase, err := ImageToBase64DataURI(bg)
		if err != nil {
			s.log.WithError(err).Error("generate image failed")
			return nil, errcode.NewInternalError(err)
		}
		//滑块图转
		slBase, err := ImageToBase64DataURI(sl)
		if err != nil {
			s.log.WithError(err).Error("generate image failed")
			return nil, errcode.NewInternalError(err)
		}

		//缓存信息
		err = s.cache.Set(ctx, fmt.Sprintf(constant.CodeKey, capType, captchaNo), &sliderCacheValue{
			ClientCode: captchaReq.ClientCode, //客户端编码
			CaptchaNo:  captchaNo,             //验证码编号
			X:          x,                     //坐标
			UseCase:    captchaReq.UseCase,    //使用场景
			Target:     captchaReq.Target,     //保护目标
		}, s.config.SecureConfig.Expiry)

		if err != nil {
			s.log.WithError(err).Error("cache slider")
			return nil, errcode.NewInternalError(err)
		}

		res := &model.SliderImageCaptchaResp{
			CaptchaType:           captchaReq.CaptchaType,  // 验证码类型 slide-image,char-image,click-char,notice-phone,notice-email
			CaptchaNo:             captchaNo,               // 验证码编号
			UseCase:               captchaReq.UseCase,      // 业务类型 login, reset-password
			BackgroundImage:       bgBase,                  // 验证码背景图
			SlideImage:            slBase,                  // 滑块图
			BackgroundImageWidth:  int32(w),                // 背景图宽度
			BackgroundImageHeight: int32(h),                // 背景图高度
			SlideImageWidth:       int32(sl.Bounds().Dx()), // 滑块宽度
			Target:                captchaReq.Target,       //保护目标
		}
		if env.IsDebugEnv(s.env) {
			res.X = int32(x)
			res.Y = int32(y)
		}
		return res, nil
	}
}

func (s *sliderCaptcha) generateImage(ctx context.Context, w int) (bgImg, sliderImg image.Image, x, y int, error error) {
	bg := randBg()
	suite := s.randSuite(ctx)

	width := w
	if width == 0 {
		width = bg.Bounds().Dx()
	}
	//先得到背景图
	dst := imaging.Resize(bg, width, 0, imaging.Lanczos)
	//背景图高度
	bh := dst.Bounds().Dy()
	//背景图宽度
	bw := dst.Bounds().Dx()
	//调整滑块底图
	sbg := imaging.Resize(s.slider, 0, bh, imaging.Lanczos)

	//滑块底图宽度
	sw := sbg.Bounds().Dx()
	//sh := sbg.Bounds().Dy()

	//滑块激活图
	a := imaging.Resize(suite.active, sw, 0, imaging.Lanczos)
	//滑块非激活图
	ia := imaging.Resize(suite.inactive, sw, 0, imaging.Lanczos)
	ah := a.Bounds().Dy()
	aw := a.Bounds().Dx()

	x = rand.Intn(bw-aw-10-int(s.config.Offset)) + int(s.config.Offset)
	y = rand.Intn(bh-ah-10-20) + 10

	//底图
	bgImg = imaging.Overlay(dst, ia, image.Point{X: x, Y: y}, 0.8)
	sliderImg = imaging.Overlay(sbg, a, image.Point{X: 0, Y: y}, 1)

	return
}

// Validate 验证验证码
// 参数
//   ctx - 上下文
//   req - request
// 返回
//   pass:bool - 验证码是否通过验证
//   target:string - 用于绑定token
//   error:error -  验证失败时返回
func (s *sliderCaptcha) Validate(ctx context.Context, req any) (pass bool, target string, err error) {
	if captchaReq, ok := req.(*model.ValidateSliderImageCaptchaReq); !ok {
		return false, "", InvalidValidateCaptchaErr
	} else {
		var cacheValue sliderCacheValue
		if captchaReq.X == 0 {
			return false, "", InvalidValidateCaptchaErr
		}
		err = s.cache.Get(ctx, fmt.Sprintf(constant.CodeKey, captchaReq.CaptchaType, captchaReq.CaptchaNo), &cacheValue)
		if err != nil {
			s.log.WithError(err).Error("get cache error")
			return false, "", err
		}

		//判断客户端编码
		if cacheValue.ClientCode != captchaReq.ClientCode {
			s.log.Error("mismatch client code:", cacheValue.ClientCode, captchaReq.ClientCode)
			return false, "", InvalidValidateCaptchaErr
		}

		//误差
		tl := s.config.Tolerance
		v := int32(cacheValue.X) - int32(captchaReq.X)
		if Abs(v) > tl {
			s.log.WithField("tolerance", tl).
				WithField("x", captchaReq.X).
				WithField("diff", v).Info("validate slider failed")
			return false, "", InvalidValidateCaptchaErr
		}

		//返回用于生成token
		return true, cacheValue.Target, nil
	}
}

//GetSecurityConfig 过期时间
// 参数
//   ctx - 上下文
// 返回
//   SecureConfig 安全配置
func (s *sliderCaptcha) GetSecurityConfig(ctx context.Context) SecureConfig {
	return s.config.SecureConfig
}

func (s *sliderCaptcha) randSuite(ctx context.Context) *sliderSuite {
	inx := rand.Intn(len(s.suites))
	return &s.suites[inx]
}
