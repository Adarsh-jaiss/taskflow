package main

import (
	"fmt"

	db "github.com/adarsh-jaiss/zomato/internal/database"
	"github.com/adarsh-jaiss/zomato/pkg/config"
	"github.com/adarsh-jaiss/zomato/pkg/logger"
	"github.com/adarsh-jaiss/zomato/routes"
	_ "github.com/lib/pq"
)

// @title TaskFlow
// @version 1.0
// @description API for TaskFlow -  a minimal but real task management system.
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	cfg := config.Get()

	log, atomicLevel, err := logger.InitLogger(cfg.AppEnv)
	if err != nil {
		panic(err)
	}
	defer log.Sync()
	fmt.Println("DB USER:", cfg.DBConfig.User)
	fmt.Println("DB PASSWORD:", cfg.DBConfig.Password)
	fmt.Println("DBNAME",cfg.DBConfig.DBName)
	fmt.Println("HOST:",cfg.DBConfig.Host)
	fmt.Println("PORT",cfg.Port)

	dsn, err := db.CreateDSN(db.Config{
		Host:     cfg.DBConfig.Host,
		Port:     cfg.DBConfig.Port,
		DBName:   cfg.DBConfig.DBName,
		User:     cfg.DBConfig.User,
		Password: cfg.DBConfig.Password,
		SSLMode:  cfg.DBConfig.SSLMode,
	})
	if err != nil {
		panic(err)
	}

	conn, err := db.NewConnection("postgres", dsn)
	if err != nil {
		panic(err)
	}

	routes.Routes(conn, log, atomicLevel, cfg)
}
