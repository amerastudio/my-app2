package handlers

import (
	"strconv"

	"my-app-backend/internal/models"
	"my-app-backend/internal/services"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type PostHandler struct {
	postService *services.PostService
	validator   *validator.Validate
}

func NewPostHandler(postService *services.PostService) *PostHandler {
	return &PostHandler{
		postService: postService,
		validator:   validator.New(),
	}
}

func (ph *PostHandler) CreatePost(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	var req models.CreatePostRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body",
		})
	}

	if err := ph.validator.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "validation_failed",
			Message: "Validation failed",
			Details: map[string]interface{}{
				"errors": err.Error(),
			},
		})
	}

	post, err := ph.postService.CreatePost(userID, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error:   "post_creation_failed",
			Message: err.Error(),
		})
	}

	postResponse := ph.postService.ToPostResponse(post)
	return c.Status(fiber.StatusCreated).JSON(postResponse)
}

func (ph *PostHandler) GetPosts(c *fiber.Ctx) error {
	// Parse query parameters
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	
	// Ensure minimum values
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	var published *bool
	if publishedStr := c.Query("published"); publishedStr != "" {
		if publishedVal, err := strconv.ParseBool(publishedStr); err == nil {
			published = &publishedVal
		}
	}

	response, err := ph.postService.GetPosts(page, limit, published)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error:   "posts_fetch_failed",
			Message: err.Error(),
		})
	}

	return c.JSON(response)
}

func (ph *PostHandler) GetPost(c *fiber.Ctx) error {
	postIDStr := c.Params("id")
	postID, err := uuid.Parse(postIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "invalid_post_id",
			Message: "Invalid post ID format",
		})
	}

	post, err := ph.postService.GetPostByID(postID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{
			Error:   "post_not_found",
			Message: "Post not found",
		})
	}

	postResponse := ph.postService.ToPostResponse(post)
	return c.JSON(postResponse)
}

func (ph *PostHandler) UpdatePost(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)
	
	postIDStr := c.Params("id")
	postID, err := uuid.Parse(postIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "invalid_post_id",
			Message: "Invalid post ID format",
		})
	}

	var req models.UpdatePostRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body",
		})
	}

	if err := ph.validator.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "validation_failed",
			Message: "Validation failed",
			Details: map[string]interface{}{
				"errors": err.Error(),
			},
		})
	}

	post, err := ph.postService.UpdatePost(postID, userID, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error:   "post_update_failed",
			Message: err.Error(),
		})
	}

	postResponse := ph.postService.ToPostResponse(post)
	return c.JSON(postResponse)
}

func (ph *PostHandler) DeletePost(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)
	
	postIDStr := c.Params("id")
	postID, err := uuid.Parse(postIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "invalid_post_id",
			Message: "Invalid post ID format",
		})
	}

	if err := ph.postService.DeletePost(postID, userID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error:   "post_deletion_failed",
			Message: err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "Post deleted successfully",
	})
}
