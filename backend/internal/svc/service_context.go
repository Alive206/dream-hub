package svc

import (
	"log"

	"men/backend/internal/ai"
	"men/backend/internal/config"
	"men/backend/internal/db"
	"men/backend/internal/middleware"
	"men/backend/internal/objectstore"
	"men/backend/internal/store"

	"github.com/zeromicro/go-zero/rest"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config      config.Config
	DB          *gorm.DB
	ObjectStore objectstore.Client
	Auth        rest.Middleware
	Store       store.DreamStore
	AIService   ai.Service
}

func NewServiceContext(c config.Config) *ServiceContext {
	gormDB, err := db.NewMySQL(c.MySQL)
	if err != nil {
		log.Fatalf("failed to initialize mysql: %v", err)
	}

	objectStore, err := objectstore.NewMinIO(c.MinIO)
	if err != nil {
		log.Fatalf("failed to initialize minio: %v", err)
	}

	memoryStore, err := store.NewMemoryStore(c.Storage.FilePath)
	if err != nil {
		log.Fatalf("failed to initialize storage: %v", err)
	}

	auth := middleware.NewAuthMiddleware()

	return &ServiceContext{
		Config:      c,
		DB:          gormDB,
		ObjectStore: objectStore,
		Auth:        auth.Handle,
		Store:       memoryStore,
		AIService:   ai.NewMockService(),
	}
}
