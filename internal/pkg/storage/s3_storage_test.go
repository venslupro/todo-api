package storage

import (
	"context"
	"testing"

	"google.golang.org/grpc/codes"
	grpcstatus "google.golang.org/grpc/status"
)

func TestS3Storage_GeneratePresignedURL_ErrorCases(t *testing.T) {
	ctx := context.Background()

	s3Storage := &S3Storage{
		config: &S3Config{
			BucketName: "test-bucket",
			Region:     "us-east-1",
		},
	}

	tests := []struct {
		name        string
		filename    string
		contentType string
		expectError bool
		errorCode   codes.Code
	}{
		{
			name:        "empty filename",
			filename:    "",
			contentType: "image/jpeg",
			expectError: true,
			errorCode:   codes.InvalidArgument,
		},
		{
			name:        "empty content type",
			filename:    "test.jpg",
			contentType: "",
			expectError: true,
			errorCode:   codes.InvalidArgument,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := s3Storage.GeneratePresignedURL(ctx, tt.filename, tt.contentType)

			if !tt.expectError {
				t.Fatal("test case should expect error")
			}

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
		})
	}
}

func TestS3Storage_GetFileInfo_ErrorCases(t *testing.T) {
	ctx := context.Background()

	s3Storage := &S3Storage{
		config: &S3Config{
			BucketName: "test-bucket",
			Region:     "us-east-1",
		},
	}

	tests := []struct {
		name        string
		fileURL     string
		expectError bool
		errorCode   codes.Code
	}{
		{
			name:        "empty file URL",
			fileURL:     "",
			expectError: true,
			errorCode:   codes.InvalidArgument,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := s3Storage.GetFileInfo(ctx, tt.fileURL)

			if !tt.expectError {
				t.Fatal("test case should expect error")
			}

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
		})
	}
}

func TestNewS3Storage_ErrorCases(t *testing.T) {
	tests := []struct {
		name        string
		config      *S3Config
		expectError bool
	}{
		{
			name: "missing region",
			config: &S3Config{
				Region:          "",
				AccessKeyID:     "test-key",
				SecretAccessKey: "test-secret",
				BucketName:      "test-bucket",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewS3Storage(tt.config)

			if !tt.expectError {
				t.Fatal("test case should expect error")
			}

			if err == nil {
				t.Error("expected error, got nil")
			}
		})
	}
}
