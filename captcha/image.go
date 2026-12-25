package captcha

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
)

//ImageToBase64DataURI 转换为 Data URI
func ImageToBase64DataURI(img image.Image) (string, error) {
	b64, err := ImageToBase64(img)
	if err != nil {
		return "", err
	}
	return "data:image/png;base64," + b64, nil
}

//ImageToBase64 转换为 Base64
func ImageToBase64(img image.Image) (string, error) {
	buf := new(bytes.Buffer)
	if err := png.Encode(buf, img); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}
