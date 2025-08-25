package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	"github.com/redis/go-redis/v9"
)

type RedisService struct {
	client *redis.Client
}

func NewRedisService(addr string, password string, db int) *RedisService {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	_, err := client.Ping(ctx).Result()
	if err != nil {
		fmt.Printf("Warning: Redis connection failed: %v\n", err)
	} else {
		fmt.Println("Connected to Redis successfully")
	}

	return &RedisService{
		client: client,
	}
}

func (s *RedisService) CacheCommunities(key string, communities []models.Community) error {
	data, err := json.Marshal(communities)
	if err != nil {
		return err
	}
	
	return s.client.Set(context.Background(), key, data, 5*time.Minute).Err()
}

func (s *RedisService) GetCachedCommunities(key string) ([]models.Community, error) {
	data, err := s.client.Get(context.Background(), key).Result()
	if err != nil {
		return nil, err
	}
	
	var communities []models.Community
	if err := json.Unmarshal([]byte(data), &communities); err != nil {
		return nil, err
	}
	
	return communities, nil
}

func (s *RedisService) CacheCommunity(key string, community models.Community) error {
	data, err := json.Marshal(community)
	if err != nil {
		return err
	}
	
	return s.client.Set(context.Background(), key, data, 10*time.Minute).Err()
}

func (s *RedisService) GetCachedCommunity(key string) (models.Community, error) {
	data, err := s.client.Get(context.Background(), key).Result()
	if err != nil {
		return models.Community{}, err
	}
	
	var community models.Community
	if err := json.Unmarshal([]byte(data), &community); err != nil {
		return models.Community{}, err
	}
	
	return community, nil
}

func (s *RedisService) CacheMembers(key string, members []models.CommunityMember) error {
	data, err := json.Marshal(members)
	if err != nil {
		return err
	}
	
	return s.client.Set(context.Background(), key, data, 10*time.Minute).Err()
}

func (s *RedisService) GetCachedMembers(key string) ([]models.CommunityMember, error) {
	data, err := s.client.Get(context.Background(), key).Result()
	if err != nil {
		return nil, err
	}
	
	var members []models.CommunityMember
	if err := json.Unmarshal([]byte(data), &members); err != nil {
		return nil, err
	}
	
	return members, nil
}

func (s *RedisService) InvalidateCache(key string) error {
	return s.client.Del(context.Background(), key).Err()
}

func (s *RedisService) KeyExists(key string) bool {
	count, err := s.client.Exists(context.Background(), key).Result()
	if err != nil {
		return false
	}
	return count > 0
}