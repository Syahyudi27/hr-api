package configs

type Config struct {
	Enviroment string         `mapstructure:"ENVIRONMENT"`
	Server     ServerConfig   `mapstructure:"SERVER"`
	Database   DatabaseConfig `mapstructure:"DATABASE"`
	JWT        JWTConfig      `mapstructure:"JWT"`
}

type ServerConfig struct{

}

type DatabaseConfig struct{

}

type DatavaseConfig struct {

}

type JWTConfig struct {

}


