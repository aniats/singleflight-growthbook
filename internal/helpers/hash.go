package helpers

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"strconv"
)

func CalculateUserHash(userID, flagName string) float64 {
	hashInput := fmt.Sprintf("%s:%s", userID, flagName)
	hash := md5.Sum([]byte(hashInput))
	hashStr := hex.EncodeToString(hash[:])

	hashInt, _ := strconv.ParseInt(hashStr[:8], 16, 64)

	return float64(hashInt) / float64(0xffffffff)
}
