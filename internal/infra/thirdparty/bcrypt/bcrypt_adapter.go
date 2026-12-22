package bcrypt

import "golang.org/x/crypto/bcrypt"

type BcryptAdapter struct{}

func (ba *BcryptAdapter) GenerateFromPassword(password []byte, cost int) ([]byte, error) {
	return bcrypt.GenerateFromPassword(password, cost)
}

func (ba *BcryptAdapter) CompareHashAndPassword(hashedPassword, password []byte) error {
	return bcrypt.CompareHashAndPassword(hashedPassword, password)
}
