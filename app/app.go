package app

import (
	"foodo-ai/config"
	"foodo-ai/handlers"
	"foodo-ai/repository"
	"foodo-ai/service"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type App struct {
	DB              *gorm.DB
	ItemHandler     *handlers.ItemHandler
	VariantHandler  *handlers.VariantHandler
	ActivityHandler *handlers.ActivityHandler
}

func Initialize() *App {
	cfg := config.LoadConfig()

	// Connect to database
	db, err := gorm.Open(postgres.Open(cfg.GetDBConnectionString()), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to get database instance: %v", err)
	}

	if err := sqlDB.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	log.Println("Database connected successfully")

	// Initialize repositories
	itemRepo := repository.NewItemRepository(db)
	variantRepo := repository.NewVariantRepository(db)
	auditRepo := repository.NewAuditLogRepository(db)

	// Initialize services
	itemService := service.NewItemService(itemRepo, auditRepo)
	variantService := service.NewVariantService(variantRepo, itemRepo, auditRepo)
	activityService := service.NewActivityService(auditRepo)

	// Initialize handlers
	itemHandler := handlers.NewItemHandler(itemService)
	variantHandler := handlers.NewVariantHandler(variantService)
	activityHandler := handlers.NewActivityHandler(activityService)

	return &App{
		DB:              db,
		ItemHandler:     itemHandler,
		VariantHandler:  variantHandler,
		ActivityHandler: activityHandler,
	}
}

func (a *App) Close() error {
	sqlDB, err := a.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
