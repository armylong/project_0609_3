package user

import (
	"errors"

	"voting-system_zzl/core/auth"
	"voting-system_zzl/core/config"
)

type Service struct {
	store *Store
	cfg   *config.Config
}

func NewService(store *Store, cfg *config.Config) *Service {
	return &Service{store: store, cfg: cfg}
}

func (svc *Service) Register(req *RegisterRequest) (*User, error) {
	existing, err := svc.store.GetByUsername(req.Username)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("用户名已存在")
	}

	user := &User{
		Username: req.Username,
		Password: auth.HashPassword(req.Password),
		Nickname: req.Nickname,
		Email:    req.Email,
		Phone:    req.Phone,
		Role:     "user",
		Status:   1,
	}
	if user.Nickname == "" {
		user.Nickname = user.Username
	}
	if err := svc.store.Create(user); err != nil {
		return nil, err
	}
	return svc.store.GetByUsername(user.Username)
}

func (svc *Service) Login(req *LoginRequest) (*LoginResponse, error) {
	user, err := svc.store.GetByUsername(req.Username)
	if err != nil {
		return nil, err
	}
	if user == nil || !auth.CheckPassword(req.Password, user.Password) {
		return nil, errors.New("用户名或密码错误")
	}
	if user.Status != 1 {
		return nil, errors.New("账号已被禁用")
	}

	token, expireAt, err := auth.GenerateToken(svc.cfg, user.ID, user.Username, user.Role)
	if err != nil {
		return nil, err
	}
	return &LoginResponse{Token: token, ExpireAt: expireAt, User: user}, nil
}

func (svc *Service) GetProfile(userID int64) (*User, error) {
	return svc.store.GetByID(userID)
}

func (svc *Service) UpdateProfile(userID int64, req *UpdateProfileRequest) (*User, error) {
	if err := svc.store.UpdateProfile(userID, req.Nickname, req.Avatar, req.Email, req.Phone); err != nil {
		return nil, err
	}
	return svc.store.GetByID(userID)
}

func (svc *Service) ChangePassword(userID int64, req *ChangePasswordRequest) error {
	user, err := svc.store.GetByID(userID)
	if err != nil {
		return err
	}
	if !auth.CheckPassword(req.OldPassword, user.Password) {
		return errors.New("原密码错误")
	}
	return svc.store.UpdatePassword(userID, auth.HashPassword(req.NewPassword))
}

func (svc *Service) List(keyword string, page, pageSize int) ([]*User, int64, error) {
	return svc.store.List(keyword, page, pageSize)
}

func (svc *Service) UpdateStatus(id int64, status int) error {
	return svc.store.UpdateStatus(id, status)
}
