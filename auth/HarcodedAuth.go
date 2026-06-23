package auth

import "fmt"

type HardCodedAuth struct {}

func (ha HardCodedAuth) Authenticate(username, password string)error{
	if username == "" {
		return fmt.Errorf("Have to have a username")
	}
	if password != "123" {
		return fmt.Errorf("Invalid password %v try 123",password)
	}
	return nil
}