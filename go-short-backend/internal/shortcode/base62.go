package shortcode

import (
	"errors"
	"math"
	"slices"
	"strings"
)

const base62Chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz1234567890"

const base = int64(len(base62Chars))

var ErrInvalid = errors.New("invalid short code")

func Encode(n int64) string {
	if n == 0 {
		return base62Chars[:1]
	}
	var b []byte
	for ; n > 0; n /= base {
		b = append(b, base62Chars[n%base])
	}
	slices.Reverse(b)
	return string(b)
}

func Decode(s string) (int64, error) {
	if s == "" {
		return 0, ErrInvalid
	}
	var n int64
	for _, c := range s {
		i := int64(strings.IndexRune(base62Chars, c))
		if i < 0 || n > (math.MaxInt64-i)/base {
			return 0, ErrInvalid
		}
		n = n*base + i
	}
	return n, nil
}
