package config

import (
	"log"
	"time"

	"github.com/patrickmn/go-cache"
)

var AppCache *cache.Cache

func InitCache() {
	AppCache = cache.New(5*time.Minute, 10*time.Minute)
	
	log.Println("✅ In-Memory Cache Initialized")
}