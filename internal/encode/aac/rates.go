package aac

var rateIndex = map[int]int{96000: 0, 88200: 1, 64000: 2, 48000: 3, 44100: 4, 32000: 5, 24000: 6, 22050: 7, 16000: 8, 12000: 9, 11025: 10, 8000: 11}

func SupportsRate(rate int) bool {
	_, ok := rateIndex[rate]
	return ok
}
