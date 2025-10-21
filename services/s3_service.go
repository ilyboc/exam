package services

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"

	"ilyboc/exam/logger"
)

type S3Service struct {
	client     *s3.S3
	bucketName string
	region     string
	logger     *logger.Logger
}

type UploadProgress struct {
	Index      int    `json:"index"`
	TotalCount int    `json:"total_count"`
	ImageURL   string `json:"image_url"`
	Status     string `json:"status"`
	Message    string `json:"message,omitempty"`
}

func NewS3Service(accessKey, secretKey, bucketName, region string, log *logger.Logger) (*S3Service, error) {
	sess, err := session.NewSession(&aws.Config{
		Region:      aws.String(region),
		Credentials: credentials.NewStaticCredentials(accessKey, secretKey, ""),
	})
	if err != nil {
		log.Error("Failed to create AWS session", err)
		return nil, err
	}

	return &S3Service{
		client:     s3.New(sess),
		bucketName: bucketName,
		region:     region,
		logger:     log,
	}, nil
}

func (s *S3Service) UploadBase64Image(base64Data string, filename string) (string, error) {
	// Remove data URL prefix if present (e.g., "data:image/png;base64,")
	parts := strings.Split(base64Data, ",")
	var imageData string
	var contentType string

	if len(parts) == 2 {
		// Extract content type from data URL
		dataURLPrefix := parts[0]
		if strings.Contains(dataURLPrefix, "image/jpeg") || strings.Contains(dataURLPrefix, "image/jpg") {
			contentType = "image/jpeg"
		} else if strings.Contains(dataURLPrefix, "image/png") {
			contentType = "image/png"
		} else if strings.Contains(dataURLPrefix, "image/gif") {
			contentType = "image/gif"
		} else if strings.Contains(dataURLPrefix, "image/webp") {
			contentType = "image/webp"
		} else {
			contentType = "image/jpeg" // default
		}
		imageData = parts[1]
	} else {
		// No data URL prefix, assume it's raw base64
		imageData = base64Data
		contentType = "image/jpeg" // default
	}

	// Decode base64
	decoded, err := base64.StdEncoding.DecodeString(imageData)
	if err != nil {
		s.logger.Error("Failed to decode base64 image", err)
		return "", fmt.Errorf("failed to decode base64: %w", err)
	}

	// Generate unique filename if not provided
	if filename == "" {
		timestamp := time.Now().Unix()
		filename = fmt.Sprintf("ilyes/%d.jpg", timestamp)
	} else if !strings.Contains(filename, "/") {
		filename = fmt.Sprintf("ilyes/%s", filename)
	}

	// Upload to S3
	_, err = s.client.PutObject(&s3.PutObjectInput{
		Bucket:        aws.String(s.bucketName),
		Key:           aws.String(filename),
		Body:          bytes.NewReader(decoded),
		ContentType:   aws.String(contentType),
		ContentLength: aws.Int64(int64(len(decoded))),
		ACL:           aws.String("public-read"), // Make object publicly readable
	})

	if err != nil {
		s.logger.Error("Failed to upload to S3", err)
		return "", fmt.Errorf("failed to upload to S3: %w", err)
	}

	// Generate public URL
	imageURL := fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", s.bucketName, s.region, filename)

	s.logger.Info(fmt.Sprintf("Successfully uploaded image to S3: %s", imageURL))
	return imageURL, nil
}

func (s *S3Service) UploadMultipleImages(base64Images []string) ([]string, error) {
	var uploadedURLs []string

	for i, base64Data := range base64Images {
		if base64Data == "" {
			continue
		}

		// Generate unique filename for each image
		timestamp := time.Now().UnixNano()
		filename := fmt.Sprintf("products/%d_%d.jpg", timestamp, i)

		imageURL, err := s.UploadBase64Image(base64Data, filename)
		if err != nil {
			s.logger.Error(fmt.Sprintf("Failed to upload image %d", i), err)
			continue // Skip failed uploads but continue with others
		}

		uploadedURLs = append(uploadedURLs, imageURL)
	}

	return uploadedURLs, nil
}
