package captcha

import (
	"bytes"
	"embed"
	"image"
	"math/rand"
	"strings"

	"github.com/china-wanxiang-blockchain/nova-common/tea"
)

//背景文件
var bgList []image.Image

type BackgroundLoader func() (embed.FS, error)

func loadBackground(backgroundLoader BackgroundLoader) error {
	err := load(material)
	if err != nil {
		return err
	}
	if backgroundLoader == nil {
		return nil
	}
	fs, err := backgroundLoader()
	if err != nil {
		return err
	}
	return load(fs)
}

func load(fs embed.FS) error {
	files, err := fs.ReadDir(".")
	if err != nil {
		return err
	}
	p := files[0].Name()
	bgFolder := tea.PathJoin(p, "background")
	files, err = fs.ReadDir(bgFolder)
	if err != nil {
		return err
	}
	for _, bgFile := range files {
		//忽略目录，直接
		if bgFile.IsDir() {
			continue
		}
		if strings.HasSuffix(bgFile.Name(), ".png") {
			file, err := fs.ReadFile(tea.PathJoin(bgFolder, bgFile.Name()))
			if err != nil {
				return err
			}
			imgFile, _, err := image.Decode(bytes.NewBuffer(file))
			if err != nil {
				return err
			}
			bgList = append(bgList, imgFile)
		}
	}
	return nil
}

func randBg() image.Image {
	inx := rand.Intn(len(bgList))
	return bgList[inx]
}
