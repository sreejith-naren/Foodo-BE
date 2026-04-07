package urls

import (
	"foodo-ai/app"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, app *app.App) {
	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Item routes (specific routes before wildcards)
	router.GET("/items/:id/variants", app.VariantHandler.GetVariantsByItem)
	router.POST("/items", app.ItemHandler.CreateItem)
	router.GET("/items", app.ItemHandler.GetAllItems)
	router.GET("/items/:id", app.ItemHandler.GetItem)
	router.PUT("/items/:id", app.ItemHandler.UpdateItem)
	router.DELETE("/items/:id", app.ItemHandler.DeleteItem)

	// Variant routes
	router.PUT("/variants/bulk", app.VariantHandler.BulkUpdateVariants)
	router.POST("/variants", app.VariantHandler.CreateVariant)
	router.GET("/variants/:id", app.VariantHandler.GetVariant)
	router.PUT("/variants/:id", app.VariantHandler.UpdateVariant)
	router.DELETE("/variants/:id", app.VariantHandler.DeleteVariant)

	// Activity feed route
	router.GET("/activity", app.ActivityHandler.GetActivityFeed)
}
