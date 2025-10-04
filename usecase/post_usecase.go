package usecase

import (
	"context"
	"errors"
	"time"

	"go-api/cache"
	"go-api/model"
	"go-api/repository"
)

type PostUsecase interface {
	ListPosts() ([]model.Post, error)
	GetPostByID(id uint) (model.Post, error)
	GetPostsByAuthor(authorID uint) ([]model.Post, error)
	CreatePost(post *model.Post) error
	UpdatePost(post *model.Post) error
	DeletePost(id uint) error
}

type postUsecase struct {
	repo     repository.PostRepository
	userRepo repository.UserRepository
}

func NewPostUsecase(repo repository.PostRepository, userRepo repository.UserRepository) PostUsecase {
	return &postUsecase{repo, userRepo}
}

func (u *postUsecase) ListPosts() ([]model.Post, error) {
	ctx := context.Background()
	cacheKey := cache.PostsKey()

	// Tentar buscar do cache primeiro
	var posts []model.Post
	err := cache.Cache.Get(ctx, cacheKey, &posts)
	if err == nil {
		return posts, nil
	}

	// Se não estiver no cache, buscar do banco
	posts, err = u.repo.GetAll()
	if err != nil {
		return nil, err
	}

	// Armazenar no cache por 5 minutos
	cache.Cache.Set(ctx, cacheKey, posts, 5*time.Minute)

	return posts, nil
}

func (u *postUsecase) GetPostByID(id uint) (model.Post, error) {
	if id == 0 {
		return model.Post{}, errors.New("invalid post ID")
	}

	ctx := context.Background()
	cacheKey := cache.PostKey(id)

	// Tentar buscar do cache primeiro
	var post model.Post
	err := cache.Cache.Get(ctx, cacheKey, &post)
	if err == nil {
		return post, nil
	}

	// Se não estiver no cache, buscar do banco
	post, err = u.repo.GetByID(id)
	if err != nil {
		return model.Post{}, err
	}

	// Armazenar no cache por 10 minutos
	cache.Cache.Set(ctx, cacheKey, post, 10*time.Minute)

	return post, nil
}

func (u *postUsecase) GetPostsByAuthor(authorID uint) ([]model.Post, error) {
	if authorID == 0 {
		return nil, errors.New("invalid author ID")
	}

	// Verificar se o autor existe (com cache)
	_, err := u.userRepo.GetByID(authorID)
	if err != nil {
		return nil, errors.New("author not found")
	}

	ctx := context.Background()
	cacheKey := cache.PostsByAuthorKey(authorID)

	// Tentar buscar do cache primeiro
	var posts []model.Post
	err = cache.Cache.Get(ctx, cacheKey, &posts)
	if err == nil {
		return posts, nil
	}

	// Se não estiver no cache, buscar do banco
	posts, err = u.repo.GetByAuthorID(authorID)
	if err != nil {
		return nil, err
	}

	// Armazenar no cache por 7 minutos
	cache.Cache.Set(ctx, cacheKey, posts, 7*time.Minute)

	return posts, nil
}

func (u *postUsecase) CreatePost(post *model.Post) error {
	// Validações de regra de negócio
	if post.Title == "" {
		return errors.New("title is required")
	}
	if post.Content == "" {
		return errors.New("content is required")
	}
	if post.AuthorID == 0 {
		return errors.New("author is required")
	}

	// Verificar se o autor existe
	_, err := u.userRepo.GetByID(post.AuthorID)
	if err != nil {
		return errors.New("author not found")
	}

	err = u.repo.Create(post)
	if err != nil {
		return err
	}

	// Invalidar caches relacionados
	ctx := context.Background()
	cache.Cache.Delete(ctx, cache.PostsKey())
	cache.Cache.Delete(ctx, cache.PostsByAuthorKey(post.AuthorID))

	return nil
}

func (u *postUsecase) UpdatePost(post *model.Post) error {
	if post.ID == 0 {
		return errors.New("invalid post ID")
	}
	if post.Title == "" {
		return errors.New("title is required")
	}
	if post.Content == "" {
		return errors.New("content is required")
	}

	// Verificar se o post existe e obter dados atuais
	currentPost, err := u.repo.GetByID(post.ID)
	if err != nil {
		return errors.New("post not found")
	}

	err = u.repo.Update(post)
	if err != nil {
		return err
	}

	// Invalidar caches relacionados
	ctx := context.Background()
	cache.Cache.Delete(ctx, cache.PostKey(post.ID))
	cache.Cache.Delete(ctx, cache.PostsKey())
	cache.Cache.Delete(ctx, cache.PostsByAuthorKey(currentPost.AuthorID))

	// Se o autor mudou, invalidar também o cache do novo autor
	if post.AuthorID != 0 && post.AuthorID != currentPost.AuthorID {
		cache.Cache.Delete(ctx, cache.PostsByAuthorKey(post.AuthorID))
	}

	return nil
}

func (u *postUsecase) DeletePost(id uint) error {
	if id == 0 {
		return errors.New("invalid post ID")
	}

	// Verificar se o post existe e obter dados antes de deletar
	post, err := u.repo.GetByID(id)
	if err != nil {
		return errors.New("post not found")
	}

	err = u.repo.Delete(id)
	if err != nil {
		return err
	}

	// Invalidar caches relacionados
	ctx := context.Background()
	cache.Cache.Delete(ctx, cache.PostKey(id))
	cache.Cache.Delete(ctx, cache.PostsKey())
	cache.Cache.Delete(ctx, cache.PostsByAuthorKey(post.AuthorID))

	return nil
}
