package services

import (
	"errors"
	"math"

	"my-app-backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PostService struct {
	db *gorm.DB
}

func NewPostService(db *gorm.DB) *PostService {
	return &PostService{db: db}
}

func (ps *PostService) CreatePost(userID uuid.UUID, req *models.CreatePostRequest) (*models.Post, error) {
	post := &models.Post{
		Title:     req.Title,
		Content:   req.Content,
		Published: req.Published,
		UserID:    userID,
	}

	// Start transaction
	tx := ps.db.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	// Create post
	if err := tx.Create(post).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Handle tags if provided
	if len(req.Tags) > 0 {
		var tags []models.Tag
		for _, tagName := range req.Tags {
			var tag models.Tag
			// Find existing tag or create new one
			if err := tx.Where("name = ?", tagName).First(&tag).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					tag = models.Tag{Name: tagName}
					if err := tx.Create(&tag).Error; err != nil {
						tx.Rollback()
						return nil, err
					}
				} else {
					tx.Rollback()
					return nil, err
				}
			}
			tags = append(tags, tag)
		}

		// Associate tags with post
		if err := tx.Model(post).Association("Tags").Append(tags); err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// Reload post with associations
	if err := ps.db.Preload("User").Preload("Tags").First(post, post.ID).Error; err != nil {
		return nil, err
	}

	return post, nil
}

func (ps *PostService) GetPosts(page, limit int, published *bool) (*models.PaginatedResponse, error) {
	var posts []models.Post
	var total int64

	query := ps.db.Model(&models.Post{})
	
	if published != nil {
		query = query.Where("published = ?", *published)
	}

	// Count total records
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	// Calculate offset
	offset := (page - 1) * limit

	// Get posts with pagination
	if err := query.Preload("User").Preload("Tags").
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&posts).Error; err != nil {
		return nil, err
	}

	// Convert to response format
	var postResponses []models.PostResponse
	for _, post := range posts {
		postResponses = append(postResponses, ps.ToPostResponse(&post))
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return &models.PaginatedResponse{
		Data:       postResponses,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (ps *PostService) GetPostByID(postID uuid.UUID) (*models.Post, error) {
	var post models.Post
	if err := ps.db.Preload("User").Preload("Tags").Where("id = ?", postID).First(&post).Error; err != nil {
		return nil, err
	}
	return &post, nil
}

func (ps *PostService) UpdatePost(postID, userID uuid.UUID, req *models.UpdatePostRequest) (*models.Post, error) {
	var post models.Post
	if err := ps.db.Where("id = ? AND user_id = ?", postID, userID).First(&post).Error; err != nil {
		return nil, err
	}

	// Start transaction
	tx := ps.db.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	// Update post fields
	updates := make(map[string]interface{})
	if req.Title != nil {
		updates["title"] = *req.Title
	}
	if req.Content != nil {
		updates["content"] = *req.Content
	}
	if req.Published != nil {
		updates["published"] = *req.Published
	}

	if len(updates) > 0 {
		if err := tx.Model(&post).Updates(updates).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	// Handle tags update
	if req.Tags != nil {
		// Clear existing tags
		if err := tx.Model(&post).Association("Tags").Clear(); err != nil {
			tx.Rollback()
			return nil, err
		}

		// Add new tags
		if len(req.Tags) > 0 {
			var tags []models.Tag
			for _, tagName := range req.Tags {
				var tag models.Tag
				if err := tx.Where("name = ?", tagName).First(&tag).Error; err != nil {
					if errors.Is(err, gorm.ErrRecordNotFound) {
						tag = models.Tag{Name: tagName}
						if err := tx.Create(&tag).Error; err != nil {
							tx.Rollback()
							return nil, err
						}
					} else {
						tx.Rollback()
						return nil, err
					}
				}
				tags = append(tags, tag)
			}

			if err := tx.Model(&post).Association("Tags").Append(tags); err != nil {
				tx.Rollback()
				return nil, err
			}
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// Reload post with associations
	if err := ps.db.Preload("User").Preload("Tags").First(&post, post.ID).Error; err != nil {
		return nil, err
	}

	return &post, nil
}

func (ps *PostService) DeletePost(postID, userID uuid.UUID) error {
	result := ps.db.Where("id = ? AND user_id = ?", postID, userID).Delete(&models.Post{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("post not found or you don't have permission to delete it")
	}
	return nil
}

func (ps *PostService) ToPostResponse(post *models.Post) models.PostResponse {
	var tags []models.TagResponse
	for _, tag := range post.Tags {
		tags = append(tags, models.TagResponse{
			ID:   tag.ID,
			Name: tag.Name,
		})
	}

	userService := NewUserService(ps.db)
	userResponse := userService.ToUserResponse(&post.User)

	return models.PostResponse{
		ID:        post.ID,
		Title:     post.Title,
		Content:   post.Content,
		Published: post.Published,
		User:      userResponse,
		Tags:      tags,
		CreatedAt: post.CreatedAt,
		UpdatedAt: post.UpdatedAt,
	}
}
