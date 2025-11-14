package utility

import (
	"crypto/rand"
	"encoding/hex"
)

func AddSession(sessions map[string]string, username string) (map[string]string, string, error) {
	if sessions == nil {
		sessions = make(map[string]string)
	}

	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return sessions, "", err
	}
	sessionID := hex.EncodeToString(b)

	sessions[sessionID] = username

	return sessions, sessionID, nil
}
