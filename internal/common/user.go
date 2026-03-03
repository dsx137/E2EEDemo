package common

type UserId struct {
	Id       string `json:"id"`
	DeviceId string `json:"device_id"`
}

type User struct {
	UserId   UserId `json:"user_id"`
	Username string `json:"username"`
}
