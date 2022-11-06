package src

import "errors"

//this file contains methods for authentication that are being used when calling individual session methods

func (s *Session) CheckPermissionLevel(
	level int,
	data CommandData,
	sessionFunc func(s *Session, data CommandData) (string, error),
) (string, error) {
	if s.User.PermissionLevel < level {
		return "", errors.New("you do not have permissions to perform that operation")
	}
	return sessionFunc(s, data)
}
