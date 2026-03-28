package service

import (
	"errors"
	"time"

	"erp-backend/internal/model"
	"erp-backend/internal/repository"
	"erp-backend/pkg/config"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	Register(req *model.RegisterRequest) (*model.User, error)
	Login(username, password string) (string, *model.User, error)
	GetUserByID(id int64) (*model.User, error)
	GetUserList(page, size int) ([]model.User, int64, error)
	UpdateUser(id int64, req *model.UpdateUserRequest) (*model.User, error)
	DeleteUser(id int64) error
}

type userService struct {
	userRepo repository.UserRepository
	jwtSecret []byte
}

func NewUserService(userRepo repository.UserRepository) UserService {
	jwtSecret := config.GetString("jwt.secret")
	if jwtSecret == "" {
		jwtSecret = "your-secret-key"
	}
	return &userService{
		userRepo:  userRepo,
		jwtSecret: []byte(jwtSecret),
	}
}

func (s *userService) Register(req *model.RegisterRequest) (*model.User, error) {
	// 检查用户名是否已存在
	if _, err := s.userRepo.FindByUsername(req.Username); err == nil {
		return nil, errors.New("用户名已存在")
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// 如果没有提供部门ID，使用默认部门（ID为1）
	deptID := req.DeptID
	if deptID == 0 {
		deptID = 1
	}

	user := &model.User{
		Username:   req.Username,
		Password:   string(hashedPassword),
		RealName:   req.RealName,
		Email:      req.Email,
		Phone:      req.Phone,
		EmployeeNo: req.EmployeeNo,
		DeptID:     deptID,
		Status:     1,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *userService) Login(username, password string) (string, *model.User, error) {
	user, err := s.userRepo.FindByUsername(username)
	if err != nil {
		return "", nil, errors.New("用户不存在")
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", nil, errors.New("密码错误")
	}

	// 生成JWT token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"userID":   user.ID,
		"username": user.Username,
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", nil, err
	}

	return tokenString, user, nil
}

func (s *userService) GetUserByID(id int64) (*model.User, error) {
	return s.userRepo.FindByID(id)
}

func (s *userService) GetUserList(page, size int) ([]model.User, int64, error) {
	return s.userRepo.FindList(page, size)
}

func (s *userService) UpdateUser(id int64, req *model.UpdateUserRequest) (*model.User, error) {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.RealName != "" {
		user.RealName = req.RealName
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}
	if req.DeptID != 0 {
		user.DeptID = req.DeptID
	}
	if req.PostID != 0 {
		user.PostID = req.PostID
	}
	if req.Status != 0 {
		user.Status = req.Status
	}
	if req.Remark != "" {
		user.Remark = req.Remark
	}

	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *userService) DeleteUser(id int64) error {
	return s.userRepo.Delete(id)
}
