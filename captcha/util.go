package captcha

import "time"

func Abs(x int32) int32 {
	if x < 0 {
		return -x
	}
	return x
}

func zeroDefaultInt(s, d int) int {
	if s == 0 {
		return d
	}
	return s
}

func zeroDefault(s, d time.Duration) time.Duration {
	if s == 0 {
		return d
	}
	return s
}
