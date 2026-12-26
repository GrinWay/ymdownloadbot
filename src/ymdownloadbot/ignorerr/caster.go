package ignorerr

import "strconv"

func ToInt(i string) int {
	out, _ := strconv.Atoi(i)
	return out
}
