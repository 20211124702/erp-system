package model

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username   string `json:"username" binding:"required,min=3,max=50"`
	Password   string `json:"password" binding:"required,min=6,max=100"`
	RealName   string `json:"realName" binding:"required"`
	Email      string `json:"email" binding:"omitempty,email"`
	Phone      string `json:"phone" binding:"omitempty"`
	EmployeeNo string `json:"employeeNo" binding:"omitempty"`
	DeptID     int64  `json:"deptId" binding:"omitempty"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// UpdateUserRequest 更新用户请求
type UpdateUserRequest struct {
	RealName   string `json:"realName" binding:"omitempty"`
	Email      string `json:"email" binding:"omitempty,email"`
	Phone      string `json:"phone" binding:"omitempty"`
	Avatar     string `json:"avatar" binding:"omitempty"`
	Gender     int8   `json:"gender" binding:"omitempty"`
	DeptID     int64  `json:"deptId" binding:"omitempty"`
	PostID     int64  `json:"postId" binding:"omitempty"`
	Status     int8   `json:"status" binding:"omitempty"`
	Remark     string `json:"remark" binding:"omitempty"`
}
