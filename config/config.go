package config

import (
	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"
)

// Config 应用配置结构
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Log      LogConfig      `yaml:"log"`
	Redis    RedisConfig    `yaml:"redis"`
	Upload   UploadConfig   `yaml:"upload"`
	View     ViewConfig     `yaml:"view"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Mode     string         `yaml:"mode"` // debug, release, test
	Frontend ServerEndpoint `yaml:"frontend"`
	Backend  ServerEndpoint `yaml:"backend"`
}

// ServerEndpoint 服务端点配置
type ServerEndpoint struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Host            string `yaml:"host"`
	Port            int    `yaml:"port"`
	User            string `yaml:"user"`
	Password        string `yaml:"password"`
	DBName          string `yaml:"dbname"`
	Charset         string `yaml:"charset"`
	MaxIdleConns    int    `yaml:"max_idle_conns"`
	MaxOpenConns    int    `yaml:"max_open_conns"`
	ConnMaxLifetime int    `yaml:"conn_max_lifetime"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level      string `yaml:"level"`
	Format     string `yaml:"format"`
	EnableFile bool   `yaml:"enable_file"` // 是否输出到文件，默认 false
	OutputDir  string `yaml:"output_dir"`  // 日志输出目录，为空时默认 ./runtime/logs
}

// RedisConfig Redis 配置
type RedisConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

// UploadConfig 文件上传配置
type UploadConfig struct {
	Driver           string    `yaml:"driver"`             // "local" 或 "s3"
	LimitSize        int64     `yaml:"limit_size"`         // 文件大小限制（字节）
	ChunkMaxSize     int64     `yaml:"chunk_max_size"`     // 分片最大大小（字节），默认 10MB
	ChunkExpireHours int       `yaml:"chunk_expire_hours"` // 分片过期时间（小时），默认 24 小时
	S3               *S3Config `yaml:"s3"`                 // S3 配置（当 driver 为 s3 时需要）
}

// S3Config S3 配置（支持 AWS S3、MinIO、OSS、COS 等）
type S3Config struct {
	Provider        string `yaml:"provider"`          // 可选：aws, minio, aliyun, tencent（仅用于日志标识）
	Bucket          string `yaml:"bucket"`            // S3 Bucket 名称
	Region          string `yaml:"region"`            // 区域
	AccessKeyID     string `yaml:"access_key_id"`     // Access Key ID
	SecretAccessKey string `yaml:"secret_access_key"` // Secret Access Key
	Endpoint        string `yaml:"endpoint"`          // 可选：自定义 Endpoint（用于 MinIO、私有云等）
	UsePathStyle    bool   `yaml:"use_path_style"`    // 是否使用路径风格 URL（MinIO 通常为 true）
	BaseURL         string `yaml:"base_url"`          // 公开访问的基础 URL（如 http://minio:9000/bucket）
}

// ViewConfig SSR 模板配置
type ViewConfig struct {
	TemplateDir    string `yaml:"template_dir"`    // 模板 pack 文件目录
	CacheDir       string `yaml:"cache_dir"`       // 字节码缓存目录
	Name           string `yaml:"name"`            // 当前模板名，加载 {template_dir}/{name}.pack
	RequestTimeout int    `yaml:"request_timeout"` // SSR 请求超时（秒），0 = 不限，默认 15
}

// NewUploadConfig 创建上传配置
func NewUploadConfig(cfg *Config) *UploadConfig {
	return &cfg.Upload
}

// LoadConfig 加载配置文件
func LoadConfig(path string) (*Config, error) {
	viper.SetConfigFile(path)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var config Config
	if err := viper.Unmarshal(&config, func(dc *mapstructure.DecoderConfig) {
		dc.TagName = "yaml"
	}); err != nil {
		return nil, err
	}

	return &config, nil
}
