package password

import (
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCost = errors.New("password: invalid cost")

const MaxPasswordLength = 72 // bcrypt принимает пароли до 72 байт
var ErrPasswordTooLong = errors.New("password: too long")

// Hasher хеширует и проверяет пароли через bcrypt с фиксированным cost.
// Безопасен для конкурентного использования: поля не меняются после NewHasher.
type Hasher struct {
	cost int
}

// NewHasher создаёт Hasher с заданным cost.
// cost должен быть в диапазоне [bcrypt.MinCost, bcrypt.MaxCost]
func NewHasher(cost int) (*Hasher, error) {
	if cost < bcrypt.MinCost || cost > bcrypt.MaxCost {
		return nil, fmt.Errorf("%w: %d out of range [%d, %d]", ErrInvalidCost, cost, bcrypt.MinCost, bcrypt.MaxCost)
	}

	return &Hasher{cost: cost}, nil
}

// Hash возвращает bcrypt-хеш пароля
func (h *Hasher) Hash(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), h.cost)
	if err != nil {
		if errors.Is(err, bcrypt.ErrPasswordTooLong) {
			return "", fmt.Errorf("%w: max %d bytes", ErrPasswordTooLong, MaxPasswordLength)
		}

		return "", fmt.Errorf("password: hash: %w", err)
	}

	return string(hash), nil
}

// Verify проверяет, соответствует ли пароль хешу.
// Возвращает (true, nil), если пароль подошёл, (false, nil), если не подошёл,
// (false, err), если хеш повреждён, не является bcrypt-хешем или пароль
// длиннее MaxPasswordLength байт (ErrPasswordTooLong).
// Cost берётся из хеша, а не из Hasher - поэтому Verify работает
// с хешами, созданными с любым cost.
func (h *Hasher) Verify(password string, hash string) (bool, error) {
	if len(password) > MaxPasswordLength {
		return false, fmt.Errorf("%w: max %d bytes", ErrPasswordTooLong, MaxPasswordLength)
	}

	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))

	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return false, nil
		}

		return false, fmt.Errorf("password: verify: invalid hash: %w", err)
	}

	return true, nil
}
