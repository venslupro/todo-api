package storage

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/aws/aws-sdk-go/service/s3/s3manager"
	"github.com/venslupro/todo-api/internal/app/service"
	"google.golang.org/grpc/codes"
	grpcstatus "google.golang.org/grpc/status"
)

// S3Config contains AWS S3 configuration
type S3Config struct {
	Region          string
	AccessKeyID     string
	SecretAccessKey string
	BucketName      string
	Endpoint        string // Optional: for using S3-compatible services
	UsePathStyle    bool   // Optional: for S3-compatible services
}

// S3Storage implements media storage using AWS S3
type S3Storage struct {
	config     *S3Config
	s3Client   *s3.S3
	uploader   *s3manager.Uploader
	downloader *s3manager.Downloader
}

// NewS3Storage creates a new S3 storage instance
func NewS3Storage(config *S3Config) (*S3Storage, error) {
	if config.Region == "" {
		return nil, fmt.Errorf("region is required")
	}

	if config.BucketName == "" {
		return nil, fmt.Errorf("bucket name is required")
	}

	awsConfig := &aws.Config{
		Region: aws.String(config.Region),
		Credentials: credentials.NewStaticCredentials(
			config.AccessKeyID,
			config.SecretAccessKey,
			"",
		),
	}

	// Configure endpoint if provided
	if config.Endpoint != "" {
		awsConfig.Endpoint = aws.String(config.Endpoint)
		awsConfig.S3ForcePathStyle = aws.Bool(config.UsePathStyle)
	}

	sess, err := session.NewSession(awsConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create AWS session: %v", err)
	}

	s3Client := s3.New(sess)
	uploader := s3manager.NewUploader(sess)
	downloader := s3manager.NewDownloader(sess)

	return &S3Storage{
		config:     config,
		s3Client:   s3Client,
		uploader:   uploader,
		downloader: downloader,
	}, nil
}

// GeneratePresignedURL generates a presigned URL for S3 upload
func (s *S3Storage) GeneratePresignedURL(ctx context.Context, filename, contentType string) (string, error) {
	if filename == "" {
		return "", grpcstatus.Error(codes.InvalidArgument, "filename is required")
	}

	if contentType == "" {
		return "", grpcstatus.Error(codes.InvalidArgument, "content type is required")
	}

	// Generate unique key for the file
	key := fmt.Sprintf("uploads/%s/%s", time.Now().Format("2006/01/02"), filename)

	// Create presigned URL for PUT operation
	req, _ := s.s3Client.PutObjectRequest(&s3.PutObjectInput{
		Bucket:      aws.String(s.config.BucketName),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
	})

	url, err := req.Presign(15 * time.Minute) // URL valid for 15 minutes
	if err != nil {
		return "", grpcstatus.Error(codes.Internal, fmt.Sprintf("failed to generate presigned URL: %v", err))
	}

	return url, nil
}

// GetFileInfo retrieves file metadata from S3
func (s *S3Storage) GetFileInfo(ctx context.Context, fileURL string) (*service.FileInfo, error) {
	if fileURL == "" {
		return nil, grpcstatus.Error(codes.InvalidArgument, "file URL is required")
	}

	// Extract key from URL
	key := strings.TrimPrefix(fileURL, fmt.Sprintf("https://%s.s3.%s.amazonaws.com/",
		s.config.BucketName, s.config.Region))

	result, err := s.s3Client.HeadObjectWithContext(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.config.BucketName),
		Key:    aws.String(key),
	})

	if err != nil {
		return nil, grpcstatus.Error(codes.Internal, fmt.Sprintf("failed to get file info: %v", err))
	}

	return &service.FileInfo{
		URL:      fileURL,
		Size:     aws.Int64Value(result.ContentLength),
		MimeType: aws.StringValue(result.ContentType),
	}, nil
}

// FileInfo contains file metadata
type FileInfo struct {
	Size         int64
	ContentType  string
	LastModified time.Time
}
