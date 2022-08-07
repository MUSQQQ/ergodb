package user

// The plan is to have a main config file in mainDB folder
// if it doesnt exist then app should create their own one
// and fill it with some basic data + standard verification login/password
// for the root user

type User struct {
	PermissionLevel int
}
