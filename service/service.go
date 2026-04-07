package service

import (
	"errors"
	"foodo-ai/models"
	"foodo-ai/repository"
	"log"
	"time"
)

type ItemService struct {
	itemRepo  repository.ItemRepository
	auditRepo repository.AuditLogRepository
}

func NewItemService(itemRepo repository.ItemRepository, auditRepo repository.AuditLogRepository) *ItemService {
	return &ItemService{
		itemRepo:  itemRepo,
		auditRepo: auditRepo,
	}
}

func (s *ItemService) CreateItem(item *models.Item, user string) error {
	if err := s.itemRepo.Create(item); err != nil {
		log.Printf("Error creating item: %v", err)
		return err
	}

	// Log the creation
	auditLog := &models.AuditLog{
		User:       user,
		EntityType: "item",
		EntityID:   item.ID,
		Action:     "create",
		Changes: models.JSONB{
			"name":         item.Name,
			"brand":        item.Brand,
			"category":     item.Category,
			"product_code": item.ProductCode,
			"branch_id":    item.BranchID,
		},
		Timestamp: time.Now(),
	}

	if err := s.auditRepo.Create(auditLog); err != nil {
		log.Printf("Error creating audit log: %v", err)
	}

	return nil
}

func (s *ItemService) UpdateItem(item *models.Item, user string) error {
	// Get old item for comparison
	oldItem, err := s.itemRepo.GetByID(item.ID)
	if err != nil {
		log.Printf("Error fetching item: %v", err)
		return err
	}
	if oldItem == nil {
		return errors.New("item not found")
	}

	if err := s.itemRepo.Update(item); err != nil {
		log.Printf("Error updating item: %v", err)
		return err
	}

	// Track what changed
	changes := make(models.JSONB)
	if oldItem.Name != item.Name {
		changes["name"] = map[string]interface{}{"old": oldItem.Name, "new": item.Name}
	}
	if oldItem.Brand != item.Brand {
		changes["brand"] = map[string]interface{}{"old": oldItem.Brand, "new": item.Brand}
	}
	if oldItem.Category != item.Category {
		changes["category"] = map[string]interface{}{"old": oldItem.Category, "new": item.Category}
	}
	if oldItem.ProductCode != item.ProductCode {
		changes["product_code"] = map[string]interface{}{"old": oldItem.ProductCode, "new": item.ProductCode}
	}

	if len(changes) > 0 {
		auditLog := &models.AuditLog{
			User:       user,
			EntityType: "item",
			EntityID:   item.ID,
			Action:     "update",
			Changes:    changes,
			Timestamp:  time.Now(),
		}

		if err := s.auditRepo.Create(auditLog); err != nil {
			log.Printf("Error creating audit log: %v", err)
		}
	}

	return nil
}

func (s *ItemService) DeleteItem(id int, user string) error {
	// Check if item exists
	item, err := s.itemRepo.GetByID(id)
	if err != nil {
		return err
	}
	if item == nil {
		return errors.New("item not found")
	}

	if err := s.itemRepo.Delete(id); err != nil {
		log.Printf("Error deleting item: %v", err)
		return err
	}

	auditLog := &models.AuditLog{
		User:       user,
		EntityType: "item",
		EntityID:   id,
		Action:     "delete",
		Changes: models.JSONB{
			"name": item.Name,
		},
		Timestamp: time.Now(),
	}

	if err := s.auditRepo.Create(auditLog); err != nil {
		log.Printf("Error creating audit log: %v", err)
	}

	return nil
}

func (s *ItemService) GetItem(id int) (*models.Item, error) {
	return s.itemRepo.GetByID(id)
}

func (s *ItemService) GetAllItems(branchID int) ([]models.Item, error) {
	return s.itemRepo.GetAll(branchID)
}

type VariantService struct {
	variantRepo repository.VariantRepository
	itemRepo    repository.ItemRepository
	auditRepo   repository.AuditLogRepository
}

func NewVariantService(variantRepo repository.VariantRepository, itemRepo repository.ItemRepository, auditRepo repository.AuditLogRepository) *VariantService {
	return &VariantService{
		variantRepo: variantRepo,
		itemRepo:    itemRepo,
		auditRepo:   auditRepo,
	}
}

func (s *VariantService) CreateVariant(variant *models.Variant, user string) error {
	// Check if item exists
	item, err := s.itemRepo.GetByID(variant.ItemID)
	if err != nil {
		return err
	}
	if item == nil {
		return errors.New("item not found")
	}

	if err := s.variantRepo.Create(variant); err != nil {
		log.Printf("Error creating variant: %v", err)
		return err
	}

	auditLog := &models.AuditLog{
		User:       user,
		EntityType: "variant",
		EntityID:   variant.ID,
		Action:     "create",
		Changes: models.JSONB{
			"item_id":       variant.ItemID,
			"variant_name":  variant.VariantName,
			"selling_price": variant.SellingPrice,
			"cost_price":    variant.CostPrice,
			"quantity":      variant.Quantity,
			"properties":    variant.Properties,
		},
		Timestamp: time.Now(),
	}

	if err := s.auditRepo.Create(auditLog); err != nil {
		log.Printf("Error creating audit log: %v", err)
	}

	return nil
}

func (s *VariantService) UpdateVariant(variant *models.Variant, user string) error {
	oldVariant, err := s.variantRepo.GetByID(variant.ID)
	if err != nil {
		return err
	}
	if oldVariant == nil {
		return errors.New("variant not found")
	}

	if err := s.variantRepo.Update(variant); err != nil {
		log.Printf("Error updating variant: %v", err)
		return err
	}

	changes := make(models.JSONB)
	if oldVariant.VariantName != variant.VariantName {
		changes["variant_name"] = map[string]interface{}{"old": oldVariant.VariantName, "new": variant.VariantName}
	}
	if oldVariant.SellingPrice != variant.SellingPrice {
		changes["selling_price"] = map[string]interface{}{"old": oldVariant.SellingPrice, "new": variant.SellingPrice}
	}
	if oldVariant.CostPrice != variant.CostPrice {
		changes["cost_price"] = map[string]interface{}{"old": oldVariant.CostPrice, "new": variant.CostPrice}
	}
	if oldVariant.Quantity != variant.Quantity {
		changes["quantity"] = map[string]interface{}{"old": oldVariant.Quantity, "new": variant.Quantity}
	}

	if len(changes) > 0 {
		auditLog := &models.AuditLog{
			User:       user,
			EntityType: "variant",
			EntityID:   variant.ID,
			Action:     "update",
			Changes:    changes,
			Timestamp:  time.Now(),
		}

		if err := s.auditRepo.Create(auditLog); err != nil {
			log.Printf("Error creating audit log: %v", err)
		}
	}

	return nil
}

func (s *VariantService) DeleteVariant(id int, user string) error {
	variant, err := s.variantRepo.GetByID(id)
	if err != nil {
		return err
	}
	if variant == nil {
		return errors.New("variant not found")
	}

	if err := s.variantRepo.Delete(id); err != nil {
		log.Printf("Error deleting variant: %v", err)
		return err
	}

	auditLog := &models.AuditLog{
		User:       user,
		EntityType: "variant",
		EntityID:   id,
		Action:     "delete",
		Changes: models.JSONB{
			"variant_name": variant.VariantName,
		},
		Timestamp: time.Now(),
	}

	if err := s.auditRepo.Create(auditLog); err != nil {
		log.Printf("Error creating audit log: %v", err)
	}

	return nil
}

func (s *VariantService) GetVariant(id int) (*models.Variant, error) {
	return s.variantRepo.GetByID(id)
}

func (s *VariantService) GetVariantsByItem(itemID int) ([]models.Variant, error) {
	return s.variantRepo.GetByItemID(itemID)
}

func (s *VariantService) BulkUpdateVariants(variants []models.Variant, user string) error {
	// Get old variants for comparison
	oldVariantsMap := make(map[int]*models.Variant)
	for _, v := range variants {
		oldVariant, err := s.variantRepo.GetByID(v.ID)
		if err != nil {
			return err
		}
		if oldVariant == nil {
			return errors.New("variant not found")
		}
		oldVariantsMap[v.ID] = oldVariant
	}

	if err := s.variantRepo.BulkUpdate(variants); err != nil {
		log.Printf("Error bulk updating variants: %v", err)
		return err
	}

	// Create audit logs for each changed variant
	now := time.Now()
	for _, variant := range variants {
		oldVariant := oldVariantsMap[variant.ID]
		changes := make(models.JSONB)

		if oldVariant.VariantName != variant.VariantName {
			changes["variant_name"] = map[string]interface{}{"old": oldVariant.VariantName, "new": variant.VariantName}
		}
		if oldVariant.SellingPrice != variant.SellingPrice {
			changes["selling_price"] = map[string]interface{}{"old": oldVariant.SellingPrice, "new": variant.SellingPrice}
		}
		if oldVariant.CostPrice != variant.CostPrice {
			changes["cost_price"] = map[string]interface{}{"old": oldVariant.CostPrice, "new": variant.CostPrice}
		}
		if oldVariant.Quantity != variant.Quantity {
			changes["quantity"] = map[string]interface{}{"old": oldVariant.Quantity, "new": variant.Quantity}
		}

		if len(changes) > 0 {
			auditLog := &models.AuditLog{
				User:       user,
				EntityType: "variant",
				EntityID:   variant.ID,
				Action:     "update",
				Changes:    changes,
				Timestamp:  now,
			}

			if err := s.auditRepo.Create(auditLog); err != nil {
				log.Printf("Error creating audit log: %v", err)
			}
		}
	}

	return nil
}

type ActivityService struct {
	auditRepo repository.AuditLogRepository
}

func NewActivityService(auditRepo repository.AuditLogRepository) *ActivityService {
	return &ActivityService{
		auditRepo: auditRepo,
	}
}

func (s *ActivityService) GetActivityFeed(page, pageSize int) ([]models.ActivityFeedItem, error) {
	offset := (page - 1) * pageSize
	return s.auditRepo.GetActivityFeed(pageSize, offset)
}
