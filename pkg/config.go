package pkg

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

type Config struct {
	BotToken string `yaml:"bot_token" env:"BOT_TOKEN"`
	Name     string `yaml:"name"`
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password" env:"SERVER_PASSWORD"`
	PidPath  string `yaml:"pid_path"`
	LogPath  string `yaml:"log_path"`
}

func InitConfig(cfg_filename string) (*Config, error) {

	// Проверяем существование файла
	if _, err := os.Stat("config.yaml"); os.IsNotExist(err) {
		// Создаем пример конфига
		createExampleConfig()
		log.Fatal("Создан пример конфига config.yaml. Отредактируйте его и запустите снова.")
		return nil, err
	}

	// Загружаем переменные окружения
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
		return nil, err
	}

	// Загружаем конфигурацию
	config, err := LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("Ошибка загрузки конфига: %v", err)
		return nil, err
	}

	expandEnvConfig(config)

	log.Printf("- %s (%s:%d) - %s, %s\n", config.Name, config.Host, config.Port, config.PidPath, config.LogPath)

	return config, nil
}

func LoadConfig(cfg_filename string) (*Config, error) {
	data, err := os.ReadFile(cfg_filename)

	if err != nil {
		return nil, err
	}

	var config Config

	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}

// Создает пример конфигурационного файла
func createExampleConfig() {
	example := `# Конфигурация Telegram бота для мониторинга процессов
bot_token: "YOUR_BOT_TOKEN_HERE"
<<<<<<< HEAD
#bot_token: "$BOT_TOKEN" # # Возьмет из переменной окружения BOT_TOKEN
=======
>>>>>>> 9f6421c29f9c59c701b1e80f17708f44a64e554e
name: "Example Server"
host: "192.168.1.100"
port: 22
user: "root"
password: "your_password"
#password: "$DB_PASSWORD"  # Возьмет из переменной окружения DB_PASSWORD
pid_path: "/var/run/myapp.pid"
log_path: "/var/log/myapp.log"
`
	err := os.WriteFile("config.yaml", []byte(example), 0644)
	if err != nil {
		log.Fatal(err)
	}
}

func expandEnvConfig(config *Config) {
	// Если пароль начинается с $, берем из переменной окружения
	if strings.HasPrefix(config.Password, "$") {
		envVar := strings.TrimPrefix(config.Password, "$")
		config.Password = os.Getenv(envVar)
	}

	// Если токен начинается с $, берем из переменной окружения
	if strings.HasPrefix(config.BotToken, "$") {
		envVar := strings.TrimPrefix(config.BotToken, "$")
		config.BotToken = os.Getenv(envVar)
	}
}
