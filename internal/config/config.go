package configs

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/spf13/viper"
)

type Config struct {
	Environment string         `mapstructure:"ENVIRONMENT"`
	Server     ServerConfig   `mapstructure:"SERVER"`
	Database   DatabaseConfig `mapstructure:"DATABASE"`
	JWT        JWTConfig      `mapstructure:"JWT"`

	Storage StorageConfig `mapstucture:"STORAGE"`
	CORS    CORSConfig    `mapstructure:"CORS"`
}

type ServerConfig struct {
	Address        string   `mapstructure:"ADDRESS"`
	TrustedProxies []string `mapstructure:"TRUSTED_PROXIES"`
	ReadTimeout    int      `mapstructure:"READ_TIMEOUT"`
	WriteTimeout   int      `mapstucture:"WRITE_TIMEOUT"`
}

type DatabaseConfig struct {
	Host            string `mapstructure:"HOST"`
	Port            string `mapstructure:"PORT"`
	User            string `mapstructure:"USER"`
	Password        string `mapstructure:"PASSWORD"`
	Name            string `mapstructure:"NAME"`
	SLLModel        string `mapstructure:"SSL_MODE"`
	TimeZone        string `mapstructure:"TIME_ZONE"`
	MaxOpenConns    int    `mapstructure:"MAX_OPEN_CONNS"`
	MaxIdleConns    int    `mapstructure:"MAX_IDLE_Conns"`
	ConnMaxLifeTime int    `mapstructure:"CONN_MAX_LIFE_TIME"`
}

type JWTConfig struct {
	Secret string `mapstructure:"SECRET"`
	Expiry string `mapstructure:"EXPIRY_HOURS"`
}

type StorageConfig struct {
	BasePath     string             `mapstructure:"BASE_PATH"`
	MaxFileSize  int64              `mapstructure:"MAX_FILE_SIZE"`
	PublicURL    string             `mapstucture:"PUBLIC_URL"`
	AllowedTypes AllowedTypesConfig `mapstructure:"ALLOWRD_TYPES"`
	Employees    ModulStorageConfig `mapstructure:"EMPLOYEES"`
	Products     ModulStorageConfig `mapstructure:"PRODUCTS"`
	Documents    ModulStorageConfig `mapstructure:"DOCUMENTS"`
}

type AllowedTypesConfig struct {
	Image    []string `mapstructure:"IMAGE"`
	Document []string `mapstructure:"Document"`
}

type ModulStorageConfig struct {
	MaxSize      int64    `mapstructure:"MAX_SIZE"`
	AllowedTypes []string `mapstructure:"ALLOWED_TYPES"`
	Subdirectory string   `mapstructure:"SUBDIRECTORY"`
}

type CORSConfig struct {
	AllowedOrigins   []string `mapstructure:"ALLOWED_ORIGINS"`
	AllowedMethods   []string `mapstructure:"ALLOWED_METHODS"`
	AllowedHeaders   []string `mapstructure:"ALLOWED_HEADERS"`
	AllowCredentials bool     `mapstructure:"ALLOWED_CREDENTIALS"`
}

func Load() *Config {
	// 1. TENTUKAN MODE ENVIROMENT , APAKAH DEVELOPMENT, PRODUCTION ATAU STAGING
	// DEFAULT NYA MODE DEVELOPMENT

	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}

	// 2. mencari directory tempat file config tersimpan
	configDir, err := getConfigDir()
	if err != nil {
		log.Printf("Warning Directory config not found: %v", err)
		configDir = " "
	}

	// 3. cari file yang akan digunakan enviroment project
	configPath := filepath.Join(configDir, "configs."+env+".toml")

	log.Printf("File config founded at: %v", &configPath)

	viper.SetConfigFile(configPath)
	viper.AutomaticEnv()

	// jika file config.toml tidak ketemu maka menggunakan setting default
	setDefaults()

	if err := viper.ReadInConfig(); err != nil {
		log.Printf("Warning: Error reading config file %s:%v, using defaults", configPath, err)
	} else {
		log.Printf("Loaded configuration from: %s", viper.ConfigFileUsed())
	}

	var config Config
	err = viper.Unmarshal(&config)
	if err != nil {
		log.Printf("Error unmarshaling config: %v", err)
	}

	//return pointer config
	return &config
}

// untuk cari file config.development.go
func getConfigDir() (string, error) {
	_, fileName, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("could no get current file path")
	}
	return filepath.Dir(fileName), filepath.ErrBadPattern
}

func setDefaults() {
	// env
	viper.SetDefault("ENVIROMENT", "development")

	//Server default
	viper.SetDefault("SERVER.ADDRESS", ":8080")

	// Server defaults
	viper.SetDefault("SERVER.ADDRESS", ":8080")
	// Database defaults
	viper.SetDefault("DATABASE.HOST", "localhost")
	viper.SetDefault("DATABASE.PORT", "5432")
	viper.SetDefault("DATABASE.USER", "postgres")
	viper.SetDefault("DATABASE.PASSWORD", "admin")
	viper.SetDefault("DATABASE.NAME", "hr_db_dev")
	viper.SetDefault("DATABASE.SSL_MODE", "disable")
	viper.SetDefault("DATABASE.TIMEZONE", "Asia/Jakarta")
	viper.SetDefault("DATABASE.MAX_OPEN_CONNS", 25)
	viper.SetDefault("DATABASE.MAX_IDLE_CONNS", 5)
	viper.SetDefault("DATABASE.CONN_MAX_LIFETIME", 300)

	// JWT defaults
	viper.SetDefault("JWT.SECRET", "my-secret")
	viper.SetDefault("JWT.EXPIRY_HOURS", 24)

	// Storage defaults
	viper.SetDefault("STORAGE.BASE_PATH", "./uploads")
	viper.SetDefault("STORAGE.MAX_FILE_SIZE", 10485760) // 10MB
	viper.SetDefault("STORAGE.PUBLIC_URL", "/uploads/")

	// Storage allowed types defaults
	viper.SetDefault("STORAGE.ALLOWED_TYPES.IMAGE", []string{"image/jpeg",
		"image/jpg", "image/png", "image/gif"})
	viper.SetDefault("STORAGE.ALLOWED_TYPES.DOCUMENT", []string{"application/pdf",
		"application/msword", "application/vnd.openxmlformats-officedocument.wordprocessingml.document"})

	// Employee storage defaults
	viper.SetDefault("STORAGE.EMPLOYEES.MAX_SIZE", 5242880) // 5MB
	viper.SetDefault("STORAGE.EMPLOYEES.ALLOWED_TYPES", []string{"image/jpeg","image/jpg", "image/png"})
	viper.SetDefault("STORAGE.EMPLOYEES.SUBDIRECTORY", "employees")

	// CORS defaults
	viper.SetDefault("CORS.ALLOWED_ORIGINS", []string{"http://localhost:3000", "http://127.0.0.1:3000"})
	viper.SetDefault("CORS.ALLOWED_METHODS", []string{"GET", "POST", "PUT","DELETE", "OPTIONS"})
	viper.SetDefault("CORS.ALLOWED_HEADERS", []string{"Content-Type","Authorization"})
	viper.SetDefault("CORS.ALLOW_CREDENTIALS", true)
	viper.SetDefault("SERVER.TRUSTED_PROXIES", []string{"127.0.0.1", "localhost","::1"})
}
