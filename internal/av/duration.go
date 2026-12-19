package av

import (
	"time"

	"github.com/asticode/go-astiav"
)

func avToDuration(val int64, timeBase astiav.Rational) time.Duration {
	if timeBase.Num() == 0 || timeBase.Den() == 0 {
		panic("time base is zero")
	}

	return time.Duration(float64(val) * (timeBase.Float64() * float64(time.Second)))
}

func avFromDuration(dur time.Duration, timeBase astiav.Rational) int64 {
	if timeBase.Num() == 0 || timeBase.Den() == 0 {
		panic("time base is zero")
	}

	return int64((float64(dur) / (timeBase.Float64() * float64(time.Second))))
}
