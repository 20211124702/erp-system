package main

import (
	"erp-backend/internal/model"
	"erp-backend/pkg/config"
	"erp-backend/pkg/logger"
	"fmt"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	config.Init()
	logger.Init()

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
		config.GetString("database.host"),
		config.GetString("database.user"),
		config.GetString("database.password"),
		config.GetString("database.dbname"),
		config.GetString("database.port"),
		config.GetString("database.sslmode"),
		config.GetString("database.timezone"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Fatal("Failed to connect database: " + err.Error())
	}

	// 删除旧索引（如果存在）
	db.Exec("DROP INDEX IF EXISTS idx_sys_user_phone")

	// 自动迁移表结构
	db.AutoMigrate(
		&model.Department{},
		&model.User{},
		&model.Role{},
		&model.Menu{},
	)

	// 创建默认部门
	var deptCount int64
	db.Model(&model.Department{}).Where("dept_code = ?", "ROOT").Count(&deptCount)
	var rootDeptID int64 = 1
	if deptCount == 0 {
		rootDept := &model.Department{
			DeptName: "总公司",
			DeptCode: "ROOT",
			DeptType: 1,
			Status:   1,
		}
		if err := db.Create(rootDept).Error; err != nil {
			logger.Error("Failed to create root department: " + err.Error())
		} else {
			rootDeptID = rootDept.ID
			logger.Info("Root department created successfully")
		}
	} else {
		var rootDept model.Department
		db.Where("dept_code = ?", "ROOT").First(&rootDept)
		rootDeptID = rootDept.ID
	}

	// 创建默认管理员用户
	var count int64
	db.Model(&model.User{}).Where("username = ?", "admin").Count(&count)
	if count == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		admin := &model.User{
			Username:   "admin",
			Password:   string(hashedPassword),
			RealName:   "系统管理员",
			Email:      "admin@erp.com",
			EmployeeNo: "EMP001",
			DeptID:     rootDeptID,
			Status:     1,
		}
		if err := db.Create(admin).Error; err != nil {
			logger.Error("Failed to create admin user: " + err.Error())
		} else {
			logger.Info("Admin user created successfully")
		}
	}

	// 创建测试用户
	db.Model(&model.User{}).Where("username = ?", "test").Count(&count)
	if count == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("test123"), bcrypt.DefaultCost)
		testUser := &model.User{
			Username:   "test",
			Password:   string(hashedPassword),
			RealName:   "测试用户",
			Email:      "test@erp.com",
			EmployeeNo: "EMP002",
			DeptID:     rootDeptID,
			Status:     1,
		}
		if err := db.Create(testUser).Error; err != nil {
			logger.Error("Failed to create test user: " + err.Error())
		} else {
			logger.Info("Test user created successfully")
		}
	}

	logger.Info("Data initialization completed")
}
