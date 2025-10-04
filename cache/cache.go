package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

// CacheService interface para operações de cache
type CacheService interface {
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Get(ctx context.Context, key string, dest interface{}) error
	Delete(ctx context.Context, key string) error
	DeletePattern(ctx context.Context, pattern string) error
}

type redisCache struct {
	client *redis.Client
}

var Cache CacheService

// Connect conecta ao Redis e inicializa o serviço de cache
func Connect() {
	redisURL := getEnvOrDefault("REDIS_URL", "localhost:6379")
	redisPassword := getEnvOrDefault("REDIS_PASSWORD", "")

	rdb := redis.NewClient(&redis.Options{
		Addr:     redisURL,
		Password: redisPassword,
		DB:       0, // DB padrão
	})

	// Testar conexão
	ctx := context.Background()
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Printf("Falha ao conectar no Redis: %v", err)
		log.Println("Cache desabilitado - continuando sem cache")
		Cache = &noCache{} // Fallback sem cache
		return
	}

	Cache = &redisCache{client: rdb}
	log.Println("Conectado ao Redis com sucesso!")
}

func (r *redisCache) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	jsonData, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return r.client.Set(ctx, key, jsonData, expiration).Err()
}

func (r *redisCache) Get(ctx context.Context, key string, dest interface{}) error {
	val, err := r.client.Get(ctx, key).Result()
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(val), dest)
}

func (r *redisCache) Delete(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}

func (r *redisCache) DeletePattern(ctx context.Context, pattern string) error {
	keys, err := r.client.Keys(ctx, pattern).Result()
	if err != nil {
		return err
	}
	if len(keys) > 0 {
		return r.client.Del(ctx, keys...).Err()
	}
	return nil
}

// noCache é uma implementação que não faz nada (fallback)
type noCache struct{}

func (n *noCache) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return nil // Não faz nada
}

func (n *noCache) Get(ctx context.Context, key string, dest interface{}) error {
	return redis.Nil // Sempre retorna que não encontrou
}

func (n *noCache) Delete(ctx context.Context, key string) error {
	return nil // Não faz nada
}

func (n *noCache) DeletePattern(ctx context.Context, pattern string) error {
	return nil // Não faz nada
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// Funções auxiliares para chaves de cache
func UserKey(id uint) string {
	return fmt.Sprintf("user:%d", id)
}

func UsersKey() string {
	return "users:all"
}

func PostKey(id uint) string {
	return fmt.Sprintf("post:%d", id)
}

func PostsKey() string {
	return "posts:all"
}

func PostsByAuthorKey(authorID uint) string {
	return fmt.Sprintf("posts:author:%d", authorID)
}
