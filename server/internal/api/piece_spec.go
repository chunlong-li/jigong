package api

import (
	"regexp"
	"strconv"
)

var specRe = regexp.MustCompile(`(\d+(?:\.\d+)?)\s*[*xX×]\s*(\d+(?:\.\d+)?)`)

// parsePieceSpec 解析「300*600」为 300,600（毫米）。
func parsePieceSpec(s string) (float64, float64, bool) {
	m := specRe.FindStringSubmatch(s)
	if len(m) != 3 {
		return 0, 0, false
	}
	w, err1 := strconv.ParseFloat(m[1], 64)
	h, err2 := strconv.ParseFloat(m[2], 64)
	if err1 != nil || err2 != nil || w <= 0 || h <= 0 {
		return 0, 0, false
	}
	return w, h, true
}

// piecesHalf 排满算法：整片算整片，余量 ≤0.5 片算 0.5，>0.5 片算 1 片。
func piecesHalf(v float64) float64 {
	if v <= 0 {
		return 0
	}
	full := float64(int(v + 1e-9))
	rem := v - full
	if rem <= 1e-9 {
		return full
	}
	if rem <= 0.5+1e-9 {
		return full + 0.5
	}
	return full + 1
}

// discreteUnit 整件购买的单位（按根/张/片/个计），需要向上取整。
func discreteUnit(unit string) bool {
	switch unit {
	case "根", "张", "片", "个", "只", "块", "条", "套", "副", "盒", "卷", "桶", "包", "樘", "把":
		return true
	}
	return false
}
