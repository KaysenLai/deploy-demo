package models

type Auth struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Password string `json:"password"`
}

var auths = []Auth{}

func seedAuthLocked() {
	if len(auths) > 0 {
		return
	}
	auths = []Auth{
		{ID: 1, Username: "test", Password: "test123"},
	}
}

// CheckAuth checks if authentication information exists
func CheckAuth(username, password string) (bool, error) {
	storeMu.RLock()
	defer storeMu.RUnlock()

	for _, auth := range auths {
		if auth.Username == username && auth.Password == password {
			return true, nil
		}
	}
	return false, nil
}
