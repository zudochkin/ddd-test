package membership

import "errors"

var (
	ErrMemberAlreadyExists = errors.New("member already exists for this customer")
)
