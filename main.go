package main

import (
	"log"

	"github.com/sanjog-pariyar/basic-rate-limiting/api"
	"github.com/sanjog-pariyar/basic-rate-limiting/config"
	"github.com/sanjog-pariyar/basic-rate-limiting/controller"
	"github.com/sanjog-pariyar/basic-rate-limiting/redis"
	"github.com/sanjog-pariyar/basic-rate-limiting/internal"
)

func main() {

	newConfig := config.NewConfig()
	newRedis := redis.NewRedis(newConfig.Redis)
	newServer := api.NewServer(newConfig.Api)

	controller.SetRedis(newRedis)

	internal.Waiting(newServer, newRedis)

	log.Println("Server exiting")
}