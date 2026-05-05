package utils

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
	"inuang/generator"
	"inuang/generator/service/gen"
	"log"
	"os"
	"strings"
	"time"
)

var GenUtil = genUtil{}

// genUtil SQL到ORM代码生成工具类
type genUtil struct{}

// InitDB 初始化数据库连接
func (gcu genUtil) InitDB() *gorm.DB {
	// 手动初始化配置
	// 我们需要复制config包的loadConfig函数中的逻辑，但不调用flag.Parse()

	// 设置默认配置
	config := struct {
		DatabaseUrl            string
		DbDefaultStringSize    uint
		DbTablePrefix          string
		DbMaxIdleConns         int
		DbMaxOpenConns         int
		DbConnMaxLifetimeHours int16
		GinMode                string
	}{
		DatabaseUrl:            "mysql://root:password@tcp(localhost:3306)/database_name",
		DbDefaultStringSize:    191,
		DbTablePrefix:          "ig_",
		DbMaxIdleConns:         10,
		DbMaxOpenConns:         100,
		DbConnMaxLifetimeHours: 24,
		GinMode:                "debug",
	}

	// 这里应该从.env文件或环境变量加载配置
	// 为了简化，我们直接使用默认配置

	// 初始化GORM
	db, err := gorm.Open(mysql.Open(config.DatabaseUrl), &gorm.Config{
		SkipDefaultTransaction: true,
		NamingStrategy: schema.NamingStrategy{
			TablePrefix:   config.DbTablePrefix,
			SingularTable: true,
		},
		DisableForeignKeyConstraintWhenMigrating: true,
		Logger: logger.New(
			log.New(os.Stdout, "\r\n", log.LstdFlags),
			logger.Config{
				SlowThreshold:             time.Second,
				LogLevel:                  logger.Info,
				IgnoreRecordNotFoundError: false,
				Colorful:                  true,
			},
		),
	})

	if err != nil {
		fmt.Println("数据库连接失败:", err)
		return nil
	}

	sqlDB, err := db.DB()
	if err != nil {
		fmt.Println("获取数据库连接池失败:", err)
		return nil
	}

	sqlDB.SetMaxIdleConns(config.DbMaxIdleConns)
	sqlDB.SetMaxOpenConns(config.DbMaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Duration(config.DbConnMaxLifetimeHours) * time.Hour)

	return db
}

// GenerateCode 生成指定表的代码
// tableNames: 表名列表，多个表名用逗号分隔
// 返回值: 成功生成的表名列表和失败的表名列表
func (gcu genUtil) GenerateCode(tableNames string) (successTables []string, failedTables map[string]error) {
	successTables = make([]string, 0)
	failedTables = make(map[string]error)

	// 解析表名列表
	tableList := strings.Split(tableNames, ",")

	// 初始化数据库连接
	db := gcu.InitDB()
	if db == nil {
		failedTables["database"] = fmt.Errorf("数据库连接初始化失败")
		return
	}

	// 创建生成服务实例
	genSrv := gen.NewGenerateService(db)

	// 创建一个空的gin上下文
	c := &gin.Context{}

	// 遍历表名列表生成代码
	for _, table := range tableList {
		table = strings.TrimSpace(table)
		if table == "" {
			continue
		}

		// 生成代码
		err := genSrv.GenCode(c, table)
		if err != nil {
			failedTables[table] = err
			continue
		}
		successTables = append(successTables, table)
	}

	return successTables, failedTables
}

// GenerateAllCode 生成所有表的代码
// 返回值: 成功生成的表名列表和失败的表名列表
func (gcu genUtil) GenerateAllCode() (successTables []string, failedTables map[string]error) {
	// 初始化数据库连接
	db := gcu.InitDB()
	if db == nil {
		failedTables["database"] = fmt.Errorf("数据库连接初始化失败")
		return
	}

	// 获取所有表名
	genUtil := generator.GenUtil
	query := genUtil.GetDbTablesQuery(db, "", "")

	var tables []struct {
		TableName string `json:"table_name"`
	}

	if err := query.Find(&tables).Error; err != nil {
		failedTables = map[string]error{"all": err}
		return nil, failedTables
	}

	// 构建表名列表
	tableNames := make([]string, 0, len(tables))
	for _, table := range tables {
		tableNames = append(tableNames, table.TableName)
	}

	// 调用生成代码方法
	return gcu.GenerateCode(strings.Join(tableNames, ","))
}
