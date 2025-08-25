package database

import (
	"context"
	"fmt"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	fmt.Println("Starting database migration...")
	
	tables := []interface{}{
		&models.CommunityCategory{},
		&models.Community{},
		&models.CommunityMember{},
		&models.JoinRequest{},
	}

	dropTables := []interface{}{
		&models.CommunityCategory{},
		&models.CommunityMember{},
		&models.JoinRequest{},
		&models.Community{},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	for _, table := range dropTables {
		if err := db.Migrator().DropTable(table); err != nil {
			fmt.Printf("Warning: Failed to drop table: %v\n", err)
		}
	}

	for _, table := range tables {
		if err := db.WithContext(ctx).AutoMigrate(table); err != nil {
			return fmt.Errorf("failed to migrate table: %w", err)
		}
	}
	
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		constraints := []struct {
			name  string
			query string
		}{
			{
				name: "fk_community_members_community",
				query: `ALTER TABLE community_members
					   ADD CONSTRAINT fk_community_members_community
					   FOREIGN KEY (community_id) REFERENCES communities(community_id) ON DELETE CASCADE`,
			},
			{
				name: "fk_join_requests_community",
				query: `ALTER TABLE join_requests
					   ADD CONSTRAINT fk_join_requests_community
					   FOREIGN KEY (community_id) REFERENCES communities(community_id) ON DELETE CASCADE`,
			},
			{
				name: "uq_community_members_user_community",
				query: `ALTER TABLE community_members
					   ADD CONSTRAINT uq_community_members_user_community
					   UNIQUE (user_id, community_id)`,
			},
			{
				name: "fk_communities_category",
				query: `ALTER TABLE communities
					   ADD CONSTRAINT fk_communities_category
					   FOREIGN KEY (category_id) REFERENCES community_categories(category_id) ON DELETE SET NULL`,
			},
		}

		for _, constraint := range constraints {
			var count int64
			tx.Raw("SELECT COUNT(*) FROM information_schema.table_constraints WHERE constraint_name = ? AND table_schema = current_schema()", constraint.name).Count(&count)

			if count == 0 {
				if err := tx.Exec(constraint.query).Error; err != nil {
					return fmt.Errorf("failed to create constraint %s: %w", constraint.name, err)
				}
				fmt.Printf("Created constraint: %s\n", constraint.name)
			} else {
				fmt.Printf("Constraint %s already exists\n", constraint.name)
			}
		}

		fmt.Println("Database migration completed successfully")
		return nil
	})
}