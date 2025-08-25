package database

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	// Check if database is accessible
	if err := db.Exec("SELECT 1").Error; err != nil {
		return fmt.Errorf("database connectivity check failed: %w", err)
	}
	fmt.Println("Database connectivity check passed")
	
	// Drop tables in reverse order to avoid foreign key constraints issues
	fmt.Println("Starting migration process - dropping existing tables...")
	// Use SQL to drop tables in the correct order
	dropTablesSQL := `
	DROP TABLE IF EXISTS poll_votes CASCADE;
	DROP TABLE IF EXISTS poll_options CASCADE;
	DROP TABLE IF EXISTS polls CASCADE;
	DROP TABLE IF EXISTS retweets CASCADE;
	DROP TABLE IF EXISTS likes CASCADE;
	DROP TABLE IF EXISTS bookmarks CASCADE;
	DROP TABLE IF EXISTS thread_hashtags CASCADE;
	DROP TABLE IF EXISTS thread_mentions CASCADE;
	DROP TABLE IF EXISTS thread_media CASCADE;
	DROP TABLE IF EXISTS thread_categories CASCADE; 
	DROP TABLE IF EXISTS threads CASCADE;
	DROP TABLE IF EXISTS hashtags CASCADE;
	DROP TABLE IF EXISTS categories CASCADE;
	`
	
	if err := db.Exec(dropTablesSQL).Error; err != nil {
		fmt.Printf("Warning when dropping tables: %v\n", err)
	}
	
	// Create tables in correct order without foreign key relationships
	fmt.Println("Creating tables...")
	
	// First create the categories table
	fmt.Println("Creating category table...")
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS categories (
			category_id UUID PRIMARY KEY,
			name VARCHAR(100),
			created_at TIMESTAMP WITH TIME ZONE,
			updated_at TIMESTAMP WITH TIME ZONE
		);
	`).Error; err != nil {
		return fmt.Errorf("failed to create categories table: %w", err)
	}
	
	// Create threads table without foreign key constraints
	fmt.Println("Creating thread table...")
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS threads (
			thread_id UUID PRIMARY KEY,
			user_id TEXT NOT NULL,
			content TEXT,
			is_scheduled BOOLEAN DEFAULT false,
			scheduled_at TIMESTAMP WITH TIME ZONE,
			reply_permission VARCHAR(50),
			is_pinned BOOLEAN DEFAULT false,
			parent_thread_id UUID,
			community_id UUID,
			is_advertisement BOOLEAN DEFAULT false,
			likes_count INTEGER DEFAULT 0,
			retweets_count INTEGER DEFAULT 0,
			replies_count INTEGER DEFAULT 0,
			views_count INTEGER DEFAULT 0,
			created_at TIMESTAMP WITH TIME ZONE,
			updated_at TIMESTAMP WITH TIME ZONE
		);
	`).Error; err != nil {
		return fmt.Errorf("failed to create threads table: %w", err)
	}
	
	// Create thread_categories table
	fmt.Println("Creating thread_categories table...")
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS thread_categories (
			id UUID PRIMARY KEY,
			thread_id UUID NOT NULL,
			category_id UUID NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE
		);
	`).Error; err != nil {
		return fmt.Errorf("failed to create thread_categories table: %w", err)
	}
	
	// Create remaining tables
	fmt.Println("Creating hashtags table...")
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS hashtags (
			hashtag_id UUID PRIMARY KEY,
			name VARCHAR(100) UNIQUE,
			thread_count BIGINT DEFAULT 0,
			created_at TIMESTAMP WITH TIME ZONE,
			updated_at TIMESTAMP WITH TIME ZONE
		);
	`).Error; err != nil {
		return fmt.Errorf("failed to create hashtags table: %w", err)
	}
	
	fmt.Println("Creating thread_media table...")
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS thread_media (
			media_id UUID PRIMARY KEY,
			thread_id UUID NOT NULL,
			media_url TEXT,
			media_type VARCHAR(20),
			created_at TIMESTAMP WITH TIME ZONE
		);
	`).Error; err != nil {
		return fmt.Errorf("failed to create thread_media table: %w", err)
	}
	
	fmt.Println("Creating thread_mentions table...")
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS thread_mentions (
			mention_id UUID PRIMARY KEY,
			thread_id UUID NOT NULL,
			user_id TEXT NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE
		);
	`).Error; err != nil {
		return fmt.Errorf("failed to create thread_mentions table: %w", err)
	}
	
	fmt.Println("Creating thread_hashtags table...")
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS thread_hashtags (
			thread_hashtag_id UUID PRIMARY KEY,
			thread_id UUID NOT NULL,
			hashtag_id UUID NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE
		);
	`).Error; err != nil {
		return fmt.Errorf("failed to create thread_hashtags table: %w", err)
	}
	
	fmt.Println("Creating polls table...")
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS polls (
			poll_id UUID PRIMARY KEY,
			thread_id UUID NOT NULL,
			question TEXT,
			ends_at TIMESTAMP WITH TIME ZONE,
			created_at TIMESTAMP WITH TIME ZONE
		);
	`).Error; err != nil {
		return fmt.Errorf("failed to create polls table: %w", err)
	}
	
	fmt.Println("Creating poll_options table...")
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS poll_options (
			option_id UUID PRIMARY KEY,
			poll_id UUID NOT NULL,
			option_text TEXT,
			created_at TIMESTAMP WITH TIME ZONE
		);
	`).Error; err != nil {
		return fmt.Errorf("failed to create poll_options table: %w", err)
	}
	
	fmt.Println("Creating poll_votes table...")
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS poll_votes (
			vote_id UUID PRIMARY KEY,
			poll_id UUID NOT NULL,
			option_id UUID NOT NULL,
			user_id TEXT NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE
		);
	`).Error; err != nil {
		return fmt.Errorf("failed to create poll_votes table: %w", err)
	}
	
	fmt.Println("Creating likes table...")
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS likes (
			like_id UUID PRIMARY KEY,
			user_id TEXT NOT NULL,
			thread_id UUID NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE
		);
	`).Error; err != nil {
		return fmt.Errorf("failed to create likes table: %w", err)
	}
	
	fmt.Println("Creating retweets table...")
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS retweets (
			retweet_id UUID PRIMARY KEY,
			user_id TEXT NOT NULL, 
			thread_id UUID NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE
		);
	`).Error; err != nil {
		return fmt.Errorf("failed to create retweets table: %w", err)
	}
	
	fmt.Println("Creating bookmarks table...")
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS bookmarks (
			bookmark_id UUID PRIMARY KEY,
			user_id TEXT NOT NULL,
			thread_id UUID NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE
		);
	`).Error; err != nil {
		return fmt.Errorf("failed to create bookmarks table: %w", err)
	}

	// Verify critical tables exist
	fmt.Println("Verifying tables created successfully...")
	criticalTables := []string{"categories", "threads", "thread_categories"}
	for _, tableName := range criticalTables {
		var exists bool
		db.Raw("SELECT EXISTS (SELECT FROM information_schema.tables WHERE table_schema = current_schema() AND table_name = ?)", tableName).Scan(&exists)
		if !exists {
			return fmt.Errorf("critical table '%s' is missing after migration", tableName)
		}
		fmt.Printf("Verified table '%s' exists\n", tableName)
	}

	// Add foreign key constraints
	fmt.Println("Adding foreign key constraints...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		constraints := []struct {
			query string
			name  string
		}{
			// Add constraints for thread_categories
			{
				name: "fk_thread_categories_thread",
				query: `ALTER TABLE thread_categories
					   ADD CONSTRAINT fk_thread_categories_thread
					   FOREIGN KEY (thread_id) REFERENCES threads(thread_id) ON DELETE CASCADE`,
			},
			{
				name: "fk_thread_categories_category",
				query: `ALTER TABLE thread_categories
					   ADD CONSTRAINT fk_thread_categories_category
					   FOREIGN KEY (category_id) REFERENCES categories(category_id) ON DELETE CASCADE`,
			},
			// Add other foreign key constraints
			{
				name: "fk_thread_media_thread",
				query: `ALTER TABLE thread_media
					   ADD CONSTRAINT fk_thread_media_thread
					   FOREIGN KEY (thread_id) REFERENCES threads(thread_id) ON DELETE CASCADE`,
			},
			{
				name: "fk_polls_thread",
				query: `ALTER TABLE polls
					   ADD CONSTRAINT fk_polls_thread
					   FOREIGN KEY (thread_id) REFERENCES threads(thread_id) ON DELETE CASCADE`,
			},
			{
				name: "fk_poll_options_poll",
				query: `ALTER TABLE poll_options
					   ADD CONSTRAINT fk_poll_options_poll
					   FOREIGN KEY (poll_id) REFERENCES polls(poll_id) ON DELETE CASCADE`,
			},
			{
				name: "fk_poll_votes_poll",
				query: `ALTER TABLE poll_votes
					   ADD CONSTRAINT fk_poll_votes_poll
					   FOREIGN KEY (poll_id) REFERENCES polls(poll_id) ON DELETE CASCADE`,
			},
			{
				name: "fk_poll_votes_option",
				query: `ALTER TABLE poll_votes
					   ADD CONSTRAINT fk_poll_votes_option
					   FOREIGN KEY (option_id) REFERENCES poll_options(option_id) ON DELETE CASCADE`,
			},
			{
				name: "fk_likes_thread",
				query: `ALTER TABLE likes
					   ADD CONSTRAINT fk_likes_thread
					   FOREIGN KEY (thread_id) REFERENCES threads(thread_id) ON DELETE CASCADE`,
			},
			{
				name: "fk_retweets_thread",
				query: `ALTER TABLE retweets
					   ADD CONSTRAINT fk_retweets_thread
					   FOREIGN KEY (thread_id) REFERENCES threads(thread_id) ON DELETE CASCADE`,
			},
			{
				name: "fk_bookmarks_thread",
				query: `ALTER TABLE bookmarks
					   ADD CONSTRAINT fk_bookmarks_thread
					   FOREIGN KEY (thread_id) REFERENCES threads(thread_id) ON DELETE CASCADE`,
			},
			{
				name: "fk_thread_hashtags_thread",
				query: `ALTER TABLE thread_hashtags
					   ADD CONSTRAINT fk_thread_hashtags_thread
					   FOREIGN KEY (thread_id) REFERENCES threads(thread_id) ON DELETE CASCADE`,
			},
			{
				name: "fk_thread_hashtags_hashtag",
				query: `ALTER TABLE thread_hashtags
					   ADD CONSTRAINT fk_thread_hashtags_hashtag
					   FOREIGN KEY (hashtag_id) REFERENCES hashtags(hashtag_id) ON DELETE CASCADE`,
			},
			{
				name: "fk_thread_mentions_thread",
				query: `ALTER TABLE thread_mentions
					   ADD CONSTRAINT fk_thread_mentions_thread
					   FOREIGN KEY (thread_id) REFERENCES threads(thread_id) ON DELETE CASCADE`,
			},
			{
				name: "fk_threads_parent_thread",
				query: `ALTER TABLE threads
					   ADD CONSTRAINT fk_threads_parent_thread
					   FOREIGN KEY (parent_thread_id) REFERENCES threads(thread_id) ON DELETE SET NULL`,
			},
			// Add unique constraints
			{
				name: "uq_thread_categories_mapping",
				query: `ALTER TABLE thread_categories
					   ADD CONSTRAINT uq_thread_categories_mapping
					   UNIQUE (thread_id, category_id)`,
			},
			{
				name: "uq_poll_votes_user_poll",
				query: `ALTER TABLE poll_votes
					   ADD CONSTRAINT uq_poll_votes_user_poll
					   UNIQUE (poll_id, user_id)`,
			},
			{
				name: "uq_likes_user_thread",
				query: `ALTER TABLE likes
					   ADD CONSTRAINT uq_likes_user_thread
					   UNIQUE (user_id, thread_id)`,
			},
			{
				name: "uq_retweets_user_thread",
				query: `ALTER TABLE retweets
					   ADD CONSTRAINT uq_retweets_user_thread
					   UNIQUE (user_id, thread_id)`,
			},
			{
				name: "uq_thread_hashtags_mapping",
				query: `ALTER TABLE thread_hashtags
					   ADD CONSTRAINT uq_thread_hashtags_mapping
					   UNIQUE (thread_id, hashtag_id)`,
			},
			{
				name: "uq_thread_mentions_mapping",
				query: `ALTER TABLE thread_mentions
					   ADD CONSTRAINT uq_thread_mentions_mapping
					   UNIQUE (thread_id, user_id)`,
			},
			{
				name: "uq_bookmarks_user_thread",
				query: `ALTER TABLE bookmarks
					   ADD CONSTRAINT uq_bookmarks_user_thread
					   UNIQUE (user_id, thread_id)`,
			},
		}

		for _, constraint := range constraints {
			var count int64
			tx.Raw("SELECT COUNT(*) FROM information_schema.table_constraints WHERE constraint_name = ? AND table_schema = current_schema()", constraint.name).Count(&count)

			if count == 0 {
				fmt.Printf("Adding constraint: %s\n", constraint.name)
				if result := tx.Exec(constraint.query); result.Error != nil {
					fmt.Printf("Warning: Failed to add constraint %s: %v\n", constraint.name, result.Error)
				} else {
					fmt.Printf("Successfully added constraint: %s\n", constraint.name)
				}
			} else {
				fmt.Printf("Constraint %s already exists\n", constraint.name)
			}
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("failed to add constraints: %w", err)
	}

	fmt.Println("Migration completed successfully")
	return nil
}