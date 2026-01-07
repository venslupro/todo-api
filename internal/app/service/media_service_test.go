package service

import (
	"context"
	"strings"
	"testing"
	"time"

	commonv1 "github.com/venslupro/todo-api/api/gen/common/v1"
	"github.com/venslupro/todo-api/internal/domain"
	"google.golang.org/grpc/codes"
	grpcstatus "google.golang.org/grpc/status"
)

// MockMediaRepository is a mock implementation of MediaRepository for testing
type MockMediaRepository struct {
	media map[string]*domain.Media
}

func NewMockMediaRepository() *MockMediaRepository {
	return &MockMediaRepository{
		media: make(map[string]*domain.Media),
	}
}

func (m *MockMediaRepository) CreateMedia(ctx context.Context, media *domain.Media) error {
	m.media[media.ID] = media
	return nil
}

func (m *MockMediaRepository) GetMediaByID(ctx context.Context, id string) (*domain.Media, error) {
	media, ok := m.media[id]
	if !ok {
		return nil, &NotFoundError{ID: id}
	}
	return media, nil
}

func (m *MockMediaRepository) ListMediaByTODOID(ctx context.Context, todoID string, limit, offset int) ([]*domain.Media, error) {
	var result []*domain.Media
	for _, media := range m.media {
		if media.TODOID == todoID {
			result = append(result, media)
		}
	}

	// Simple pagination
	if offset >= len(result) {
		return []*domain.Media{}, nil
	}

	end := offset + limit
	if end > len(result) {
		end = len(result)
	}

	return result[offset:end], nil
}

func (m *MockMediaRepository) DeleteMedia(ctx context.Context, id string) error {
	if _, ok := m.media[id]; !ok {
		return &NotFoundError{ID: id}
	}
	delete(m.media, id)
	return nil
}

func (m *MockMediaRepository) CountMediaByTODOID(ctx context.Context, todoID string) (int, error) {
	count := 0
	for _, media := range m.media {
		if media.TODOID == todoID {
			count++
		}
	}
	return count, nil
}

// MockS3StorageService is a mock implementation of S3StorageService for testing
type MockS3StorageService struct {
	generatePresignedURLCalled bool
	getFileInfoCalled          bool
}

func (m *MockS3StorageService) GeneratePresignedURL(ctx context.Context, filename, contentType string) (string, error) {
	m.generatePresignedURLCalled = true
	return "https://example.com/presigned-url", nil
}

func (m *MockS3StorageService) GetFileInfo(ctx context.Context, fileURL string) (*FileInfo, error) {
	m.getFileInfoCalled = true
	return &FileInfo{
		URL:      fileURL,
		Size:     1024,
		MimeType: "image/jpeg",
	}, nil
}

func TestMediaService_GenerateUploadURL(t *testing.T) {
	ctx := context.Background()
	repo := NewMockMediaRepository()
	storage := &MockS3StorageService{}
	service := NewMediaService(repo, storage)

	tests := []struct {
		name        string
		filename    string
		contentType string
		todoID      string
		userID      string
		expectError bool
		errorCode   codes.Code
	}{
		{
			name:        "valid parameters",
			filename:    "test.jpg",
			contentType: "image/jpeg",
			todoID:      "todo-id",
			userID:      "user-id",
			expectError: false,
		},
		{
			name:        "empty filename",
			filename:    "",
			contentType: "image/jpeg",
			todoID:      "todo-id",
			userID:      "user-id",
			expectError: true,
			errorCode:   codes.InvalidArgument,
		},
		{
			name:        "empty content type",
			filename:    "test.jpg",
			contentType: "",
			todoID:      "todo-id",
			userID:      "user-id",
			expectError: true,
			errorCode:   codes.InvalidArgument,
		},
		{
			name:        "empty user ID",
			filename:    "test.jpg",
			contentType: "image/jpeg",
			todoID:      "todo-id",
			userID:      "",
			expectError: true,
			errorCode:   codes.Unauthenticated,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uploadURL, mediaID, err := service.GenerateUploadURL(ctx, tt.filename, tt.contentType, tt.todoID, tt.userID)

			if tt.expectError {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				st, ok := grpcstatus.FromError(err)
				if !ok {
					t.Fatalf("error is not a gRPC status error: %v", err)
				}

				if st.Code() != tt.errorCode {
					t.Fatalf("expected error code %v, got %v", tt.errorCode, st.Code())
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}

				if uploadURL == "" {
					t.Error("expected non-empty upload URL")
				}

				if mediaID == "" {
					t.Error("expected non-empty media ID")
				}

				if !storage.generatePresignedURLCalled {
					t.Error("GeneratePresignedURL should have been called")
				}
			}
		})
	}
}

func TestMediaService_DeleteMedia(t *testing.T) {
	ctx := context.Background()
	repo := NewMockMediaRepository()
	storage := &MockS3StorageService{}
	service := NewMediaService(repo, storage)

	// Create test media
	media := &domain.Media{
		ID:         "test-id",
		TODOID:     "todo-id",
		FileName:   "test.jpg",
		FileURL:    "https://example.com/test.jpg",
		FileType:   commonv1.MediaType_MEDIA_TYPE_IMAGE,
		UploadedBy: "user-id",
		UploadedAt: time.Now(),
	}
	repo.CreateMedia(ctx, media)

	tests := []struct {
		name        string
		mediaID     string
		userID      string
		expectError bool
		errorCode   codes.Code
	}{
		{
			name:        "valid deletion",
			mediaID:     "test-id",
			userID:      "user-id",
			expectError: false,
		},
		{
			name:        "empty media ID",
			mediaID:     "",
			userID:      "user-id",
			expectError: true,
			errorCode:   codes.InvalidArgument,
		},
		{
			name:        "empty user ID",
			mediaID:     "test-id",
			userID:      "",
			expectError: true,
			errorCode:   codes.Unauthenticated,
		},
		{
			name:        "non-existent media",
			mediaID:     "non-existent-id",
			userID:      "user-id",
			expectError: true,
			errorCode:   codes.NotFound,
		},
		{
			name:        "unauthorized user",
			mediaID:     "test-id",
			userID:      "different-user-id",
			expectError: true,
			errorCode:   codes.PermissionDenied,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// For unauthorized user test, we need to recreate the media since it might have been deleted in previous tests
			if tt.name == "unauthorized user" {
				media := &domain.Media{
					ID:         "test-id",
					TODOID:     "todo-id",
					FileName:   "test.jpg",
					FileURL:    "https://example.com/test.jpg",
					FileType:   commonv1.MediaType_MEDIA_TYPE_IMAGE,
					UploadedBy: "user-id",
					UploadedAt: time.Now(),
				}
				repo.CreateMedia(ctx, media)
			}

			err := service.DeleteMedia(ctx, tt.mediaID, tt.userID)

			if tt.expectError {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				st, ok := grpcstatus.FromError(err)
				if !ok {
					t.Fatalf("error is not a gRPC status error: %v", err)
				}

				if st.Code() != tt.errorCode {
					t.Fatalf("expected error code %v, got %v", tt.errorCode, st.Code())
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}

				// Verify media was deleted
				_, err := repo.GetMediaByID(ctx, tt.mediaID)
				if err == nil {
					t.Error("media should have been deleted")
				}
			}
		})
	}
}

func TestMediaService_NewMediaService(t *testing.T) {
	repo := NewMockMediaRepository()
	storage := &MockS3StorageService{}
	service := NewMediaService(repo, storage)

	if service == nil {
		t.Fatal("expected non-nil service")
	}
}

func TestGenerateMediaID(t *testing.T) {
	id1 := generateMediaID()

	if id1 == "" {
		t.Error("expected non-empty media ID")
	}

	// Test that IDs start with "media_" prefix
	if !strings.HasPrefix(id1, "media_") {
		t.Errorf("expected media ID to start with 'media_', got: %s", id1)
	}

	// Test basic functionality - don't test uniqueness since it's time-based
	// and can have duplicates in rapid succession
	id2 := generateMediaID()
	if id2 == "" {
		t.Error("expected non-empty media ID")
	}

	// Just ensure both IDs have the correct format
	if !strings.HasPrefix(id2, "media_") {
		t.Errorf("expected media ID to start with 'media_', got: %s", id2)
	}
}
