package crypto

import (
	"fmt"
	"strconv"
)

func formatFloat(v float64) string {
	return fmt.Sprintf("%.2f", v)
}

func parseFloat(s string) (float64, error) {
	return strconv.ParseFloat(s, 64)
}
