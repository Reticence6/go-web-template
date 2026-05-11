package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// Conf 全局变量，用来保存程序的所有配置信息
var Conf = new(AppConfig)

type AppConfig struct {
	Name             string `mapstructure:"name"`
	Mode             string `mapstructure:"mode"`
	Version          string `mapstructure:"version"`
	Port             int    `mapstructure:"port"`
	StartTime        string `mapstructure:"start_time"`
	MachineID        int64  `mapstructure:"machine_id"`
	*LogConfig       `mapstructure:"log"`
	*MySQLConfig     `mapstructure:"mysql"`
	*RedisConfig     `mapstructure:"redis"`
	*RateLimitConfig `mapstructure:"rate_limit"`
	*JWTConfig       `mapstructure:"jwt"`
}

type JWTConfig struct {
	Secret string `mapstructure:"secret"`
	Expire int    `mapstructure:"expire"` // 单位：小时
	Issuer string `mapstructure:"issuer"`
}

type RateLimitConfig struct {
	FillInterval int64 `mapstructure:"fill_interval"`
	Capacity     int64 `mapstructure:"capacity"`
}

type LogConfig struct {
	Level      string `mapstructure:"level"`
	Filename   string `mapstructure:"filename"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxAge     int    `mapstructure:"max_age"`
	MaxBackups int    `mapstructure:"max_backups"`
}

type MySQLConfig struct {
	Host         string `mapstructure:"host"`
	User         string `mapstructure:"user"`
	Password     string `mapstructure:"password"`
	DbName       string `mapstructure:"db_name"`
	Port         int    `mapstructure:"port"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Password string `mapstructure:"password"`
	Port     int    `mapstructure:"port"`
	DB       int    `mapstructure:"db"`
	PoolSize int    `mapstructure:"pool_size"`
}

func Init(filepath string) (err error) {
	// 方式1: 直接指定配置文件路径（相对路径或绝对路径）
	//viper.SetConfigFile("./conf/config.yaml")

	// 方式2: 指定配置文件名和配置文件的位置，viper自行查找可用的配置文件
	// 配置文件名不需要带后缀
	// 配置文件位置可配置多个
	// viper是根据文件名找的，不要有同名的配置文件
	//viper.SetConfigName("config") // 配置文件名称(无扩展名)
	//viper.AddConfigPath(".")
	//viper.AddConfigPath("./conf") // 还可以在工作目录中查找配置
	//// 基本上是配合远程配置中心用的，告诉viper当前的数据使用什么格式解析
	//viper.SetConfigType("yaml")   // 定配置文件类型（专用于从远程获取配置信息时指定配置文件类型）

	viper.SetConfigFile(filepath)

	// 设置读取环境变量
	viper.AutomaticEnv()
	// 设置环境变量的前缀，比如可以设置 APP_PORT 覆盖 port，可以避免环境变量冲突
	// viper.SetEnvPrefix("APP")
	// 将配置里的 `.` 和 `-` 替换为 `_`，这样你可以通过设置环境变量如 MYSQL_PORT=3306 覆盖 mysql.port
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))

	err = viper.ReadInConfig() // 查找并读取配置文件
	if err != nil {            // 处理读取配置文件的错误
		fmt.Printf("viper.ReadInConfig() failed, err: %v\n", err)
		return
	}

	// 把读取到的配置信息反序列化到Conf变量中
	if err := viper.Unmarshal(Conf); err != nil {
		fmt.Printf("viper.Unmarshal failed, err: %v\n", err)
	}

	// 监听配置文件变化（热更新存在状态不一致风险，故注释掉）
	// viper.WatchConfig()
	// viper.OnConfigChange(func(in fsnotify.Event) {
	// 	fmt.Println("配置文件修改了...")
	// 	if err := viper.Unmarshal(Conf); err != nil {
	// 		fmt.Printf("viper.Unmarshal failed, err: %v\n", err)
	// 	}
	// })
	return
}
