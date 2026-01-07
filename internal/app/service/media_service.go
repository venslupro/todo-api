package service

import (
	"context"
	"fmt"
	"time"

	"github.com/venslupro/todo-api/internal/domain"
	"google.golang.org/grpc/codes"
	grpcstatus "google.golang.org/grpc/status"
)

// MediaRepository defines the interface for media data access
type MediaRepository interface {
	CreateMedia(ctx context.Context, media *domain.Media) error
	GetMediaByID(ctx context.Context, id string) (*domain.Media, error)
	ListMediaByTODOID(ctx context.Context, todoID string, limit, offset int) ([]*domain.Media, error)
	DeleteMedia(ctx context.Context, id string) error
	CountMediaByTODOID(ctx context.Context, todoID string) (int, error)
}

// S3StorageService defines the interface for S3 operations
type S3StorageService interface {
	GeneratePresignedURL(ctx context.Context, filename, contentType string) (string, error)
	GetFileInfo(ctx context.Context, fileURL string) (*FileInfo, error)
}

// MediaService handles media metadata management and S3 presigned URL generation
type MediaService struct {
	repo    MediaRepository
	storage S3StorageService
}

// FileInfo contains information about a stored file
type FileInfo struct {
	URL      string
	Size     int64
	MimeType string
}

// NewMediaService creates a new MediaService
func NewMediaService(repo MediaRepository, storage S3StorageService) *MediaService {
	return &MediaService{
		repo:    repo,
		storage: storage,
	}
}

// GenerateUploadURL generates a presigned URL for direct S3 upload
func (s *MediaService) GenerateUploadURL(ctx context.Context, filename, contentType, todoID, userID string) (string, string, error) {
	if filename == "" {
		return "", "", grpcstatus.Error(codes.InvalidArgument, "filename is required")
	}

	if contentType == "" {
		return "", "", grpcstatus.Error(codes.InvalidArgument, "content type is required")
	}

	if userID == "" {
		return "", "", grpcstatus.Error(codes.Unauthenticated, "user authentication required")
	}

	// Generate presigned URL for S3 upload
	uploadURL, err := s.storage.GeneratePresignedURL(ctx, filename, contentType)
	if err != nil {
		return "", "", grpcstatus.Error(codes.Internal, fmt.Sprintf("failed to generate upload URL: %v", err))
	}

	// Generate unique media ID
	mediaID := generateMediaID()

	return uploadURL, mediaID, nil
}

// GetMedia retrieves media by ID
func (s *MediaService) GetMedia(ctx context.Context, id string) (*domain.Media, error) {
	if id == "" {
		return nil, grpcstatus.Error(codes.InvalidArgument, "media id is required")
	}

	media, err := s.repo.GetMediaByID(ctx, id)
	if err != nil {
		return nil, grpcstatus.Error(codes.NotFound, fmt.Sprintf("media not found: %v", err))
	}

	return media, nil
}

// ListMedia retrieves media list with pagination
func (s *MediaService) ListMedia(ctx context.Context, todoID string, pageSize, pageToken int32) ([]*domain.Media, int, error) {
	if todoID == "" {
		return nil, 0, grpcstatus.Error(codes.InvalidArgument, "todo id is required")
	}

	limit := int(pageSize)
	if limit <= 0 || limit > 100 {
		limit = 50
	}

	offset := int(pageToken) * limit

	mediaList, err := s.repo.ListMediaByTODOID(ctx, todoID, limit, offset)
	if err != nil {
		return nil, 0, grpcstatus.Error(codes.Internal, fmt.Sprintf("failed to list media: %v", err))
	}

	total, err := s.repo.CountMediaByTODOID(ctx, todoID)
	if err != nil {
		return nil, 0, grpcstatus.Error(codes.Internal, fmt.Sprintf("failed to count media: %v", err))
	}

	return mediaList, total, nil
}

// DeleteMedia removes media by ID
func (s *MediaService) DeleteMedia(ctx context.Context, id, userID string) error {
	if id == "" {
		return grpcstatus.Error(codes.InvalidArgument, "media id is required")
	}

	if userID == "" {
		return grpcstatus.Error(codes.Unauthenticated, "user authentication required")
	}

	// Get media to check ownership
	media, err := s.repo.GetMediaByID(ctx, id)
	if err != nil {
		return grpcstatus.Error(codes.NotFound, fmt.Sprintf("media not found: %v", err))
	}

	// Check if user owns the media
	if media.UploadedBy != userID {
		return grpcstatus.Error(codes.PermissionDenied, "user does not have permission to delete this media")
	}

	// Delete from database (file deletion is handled by S3 lifecycle policies or client)
	if err := s.repo.DeleteMedia(ctx, id); err != nil {
		return grpcstatus.Error(codes.Internal, fmt.Sprintf("failed to delete media record: %v", err))
	}

	return nil
}

// generateMediaID generates a unique media ID
func generateMediaID() string {
	// Simple implementation - in production, use proper UUID generation
	return fmt.Sprintf("media_%d", time.Now().UnixNano())
}
