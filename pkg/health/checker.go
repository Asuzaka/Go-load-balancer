package health

import (
	"net/http"
	"time"
)

func Check(serverURL string) bool {
	client := http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(serverURL)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

