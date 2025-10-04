package controller

import (
	"net/http"
	"strconv"

	"go-api/model"
	"go-api/usecase"

	"github.com/gin-gonic/gin"
)

type PostController struct {
	usecase usecase.PostUsecase
}

func NewPostController(usecase usecase.PostUsecase) *PostController {
	return &PostController{usecase}
}

func (pc *PostController) GetPosts(c *gin.Context) {
	posts, err := pc.usecase.ListPosts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Converter para response segura
	var postResponses []model.PostResponse
	for _, post := range posts {
		postResponses = append(postResponses, post.ToResponse())
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Posts retrieved successfully",
		"data":    postResponses,
	})
}

func (pc *PostController) GetPostByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid post ID",
		})
		return
	}

	post, err := pc.usecase.GetPostByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Post retrieved successfully",
		"data":    post.ToResponse(),
	})
}

func (pc *PostController) GetPostsByAuthor(c *gin.Context) {
	authorIDParam := c.Param("authorId")
	authorID, err := strconv.ParseUint(authorIDParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid author ID",
		})
		return
	}

	posts, err := pc.usecase.GetPostsByAuthor(uint(authorID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Converter para response segura
	var postResponses []model.PostResponse
	for _, post := range posts {
		postResponses = append(postResponses, post.ToResponse())
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Posts retrieved successfully",
		"data":    postResponses,
	})
}

func (pc *PostController) CreatePost(c *gin.Context) {
	var post model.Post
	if err := c.ShouldBindJSON(&post); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	if err := pc.usecase.CreatePost(&post); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Post created successfully",
		"data":    post.ToResponse(),
	})
}

func (pc *PostController) UpdatePost(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid post ID",
		})
		return
	}

	var post model.Post
	if err := c.ShouldBindJSON(&post); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	post.ID = uint(id)
	if err := pc.usecase.UpdatePost(&post); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Post updated successfully",
		"data":    post.ToResponse(),
	})
}

func (pc *PostController) DeletePost(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid post ID",
		})
		return
	}

	if err := pc.usecase.DeletePost(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Post deleted successfully",
	})
}

func (pc *PostController) RegisterRoutes(router *gin.Engine) {
	postRoutes := router.Group("/posts")
	{
		postRoutes.GET("", pc.GetPosts)
		postRoutes.GET("/:id", pc.GetPostByID)
		postRoutes.POST("", pc.CreatePost)
		postRoutes.PUT("/:id", pc.UpdatePost)
		postRoutes.DELETE("/:id", pc.DeletePost)
	}

	// Rota para buscar posts por autor (evitando conflito com /users/:id)
	postRoutes.GET("/author/:authorId", pc.GetPostsByAuthor)
}
