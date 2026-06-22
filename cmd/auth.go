package cmd

import "fmt"

type Authenticator interface {
    Authenticate(username, password string) error
}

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
