package main

import (
	"fmt"
	"time"
)

func LogUserAction(action string, userID int) {
	fmt.Printf("[%s] Action: %s, UserID: %d\n", time.Now().Format(time.RFC3339), action, userID)
}
