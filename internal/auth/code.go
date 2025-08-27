package auth

import (
	"fmt"
	"math/rand"
	"time"
)

func Generate6() string {
	rand.Seed(time.Now().UnixNano())
	return fmt.Sprintf("%06d", rand.Intn(1000000))
}