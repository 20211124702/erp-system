package model

import (
	"time"
)

// User 用户模型
type User struct {
	ID             int64     `gorm:"primaryKey;column:id" json:"id"`
	Username       string    `gorm:"column:username;size:50;not null;uniqueIndex" json:"username"`
	Password       string    `gorm:"column:password;size:100;not null" json:"-"`
	RealName       string    `gorm:"column:real_name;size:50;not null" json:"realName"`
	EmployeeNo     string    `gorm:"column:employee_no;size:20;uniqueIndex" json:"employeeNo"`
	Email          string    `gorm:"column:email;size:100;uniqueIndex" json:"email"`
	Phone          string    `gorm:"column:phone;size:20" json:"phone"`
	Avatar         string    `gorm:"column:avatar;size:200" json:"avatar"`
	Gender         int8      `gorm:"column:gender;default:0" json:"gender"`
	DeptID         int64     `gorm:"column:dept_id" json:"deptId"`
	PostID         int64     `gorm:"column:post_id" json:"postId"`
	UserType       int8      `gorm:"column:user_type;default:1" json:"userType"`
	Status         int8      `gorm:"column:status;default:1" json:"status"`
	LoginIP        string    `gorm:"column:login_ip;size:50" json:"loginIp"`
	LoginTime      time.Time `gorm:"column:login_time" json:"loginTime"`
	PwdUpdateTime  time.Time `gorm:"column:pwd_update_time" json:"pwdUpdateTime"`
	PwdErrorCount  int8      `gorm:"column:pwd_error_count;default:0" json:"pwdErrorCount"`
	PwdErrorTime   time.Time `gorm:"column:pwd_error_time" json:"pwdErrorTime"`
	Remark         string    `gorm:"column:remark;size:500" json:"remark"`
	CreateBy       int64     `gorm:"column:create_by" json:"createBy"`
	CreateTime     time.Time `gorm:"column:create_time;autoCreateTime" json:"createTime"`
	UpdateBy       int64     `gorm:"column:update_by" json:"updateBy"`
	UpdateTime     time.Time `gorm:"column:update_time;autoUpdateTime" json:"updateTime"`
	Deleted        int8      `gorm:"column:deleted;default:0" json:"deleted"`
	TenantID       int64     `gorm:"column:tenant_id;default:0" json:"tenantId"`

	// 关联
	Dept   *Department `gorm:"foreignKey:DeptID" json:"dept,omitempty"`
	Roles  []Role      `gorm:"many2many:sys_user_role;" json:"roles,omitempty"`
}

func (User) TableName() string {
	return "sys_user"
}

// Department 部门模型
type Department struct {
	ID          int64     `gorm:"primaryKey;column:id" json:"id"`
	ParentID    int64     `gorm:"column:parent_id;default:0" json:"parentId"`
	DeptName    string    `gorm:"column:dept_name;size:50;not null" json:"deptName"`
	DeptCode    string    `gorm:"column:dept_code;size:30;not null;uniqueIndex:uk_dept_code_tenant" json:"deptCode"`
	DeptType    int8      `gorm:"column:dept_type;default:1" json:"deptType"`
	LeaderID    int64     `gorm:"column:leader_id" json:"leaderId"`
	Phone       string    `gorm:"column:phone;size:20" json:"phone"`
	Email       string    `gorm:"column:email;size:100" json:"email"`
	SortOrder   int       `gorm:"column:sort_order;default:0" json:"sortOrder"`
	Status      int8      `gorm:"column:status;default:1" json:"status"`
	Ancestors   string    `gorm:"column:ancestors;size:500" json:"ancestors"`
	Remark      string    `gorm:"column:remark;size:500" json:"remark"`
	CreateBy    int64     `gorm:"column:create_by" json:"createBy"`
	CreateTime  time.Time `gorm:"column:create_time;autoCreateTime" json:"createTime"`
	UpdateBy    int64     `gorm:"column:update_by" json:"updateBy"`
	UpdateTime  time.Time `gorm:"column:update_time;autoUpdateTime" json:"updateTime"`
	Deleted     int8      `gorm:"column:deleted;default:0" json:"deleted"`
	TenantID    int64     `gorm:"column:tenant_id;default:0;uniqueIndex:uk_dept_code_tenant" json:"tenantId"`
}

func (Department) TableName() string {
	return "sys_department"
}

// Role 角色模型
type Role struct {
	ID          int64     `gorm:"primaryKey;column:id" json:"id"`
	RoleName    string    `gorm:"column:role_name;size:50;not null" json:"roleName"`
	RoleCode    string    `gorm:"column:role_code;size:50;not null;uniqueIndex:uk_role_code_tenant" json:"roleCode"`
	RoleType    int8      `gorm:"column:role_type;default:1" json:"roleType"`
	DataScope   int8      `gorm:"column:data_scope;default:1" json:"dataScope"`
	SortOrder   int       `gorm:"column:sort_order;default:0" json:"sortOrder"`
	Status      int8      `gorm:"column:status;default:1" json:"status"`
	Remark      string    `gorm:"column:remark;size:500" json:"remark"`
	CreateBy    int64     `gorm:"column:create_by" json:"createBy"`
	CreateTime  time.Time `gorm:"column:create_time;autoCreateTime" json:"createTime"`
	UpdateBy    int64     `gorm:"column:update_by" json:"updateBy"`
	UpdateTime  time.Time `gorm:"column:update_time;autoUpdateTime" json:"updateTime"`
	Deleted     int8      `gorm:"column:deleted;default:0" json:"deleted"`
	TenantID    int64     `gorm:"column:tenant_id;default:0;uniqueIndex:uk_role_code_tenant" json:"tenantId"`

	Menus []Menu `gorm:"many2many:sys_role_menu;" json:"menus,omitempty"`
}

func (Role) TableName() string {
	return "sys_role"
}

// Menu 菜单模型
type Menu struct {
	ID         int64     `gorm:"primaryKey;column:id" json:"id"`
	ParentID   int64     `gorm:"column:parent_id;default:0" json:"parentId"`
	MenuName   string    `gorm:"column:menu_name;size:50;not null" json:"menuName"`
	MenuCode   string    `gorm:"column:menu_code;size:50;not null;uniqueIndex" json:"menuCode"`
	MenuType   int8      `gorm:"column:menu_type;not null" json:"menuType"`
	Icon       string    `gorm:"column:icon;size:100" json:"icon"`
	Path       string    `gorm:"column:path;size:200" json:"path"`
	Component  string    `gorm:"column:component;size:200" json:"component"`
	Permission string    `gorm:"column:permission;size:100" json:"permission"`
	SortOrder  int       `gorm:"column:sort_order;default:0" json:"sortOrder"`
	IsVisible  int8      `gorm:"column:is_visible;default:1" json:"isVisible"`
	IsCache    int8      `gorm:"column:is_cache;default:0" json:"isCache"`
	IsFrame    int8      `gorm:"column:is_frame;default:0" json:"isFrame"`
	Status     int8      `gorm:"column:status;default:1" json:"status"`
	Remark     string    `gorm:"column:remark;size:500" json:"remark"`
	CreateBy   int64     `gorm:"column:create_by" json:"createBy"`
	CreateTime time.Time `gorm:"column:create_time;autoCreateTime" json:"createTime"`
	UpdateBy   int64     `gorm:"column:update_by" json:"updateBy"`
	UpdateTime time.Time `gorm:"column:update_time;autoUpdateTime" json:"updateTime"`
	Deleted    int8      `gorm:"column:deleted;default:0" json:"deleted"`
}

func (Menu) TableName() string {
	return "sys_menu"
}
