package captcha

import (
	"github.com/disintegration/imaging"
	"testing"
)

func TestLoadBackground(t *testing.T) {
	loadBackground(nil)
	bg := randBg()
	t1 := imaging.Resize(bg, 320, 0, imaging.Lanczos)
	imaging.Save(t1, "./test.png")
}
