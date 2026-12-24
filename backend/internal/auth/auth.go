// Package auth handles passwords, JWT and role checks.
package auth

import (
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	RoleSuperAdmin = "super_admin"
	RoleCatalog    = "catalog"
	RoleOrderOps   = "order_ops"
	RoleWarehouse  = "warehouse"
	RoleMarketing  = "marketing"
	RoleAuditor    = "auditor"
	RoleCustomer   = "customer"
)

var AdminRoles = []string{RoleSuperAdmin, RoleCatalog, RoleOrderOps, RoleWarehouse, RoleMarketing, RoleAuditor}

func HashPassword(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	return string(b), err
}

func CheckPassword(hash, pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}

type Claims struct {
	UserID int64    `json:"uid"`
	Email  string   `json:"email"`
	Roles  []string `json:"roles"`
	jwt.RegisteredClaims
}

func IssueToken(secret string, userID int64, email string, roles []string) (string, error) {
	claims := Claims{
		UserID: userID, Email: email, Roles: roles,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   email,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

func ParseToken(secret, token string) (*Claims, error) {
	t, err := jwt.ParseWithClaims(token, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := t.Claims.(*Claims)
	if !ok || !t.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

func HasRole(roles []string, want ...string) bool {
	for _, r := range roles {
		if r == RoleSuperAdmin {
			return true // super_admin bypasses detailed permission checks
		}
		for _, w := range want {
			if r == w {
				return true
			}
		}
	}
	return false
}

func IsAdmin(roles []string) bool {
	for _, r := range roles {
		for _, a := range AdminRoles {
			if r == a {
				return true
			}
		}
	}
	return false
}

func ValidRole(r string) bool {
	switch strings.TrimSpace(r) {
	case RoleSuperAdmin, RoleCatalog, RoleOrderOps, RoleWarehouse, RoleMarketing, RoleAuditor, RoleCustomer:
		return true
	}
	return false
}
