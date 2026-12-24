package auth

var auth = make(map[string]bool)

func IsAuth(id string) bool {
	_, isAuth := auth[id]
	// db... if false == isAuth, then fetch

	return isAuth
}

func SetAuth(id string) {
	// db...

	auth[id] = true
}

func DeleteAuth(id string) {
	// db...

	delete(auth, id)
}
