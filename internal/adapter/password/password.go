package password

import (
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
)

const absentPassword = "password of a user that does not exist"

type Hasher struct {
	cost   int
	absent []byte
}

func New(cost int) *Hasher {
	if cost < bcrypt.MinCost || cost > bcrypt.MaxCost {
		cost = bcrypt.DefaultCost
	}

	absent, err := bcrypt.GenerateFromPassword([]byte(absentPassword), cost)
	if err != nil {
		panic(fmt.Sprintf("hash the absent user password: %v", err))
	}

	return &Hasher{cost: cost, absent: absent}
}

func (h *Hasher) Hash(plain string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(plain), h.cost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}

	return string(hashed), nil
}

func (h *Hasher) Compare(hash, plain string) error {
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return domain.ErrInvalidCredentials
		}

		return fmt.Errorf("compare password: %w", err)
	}

	return nil
}

func (h *Hasher) CompareAbsent(plain string) {
	_ = bcrypt.CompareHashAndPassword(h.absent, []byte(plain))
}
