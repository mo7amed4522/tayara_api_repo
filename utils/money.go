package utils

import (
	"strconv"
)

const (
	BasisPointsPerPercent = 10000
)

func MoneyPercentOf(amount int64, basisPoints int64) int64 {
	if basisPoints <= 0 {
		return 0
	}
	return (amount*basisPoints + BasisPointsPerPercent/2) / BasisPointsPerPercent
}

func AgentShare(gross, stripFee, commission int64) int64 {
	return gross - stripFee - commission
}

func MoneyToDecimal(minor int64) string {
	neg := minor < 0
	if neg {
		minor = -minor
	}
	whole := minor / 100
	frac := minor % 100
	s := strconv.FormatInt(whole, 10)
	if frac < 10 {
		s += ".0"
	} else {
		s += "."
	}
	s += strconv.FormatInt(frac, 10)
	if neg {
		s = "-" + s
	}
	return s
}
