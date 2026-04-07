package repository

import (
	"encoding/json"
	"foodo-ai/models"
	"time"

	"gorm.io/gorm"
)

type ItemRepository interface {
	Create(item *models.Item) error
	Update(item *models.Item) error
	Delete(id int) error
	GetByID(id int) (*models.Item, error)
	GetAll(branchID int) ([]models.Item, error)
}

type itemRepository struct {
	db *gorm.DB
}

func NewItemRepository(db *gorm.DB) ItemRepository {
	return &itemRepository{db: db}
}

func (r *itemRepository) Create(item *models.Item) error {
	return r.db.Create(item).Error
}

func (r *itemRepository) Update(item *models.Item) error {
	return r.db.Model(&models.Item{}).
		Where("id = ?", item.ID).
		Updates(item).Error
}

func (r *itemRepository) Delete(id int) error {
	return r.db.Delete(&models.Item{}, id).Error
}

func (r *itemRepository) GetByID(id int) (*models.Item, error) {
	var item models.Item
	err := r.db.First(&item, id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &item, err
}

func (r *itemRepository) GetAll(branchID int) ([]models.Item, error) {
	var items []models.Item
	err := r.db.Where("branch_id = ?", branchID).Order("created_at DESC").Find(&items).Error
	return items, err
}

type VariantRepository interface {
	Create(variant *models.Variant) error
	Update(variant *models.Variant) error
	Delete(id int) error
	GetByID(id int) (*models.Variant, error)
	GetByItemID(itemID int) ([]models.Variant, error)
	BulkUpdate(variants []models.Variant) error
}

type variantRepository struct {
	db *gorm.DB
}

func NewVariantRepository(db *gorm.DB) VariantRepository {
	return &variantRepository{db: db}
}

func (r *variantRepository) Create(variant *models.Variant) error {
	return r.db.Create(variant).Error
}

func (r *variantRepository) Update(variant *models.Variant) error {
	return r.db.Save(variant).Error
}

func (r *variantRepository) Delete(id int) error {
	return r.db.Delete(&models.Variant{}, id).Error
}

func (r *variantRepository) GetByID(id int) (*models.Variant, error) {
	var variant models.Variant
	err := r.db.First(&variant, id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &variant, err
}

func (r *variantRepository) GetByItemID(itemID int) ([]models.Variant, error) {
	var variants []models.Variant
	err := r.db.Where("item_id = ?", itemID).Order("created_at DESC").Find(&variants).Error
	return variants, err
}

func (r *variantRepository) BulkUpdate(variants []models.Variant) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		for _, variant := range variants {
			if err := tx.Save(&variant).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

type AuditLogRepository interface {
	Create(log *models.AuditLog) error
	GetActivityFeed(limit, offset int) ([]models.ActivityFeedItem, error)
}

type auditLogRepository struct {
	db *gorm.DB
}

func NewAuditLogRepository(db *gorm.DB) AuditLogRepository {
	return &auditLogRepository{db: db}
}

func (r *auditLogRepository) Create(log *models.AuditLog) error {
	if log.Timestamp.IsZero() {
		log.Timestamp = time.Now()
	}
	return r.db.Create(log).Error
}

func (r *auditLogRepository) GetActivityFeed(limit, offset int) ([]models.ActivityFeedItem, error) {
	var feedItems []models.ActivityFeedItem

	query := `
		WITH grouped_logs AS (
			SELECT 
				user_name,
				entity_type,
				entity_id,
				action,
				changes,
				timestamp,
				FLOOR(EXTRACT(EPOCH FROM timestamp) / 300) as time_bucket
			FROM audit_logs
		),
		aggregated AS (
			SELECT 
				user_name,
				entity_type,
				entity_id,
				time_bucket,
				json_agg(
					json_build_object(
						'action', action,
						'changes', changes,
						'timestamp', timestamp
					) ORDER BY timestamp
				) as actions,
				MIN(timestamp) as first_at,
				MAX(timestamp) as last_at,
				COUNT(*) as count
			FROM grouped_logs
			GROUP BY user_name, entity_type, entity_id, time_bucket
		)
		SELECT 
			user_name,
			entity_type,
			entity_id,
			actions,
			first_at,
			last_at,
			count
		FROM aggregated
		ORDER BY last_at DESC
		LIMIT ? OFFSET ?
	`

	type queryResult struct {
		User       string          `gorm:"column:user_name"`
		EntityType string          `gorm:"column:entity_type"`
		EntityID   int             `gorm:"column:entity_id"`
		Actions    json.RawMessage `gorm:"column:actions"`
		FirstAt    time.Time       `gorm:"column:first_at"`
		LastAt     time.Time       `gorm:"column:last_at"`
		Count      int             `gorm:"column:count"`
	}

	var results []queryResult
	if err := r.db.Raw(query, limit, offset).Scan(&results).Error; err != nil {
		return nil, err
	}

	for _, result := range results {
		var actions []map[string]interface{}
		if err := json.Unmarshal(result.Actions, &actions); err == nil {
			item := models.ActivityFeedItem{
				User:       result.User,
				EntityType: result.EntityType,
				EntityID:   result.EntityID,
				Actions:    actions,
				FirstAt:    result.FirstAt,
				LastAt:     result.LastAt,
				Count:      result.Count,
			}

			// Get entity name based on type
			if result.EntityType == "item" {
				var itemModel models.Item
				r.db.Select("name").First(&itemModel, result.EntityID)
				item.EntityName = itemModel.Name
			} else if result.EntityType == "variant" {
				var variantModel models.Variant
				r.db.Select("variant_name").First(&variantModel, result.EntityID)
				item.EntityName = variantModel.VariantName
			}

			feedItems = append(feedItems, item)
		}
	}

	return feedItems, nil
}
