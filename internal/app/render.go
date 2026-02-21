package app

import "fmt"

const PrefixCols = 19

func RenderVelCell(vel float64) string {
	if vel >= 0.95 {
		return " X "
	}
	if vel <= 0 {
		return " . "
	}
	b := int(vel*10 + 0.00001)
	if b < 1 {
		b = 1
	}
	if b > 9 {
		b = 9
	}
	return fmt.Sprintf(" %d ", b)
}
