package controllers

type Login struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type Username struct {
	Username string `json:"username"`
}

type OTPAuth struct {
	Username string `json:"username"`
	Code     string `json:"otp"`
}

type Register struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email"`
}

type RoomAuth struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

type RoomName struct {
	Name string `json:"name"`
}
