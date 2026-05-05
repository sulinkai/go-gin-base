package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"

	// 导入主项目的配置包
	"inuang/config"
	// 只导入必要的模型和服务包
	genModel "inuang/apps/api/models/gen"
	serviceGen "inuang/generator/service/gen"
)

// 定义命令行参数
var (
	tables  string
	all     bool
	dbDSN   string
	prefix  string
	envFile string
)

func init() {
	// 定义命令行参数
	flag.StringVar(&tables, "tables", "ig_user_admin_perm", "表名列表，多个表名用逗号分隔")
	flag.BoolVar(&all, "all", false, "生成所有表的代码")
	flag.StringVar(&dbDSN, "dsn", "", "数据库连接字符串 (mysql://user:password@tcp(localhost:3306)/database)")
	flag.StringVar(&prefix, "prefix", "", "表名前缀")
	flag.StringVar(&envFile, "env", ".env", "环境变量文件路径")
}

func initDocs() {
	cmd := exec.Command("swag", "init")
	cmd.Dir = "."
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("swag init执行失败: %v, 输出: %s", err, output)
		return
	}
	log.Printf("swag init执行成功: %s", output)
}

func main() {
	// 解析命令行参数
	flag.Parse()

	// 验证参数
	if !all && tables == "" {
		fmt.Println("请提供表名列表或使用 -all 参数生成所有表的代码")
		fmt.Println("示例1: go run tools/sql_to_orm/main.go -tables=ig_system_auth_dept -dsn=\"mysql://root:password@tcp(localhost:3306)/database\"")
		fmt.Println("示例2: go run tools/sql_to_orm/main.go -all -dsn=\"mysql://root:password@tcp(localhost:3306)/database\"")
		flag.PrintDefaults()
		return
	}

	// 加载配置
	config := loadConfig()

	// 初始化数据库连接
	db := initDB(config)
	if db == nil {
		fmt.Println("数据库连接初始化失败")
		return
	}

	// 创建生成服务实例
	genSrv := serviceGen.NewGenerateService(db)

	// 创建一个空的gin上下文
	c := &gin.Context{}

	// 确定要生成代码的表名列表
	var tableList []string
	var err error

	if all {
		// 获取所有表名
		tableList, err = getAllTables(db, prefix)
		if err != nil {
			fmt.Printf("获取表名列表失败: %v\n", err)
			return
		}
		fmt.Printf("开始生成所有表的代码，共 %d 个表...\n", len(tableList))
	} else {
		// 解析指定的表名列表
		tableList = strings.Split(tables, ",")
		fmt.Printf("开始生成指定表的代码，共 %d 个表...\n", len(tableList))
	}

	// 生成代码
	successTables := make([]string, 0)
	failedTables := make(map[string]error)

	for _, table := range tableList {
		table = strings.TrimSpace(table)
		if table == "" {
			continue
		}

		//查询表是否存在，不存在就插入，存在就同步
		fmt.Printf("正在检查数据表 %s...\n", table)

		var genTable genModel.GenTable
		err := db.Where("table_name = ?", table).First(&genTable).Error

		if err != nil {
			if err == gorm.ErrRecordNotFound {
				// 表不存在，调用importTable导入表
				fmt.Printf("数据表 %s 不存在，正在导入...\n", table)
				err = genSrv.ImportTable(c, []string{table})
				if err != nil {
					failedTables[table] = err
					fmt.Printf("导入表 %s 失败: %v\n", table, err)
					continue
				}
				fmt.Printf("导入表 %s 成功\n", table)
			} else {
				failedTables[table] = err
				fmt.Printf("检查表 %s 失败: %v\n", table, err)
				continue
			}
		} else {
			// 表存在，调用syncTable同步表结构
			fmt.Printf("数据表 %s 已存在，正在同步表结构...\n", table)
			err = genSrv.SyncTable(c, genTable.ID)
			if err != nil {
				failedTables[table] = err
				fmt.Printf("同步表 %s 失败: %v\n", table, err)
				continue
			}
			fmt.Printf("同步表 %s 成功\n", table)
		}

		fmt.Printf("正在生成表 %s 的代码...\n", table)
		err = genSrv.GenCodeCurd(c, table)
		if err != nil {
			failedTables[table] = err
			fmt.Printf("生成表 %s 的代码失败: %v\n", table, err)
			continue
		}
		successTables = append(successTables, table)
		fmt.Printf("生成表 %s 的代码成功\n", table)
	}

	// 输出结果
	fmt.Println("\n=== 生成结果 ===")

	if len(successTables) > 0 {
		fmt.Println("成功生成的表:")
		for _, table := range successTables {
			fmt.Printf("  - %s\n", table)
		}
	}

	if len(failedTables) > 0 {
		fmt.Println("生成失败的表:")
		for table, err := range failedTables {
			fmt.Printf("  - %s: %v\n", table, err)
		}
	}

	initDocs()
	fmt.Printf("\n总计: 成功 %d 个表, 失败 %d 个表\n", len(successTables), len(failedTables))
	fmt.Println("所有代码生成任务完成")

}

// 配置结构体
type Config struct {
	DatabaseUrl    string
	DbTablePrefix  string
	DbMaxIdleConns int
	DbMaxOpenConns int
	DbConnLifetime time.Duration
	GinMode        string
}

// 加载配置
func loadConfig() *Config {
	// 读取主项目的配置文件config/config.go
	mainConfig := config.Config

	// 创建配置，使用主项目配置中的值
	config := &Config{
		// 注意：mainConfig.DatabaseUrl不包含mysql://前缀，而我们的Config需要这个前缀
		DatabaseUrl:    "mysql://" + mainConfig.DatabaseUrl,
		DbTablePrefix:  mainConfig.DbTablePrefix,
		DbMaxIdleConns: mainConfig.DbMaxIdleConns,
		DbMaxOpenConns: mainConfig.DbMaxOpenConns,
		// 将小时转换为时间.Duration
		DbConnLifetime: time.Duration(mainConfig.DbConnMaxLifetimeHours) * time.Hour,
		GinMode:        mainConfig.GinMode,
	}

	// 如果提供了dsn参数，则优先使用
	if dbDSN != "" {
		config.DatabaseUrl = dbDSN
	}

	// 如果提供了prefix参数，则优先使用
	if prefix != "" {
		config.DbTablePrefix = prefix
	}

	// 可以从envFile加载配置，但为了简化，这里不实现

	return config
}

// 初始化数据库连接
func initDB(config *Config) *gorm.DB {
	// 移除mysql://前缀
	dsn := strings.TrimPrefix(config.DatabaseUrl, "mysql://")

	// 设置日志级别
	logLevel := logger.Warn
	if config.GinMode == "debug" {
		logLevel = logger.Info
	}

	// 初始化GORM
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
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
				LogLevel:                  logLevel,
				IgnoreRecordNotFoundError: false,
				Colorful:                  true,
			},
		),
	})

	if err != nil {
		fmt.Printf("数据库连接失败: %v\n", err)
		return nil
	}

	// 配置连接池
	sqlDB, err := db.DB()
	if err != nil {
		fmt.Printf("获取数据库连接池失败: %v\n", err)
		return nil
	}

	sqlDB.SetMaxIdleConns(config.DbMaxIdleConns)
	sqlDB.SetMaxOpenConns(config.DbMaxOpenConns)
	sqlDB.SetConnMaxLifetime(config.DbConnLifetime)

	return db
}

// 获取数据库中所有表名
func getAllTables(db *gorm.DB, tablePrefix string) ([]string, error) {
	var tables []struct {
		TableName string `json:"table_name"`
	}

	// 构建查询条件，排除系统表和代码生成表
	query := db.Table("information_schema.tables").Where(
		`table_schema = (SELECT database()) 
			AND table_name NOT LIKE "qrtz_%" 
			AND table_name NOT LIKE "gen_%"`)

	// 如果有表前缀，只查询带前缀的表
	if tablePrefix != "" {
		query = query.Where("table_name LIKE ?", tablePrefix+"%")
	}

	// 执行查询
	if err := query.Select("table_name").Find(&tables).Error; err != nil {
		return nil, err
	}

	// 提取表名
	tableNames := make([]string, 0, len(tables))
	for _, table := range tables {
		tableNames = append(tableNames, table.TableName)
	}

	return tableNames, nil
}
