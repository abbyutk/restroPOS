package config

const (
	JWTSecret         = "myJWTSecret"
	CustomerJWTSecret = "myCustomerJWTSecret"
	UploadImagePath   = "./uploads/"
	Restaurant        = "restaurant"
	Session           = "session"
	AuthModule        = "auth-module"
)

var AnonymounsNamePool = [5]string{"panda", "unicorn", "hippo", "sorccer", "wizard"}
