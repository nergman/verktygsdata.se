package services

import (
	"context"
	"regexp"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"verktygsdata.se/internal/hash"
	"verktygsdata.se/internal/rand"
	"verktygsdata.se/internal/sqlc"
)

type User struct {
	ID           int64
	Name         string
	Role         string
	Password     string
	PasswordHash string
	Remember     string
	RememberHash string
}

type modelError string

func (e modelError) Error() string {
	return string(e)
}

func (e modelError) Public() string {
	s := strings.Replace(string(e), "models: ", "", 1)
	split := strings.Split(s, " ")
	split[0] = cases.Title(language.Und).String(split[0])
	return strings.Join(split, " ")
}

var (
	ErrIDInvalid         modelError = "models: ID provided, not valid"
	ErrNotFound          modelError = "models: resource not found"
	ErrPasswordIncorrect modelError = "models: incorrect password provided"
	ErrPasswordTooShort  modelError = "models: password must be at least 8 characters long"
	ErrPasswordRequired  modelError = "models: password is required"
	ErrEmailRequired     modelError = "models: email address is required"
	ErrEmailInvalid      modelError = "models: email address is not valid"
	ErrEmailTaken        modelError = "models: email address is already taken"
	ErrRememberRequired  modelError = "models: remember token is required"
	ErrRememberTooShort  modelError = "models: remember token must be at least 32 bytes"
	ErrTokenInvalid      modelError = "models: token provided is not valid"
	ErrUserIDRequired    modelError = "models: userID is required"

	_ UserDB      = &userDB{}
	_ UserService = &userService{}
)

type UserDB interface {
	ByID(id int64) (*User, error)
	ByRemember(token string) (*User, error)
	ByName(name string) (*User, error)
	Create(user *User) error
	Update(user *User) error
	Delete(id int64) error
	GetAll() ([]sqlc.User, error)
}

type userDB struct {
	q *sqlc.Queries
}

type UserService interface {
	Authenticate(name, password string) (*User, error)
	UserDB
}

func NewUserService(queries *sqlc.Queries, pepper, hmacKey string) *userService {
	ug := &userDB{q: queries}
	hmac := hash.NewHMAC(hmacKey)
	uv := newUserValidator(ug, hmac, pepper)
	return &userService{
		UserDB: uv,
		pepper: pepper,
	}
}

func newUserValidator(udb *userDB, hmac hash.HMAC, pepper string) *userValidator {
	return &userValidator{
		UserDB: udb,
		hmac:   hmac,
		pepper: pepper,
	}
}

type userService struct {
	UserDB
	pepper string
}

type userValidator struct {
	UserDB
	hmac       hash.HMAC
	emailRegex *regexp.Regexp
	pepper     string
}

type userValFn func(*User) error

func runUserValFns(user *User, fns ...userValFn) error {
	for _, fn := range fns {
		if err := fn(user); err != nil {
			return err
		}
	}
	return nil
}

func (uv *userValidator) rememberMinBytes(user *User) error {
	if user.Remember == "" {
		return nil
	}
	n, err := rand.NBytes(user.Remember)
	if err != nil {
		return err
	}
	if n < 32 {
		return ErrRememberTooShort
	}
	return nil
}

func (uv *userValidator) rememberHashRequired(user *User) error {
	if user.RememberHash == "" {
		return ErrRememberRequired
	}
	return nil
}

func (uv *userValidator) passwordRequired(user *User) error {
	if user.Password == "" {
		return ErrPasswordRequired
	}
	return nil
}

func (uv *userValidator) passwordHashRequired(user *User) error {
	if user.PasswordHash == "" {
		return ErrPasswordRequired
	}
	return nil
}

func (uv *userValidator) passwordMinLength(user *User) error {
	if user.Password == "" {
		return nil
	}
	// TODO: increase minlength (8)
	if len(user.Password) < 1 {
		return ErrPasswordTooShort
	}
	return nil
}

func (uv *userValidator) bcryptPassword(user *User) error {
	if user.Password == "" {
		return nil
	}
	pwBytes := []byte(user.Password + uv.pepper)
	hashedBytes, err := bcrypt.GenerateFromPassword(pwBytes, bcrypt.DefaultCost)

	if err != nil {
		return err
	}

	user.PasswordHash = string(hashedBytes)
	user.Password = ""

	return nil
}

func (uv *userValidator) hmacRemember(user *User) error {
	if user.Remember == "" {
		return nil
	}
	user.RememberHash = uv.hmac.Hash(user.Remember)
	return nil
}

func (uv *userValidator) setRememberIfUnset(user *User) error {
	if user.Remember != "" {
		return nil
	}
	token, err := rand.RememberToken()
	if err != nil {
		return err
	}
	user.Remember = token
	return nil
}

func (uv *userValidator) idGreaterThan(n int64) userValFn {
	return userValFn(func(user *User) error {
		if user.ID <= n {
			return ErrIDInvalid
		}
		return nil
	})
}

func (uv *userValidator) Create(user *User) error {
	err := runUserValFns(user,
		uv.passwordRequired,
		uv.passwordMinLength,
		uv.bcryptPassword,
		uv.passwordHashRequired,
		uv.setRememberIfUnset,
		uv.rememberMinBytes,
		uv.hmacRemember,
		uv.rememberHashRequired)
	if err != nil {
		return err
	}

	return uv.UserDB.Create(user)
}

func (uv *userValidator) Update(user *User) error {
	err := runUserValFns(user,
		uv.passwordMinLength,
		uv.bcryptPassword,
		uv.passwordHashRequired,
		uv.rememberMinBytes,
		uv.hmacRemember,
		uv.rememberHashRequired)
	if err != nil {
		return err
	}
	return uv.UserDB.Update(user)
}

func (uv *userValidator) ByRemember(token string) (*User, error) {
	user := User{
		Remember: token,
	}
	if err := runUserValFns(&user, uv.hmacRemember); err != nil {
		return nil, err
	}

	return uv.UserDB.ByRemember(user.RememberHash)
}

func (uv *userValidator) Delete(id int64) error {
	var user User
	user.ID = id
	err := runUserValFns(&user, uv.idGreaterThan(0))
	if err != nil {
		return err
	}

	return uv.UserDB.Delete(id)
}

func (ug *userDB) GetAll() ([]sqlc.User, error) {
	return ug.q.UsersGet(context.Background())
}

func (ug *userDB) Create(user *User) error {
	return ug.q.UserCreate(context.Background(), sqlc.UserCreateParams{
		Name:         user.Name,
		Role:         user.Role,
		PasswordHash: user.PasswordHash,
		RememberHash: user.RememberHash,
	})
}

func (ug *userDB) Update(user *User) error {
	return ug.q.UserUpdate(context.Background(), sqlc.UserUpdateParams{
		ID:           user.ID,
		Name:         user.Name,
		Role:         user.Role,
		PasswordHash: user.PasswordHash,
		RememberHash: user.RememberHash,
	})
}

func (ug *userDB) Delete(id int64) error {
	return ug.q.UserDelete(context.Background(), id)
}

func (ug *userDB) ByID(id int64) (*User, error) {
	u, err := ug.q.UserByID(context.Background(), id)
	if err != nil {
		return nil, err
	}
	return &User{
		ID:           u.ID,
		Name:         u.Name,
		PasswordHash: u.PasswordHash,
		RememberHash: u.RememberHash,
	}, nil
}

func (ug *userDB) ByRemember(rememberHash string) (*User, error) {
	u, err := ug.q.UserByRemember(context.Background(), rememberHash)
	if err != nil {
		return nil, err
	}
	return &User{
		ID:           u.ID,
		Name:         u.Name,
		PasswordHash: u.PasswordHash,
		RememberHash: u.RememberHash,
	}, nil
}

func (ug *userDB) ByName(name string) (*User, error) {
	u, err := ug.q.UserByName(context.Background(), name)
	if err != nil {
		return nil, err
	}
	return &User{
		ID:           u.ID,
		Name:         u.Name,
		PasswordHash: u.PasswordHash,
		RememberHash: u.RememberHash,
	}, nil
}

func (us *userService) Authenticate(name string, password string) (*User, error) {

	foundUser, err := us.ByName(name)
	if err != nil {
		return nil, err
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(foundUser.PasswordHash),
		[]byte(password+us.pepper))

	switch err {
	case nil:
		return foundUser, nil
	case bcrypt.ErrMismatchedHashAndPassword:
		return nil, ErrPasswordIncorrect
	default:
		return nil, err
	}
}
