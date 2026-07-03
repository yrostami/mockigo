package util

import (
	"crypto/rand"
	"fmt"
	"time"
)

func GenerateID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("%d-%x", time.Now().UnixMilli(), b)
}
